//go:build real || swan

// Real strongSwan driver over the VICI protocol using govici, plus swanctl for
// config (re)load. Built with -tags real (appliance+VPP) or -tags swan (仅 strongSwan)。
//
// 路径/套接字全部可配，隔离部署（如 /opt/strongswan6，不动系统 strongSwan）时用
// SS_* 环境变量覆盖默认值。
package vici

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
	"github.com/strongswan/govici/vici"
)

func envOr2(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// 可配置项：swanctl 配置目录 / swanctl 二进制 / charon VICI 套接字。
func ssConfD() string   { return envOr2("SS_SWANCTL_CONFD", "/usr/local/strongswan_vpp/etc/swanctl/conf.d") }
func ssSwanctl() string { return envOr2("SS_SWANCTL_BIN", "swanctl") }
func ssSocket() string  { return envOr2("SS_VICI_SOCKET", "") }

// newSession 连到（可配的）charon VICI 套接字；未配置时用 govici 默认 /run/charon.vici。
func newSession() (*vici.Session, error) {
	if s := ssSocket(); s != "" {
		return vici.NewSession(vici.WithSocketPath(s))
	}
	return vici.NewSession()
}

type Real struct{ lister PolicyLister }

func NewReal(l PolicyLister) *Real { return &Real{lister: l} }

// LoadPolicy renders conf.d/<name>.conf + secrets then swanctl --load-all.
func (r *Real) LoadPolicy(p model.Policy) error {
	if err := os.MkdirAll(ssConfD(), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(ssConfD(), p.Name+".conf"), []byte(RenderSwanctlConf(p)), 0o600); err != nil {
		return err
	}
	if p.Auth == "psk" && p.PSK != "" {
		// 多行 swanctl secrets 格式：内联单行会被 charon 解析成 "missing secret"。
		if err := os.WriteFile(filepath.Join(ssConfD(), p.Name+".secrets.conf"),
			[]byte(fmt.Sprintf("secrets {\n  ike-%s {\n    id-1 = %s\n    id-2 = %s\n    secret = %q\n  }\n}\n",
				p.Name, p.LocalID, p.PeerID, p.PSK)), 0o600); err != nil {
			return fmt.Errorf("写入 PSK secrets 失败: %w", err)
		}
	}
	return r.Reload()
}

func (r *Real) UnloadPolicy(name string) error {
	_ = os.Remove(filepath.Join(ssConfD(), name+".conf"))
	_ = os.Remove(filepath.Join(ssConfD(), name+".secrets.conf"))
	s, err := newSession()
	if err != nil {
		return err
	}
	defer s.Close()
	m := vici.NewMessage()
	_ = m.Set("name", name)
	_, err = s.CommandRequest("unload-conn", m)
	return err
}

func (r *Real) Initiate(child string) error  { return r.childCmd("initiate", child) }
func (r *Real) Terminate(child string) error { return r.childCmd("terminate", child) }

func (r *Real) childCmd(cmd, child string) error {
	s, err := newSession()
	if err != nil {
		return err
	}
	defer s.Close()
	m := vici.NewMessage()
	_ = m.Set("child", child)
	_, err = s.CommandRequest(cmd, m)
	return err
}

func (r *Real) Reload() error {
	// 直接调 swanctl（可配 SS_SWANCTL_BIN），隔离部署指向 /opt/strongswan6/sbin/swanctl。
	out, err := exec.Command(ssSwanctl(), "--load-all").CombinedOutput()
	if err != nil {
		return fmt.Errorf("swanctl --load-all: %v: %s", err, out)
	}
	return nil
}

// ListSAs queries VICI list-sas and flattens ike-sa→child-sas into model.SA,
// mirroring the firmware status.sh output (incl. SM4-SM3 protocol display).
func (r *Real) ListSAs() ([]model.SA, error) {
	s, err := newSession()
	if err != nil {
		return nil, err
	}
	defer s.Close()
	msgs, err := s.StreamedCommandRequest("list-sas", "list-sa", vici.NewMessage())
	if err != nil {
		return nil, err
	}
	var out []model.SA
	var idx int64
	for _, m := range msgs {
		for _, ikeName := range m.Keys() {
			ike, ok := m.Get(ikeName).(*vici.Message)
			if !ok {
				continue
			}
			local := str(ike.Get("local-host"))
			remote := str(ike.Get("remote-host"))
			ikeVer := "IKEv" + str(ike.Get("version"))
			children, _ := ike.Get("child-sas").(*vici.Message)
			if children == nil {
				continue
			}
			for _, cName := range children.Keys() {
				c, ok := children.Get(cName).(*vici.Message)
				if !ok {
					continue
				}
				idx++
				encr := str(c.Get("encr-alg"))
				integ := str(c.Get("integ-alg"))
				out = append(out, model.SA{
					ID: idx, Name: ikeName, LocalAddr: local, PeerAddr: remote,
					InBytes:  bytesMb(str(c.Get("bytes-in"))),
					OutBytes: bytesMb(str(c.Get("bytes-out"))),
					SrcNet:   firstTS(c.Get("local-ts")),
					DstNet:   firstTS(c.Get("remote-ts")),
					IKE:      ikeVer,
					Proto:    proto(encr, integ),
				})
			}
		}
	}
	return out, nil
}

// ---- helpers ----

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func firstTS(v any) string {
	if l, ok := v.([]string); ok && len(l) > 0 {
		return l[0]
	}
	return str(v)
}

func bytesMb(s string) string {
	if s == "" {
		return "0 Mb"
	}
	return s + " B"
}

// proto maps VPP/strongSwan alg names to the UI's "SM4-SM3" style label.
func proto(encr, integ string) string {
	e, i := encr, integ
	switch encr {
	case "SM4_CBC", "ENCR_SM4_CBC":
		e = "SM4"
	case "AES_GCM_16", "AES_CBC":
		e = "AES"
	}
	switch integ {
	case "HMAC_SM3_256", "HMAC_SM3_128":
		i = "SM3"
	}
	if i == "" {
		return e
	}
	return e + "-" + i
}

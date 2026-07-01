//go:build real

// Real strongSwan driver over the VICI protocol (/run/charon.vici) using govici,
// plus the firmware's swanctl wrapper for config (re)load. Built with -tags real.
package vici

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
	"github.com/strongswan/govici/vici"
)

const (
	swanctlConfD = "/usr/local/strongswan_vpp/etc/swanctl/conf.d"
	swanctlSh    = "/usr/local/strongswan_vpp/scripts/strongswan_scripts/swanctl.sh"
)

type Real struct{ lister PolicyLister }

func NewReal(l PolicyLister) *Real { return &Real{lister: l} }

// LoadPolicy renders conf.d/<name>.conf + secrets then swanctl --load-all.
func (r *Real) LoadPolicy(p model.Policy) error {
	if err := os.MkdirAll(swanctlConfD, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(swanctlConfD, p.Name+".conf"), []byte(RenderSwanctlConf(p)), 0o600); err != nil {
		return err
	}
	if p.Auth == "psk" && p.PSK != "" {
		// 多行 swanctl secrets 格式：内联单行会被 charon 解析成 "missing secret"。
		_ = os.WriteFile(filepath.Join(swanctlConfD, p.Name+".secrets.conf"),
			[]byte(fmt.Sprintf("secrets {\n  ike-%s {\n    id-1 = %s\n    id-2 = %s\n    secret = %q\n  }\n}\n",
				p.Name, p.LocalID, p.PeerID, p.PSK)), 0o600)
	}
	return r.Reload()
}

func (r *Real) UnloadPolicy(name string) error {
	_ = os.Remove(filepath.Join(swanctlConfD, name+".conf"))
	_ = os.Remove(filepath.Join(swanctlConfD, name+".secrets.conf"))
	s, err := vici.NewSession()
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
	s, err := vici.NewSession()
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
	out, err := exec.Command("bash", swanctlSh, "--load-all").CombinedOutput()
	if err != nil {
		return fmt.Errorf("swanctl --load-all: %v: %s", err, out)
	}
	return nil
}

// ListSAs queries VICI list-sas and flattens ike-sa→child-sas into model.SA,
// mirroring the firmware status.sh output (incl. SM4-SM3 protocol display).
func (r *Real) ListSAs() ([]model.SA, error) {
	s, err := vici.NewSession()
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

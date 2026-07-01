// Package vici is the IKE control-plane driver — strongSwan via the VICI
// protocol (/run/charon.vici). The Driver interface is what the API layer
// uses; the real implementation (govici) lives in vici_real.go behind the
// `real` build tag, so the default build runs anywhere with the Mock.
package vici

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"sync"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

// Driver controls IKE connections and reads live SA state.
type Driver interface {
	// LoadPolicy renders the policy into a VICI connection + creds and loads it
	// (real: load-conn / load-shared / load-creds; equivalent to swanctl --load-all).
	LoadPolicy(p model.Policy) error
	UnloadPolicy(name string) error
	Initiate(child string) error  // = ipsec_tunnel.sh start
	Terminate(child string) error // = ipsec_tunnel.sh stop
	Reload() error                // = swanctl --load-all
	// ListSAs returns live Security Associations (= status.sh / VICI list-sas).
	ListSAs() ([]model.SA, error)
}

// PolicyLister lets the mock derive SAs from current persisted policies
// without depending on the store package.
type PolicyLister func() []model.Policy

// Mock is an in-memory driver for dev/macOS (no charon needed).
type Mock struct {
	mu     sync.Mutex
	lister PolicyLister
	loaded map[string]bool
	up     map[string]bool
}

func NewMock(l PolicyLister) *Mock {
	return &Mock{lister: l, loaded: map[string]bool{}, up: map[string]bool{}}
}

func (m *Mock) LoadPolicy(p model.Policy) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loaded[p.Name] = true
	if p.Enabled {
		m.up[p.Name] = true // start_action=trap → treat as up
	}
	log.Printf("[vici-mock] load-conn %s (%s, %s-%s)", p.Name, p.Auth, p.ESPEnc, p.ESPAuth)
	return nil
}

func (m *Mock) UnloadPolicy(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.loaded, name)
	delete(m.up, name)
	log.Printf("[vici-mock] unload-conn %s", name)
	return nil
}

func (m *Mock) Initiate(child string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.up[child] = true
	log.Printf("[vici-mock] initiate %s", child)
	return nil
}

func (m *Mock) Terminate(child string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.up, child)
	log.Printf("[vici-mock] terminate %s", child)
	return nil
}

func (m *Mock) Reload() error {
	log.Printf("[vici-mock] reload (load-all)")
	for _, p := range m.lister() {
		_ = m.LoadPolicy(p)
	}
	return nil
}

func (m *Mock) ListSAs() ([]model.SA, error) {
	m.mu.Lock()
	up := make(map[string]bool, len(m.up))
	for k, v := range m.up {
		up[k] = v
	}
	m.mu.Unlock()

	var out []model.SA
	var i int64
	for _, p := range m.lister() {
		if !p.Enabled {
			continue
		}
		i++
		proto := fmt.Sprintf("%s-%s", p.ESPEnc, p.ESPAuth) // e.g. SM4-SM3
		ike := "IKEv2"
		if p.IKEVersion == "V1" {
			ike = "IKEv1"
		}
		out = append(out, model.SA{
			ID: i, Name: p.Name, LocalAddr: p.LocalAddr, PeerAddr: p.PeerAddr,
			InBytes: fmt.Sprintf("%d Mb", (i*3)%120), OutBytes: fmt.Sprintf("%d Mb", (i*2)%120),
			SrcNet: orDefault(p.SrcTS, "192.168.1.0/24"), DstNet: orDefault(p.DstTS, "192.168.2.0/24"),
			IKE: ike, Proto: proto,
		})
	}
	return out, nil
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// ── 算法令牌映射（对齐烛龙 ipsec.go，穷举支持）──────────────────────

// proposalToken: UI 加密/认证算法名 → strongSwan 提议令牌。
// 国密 SM4/SM3 用国密补丁版 strongSwan 注册的关键字 sm4(ENCR_SM4_CBC)/sm3(AUTH_HMAC_SM3)。
func proposalToken(alg string) string {
	switch strings.ToUpper(alg) {
	case "DES":
		return "des"
	case "3DES", "DES3":
		return "3des"
	case "AES128", "AES-128":
		return "aes128"
	case "AES192", "AES-192":
		return "aes192"
	case "AES256", "AES-256":
		return "aes256"
	case "SM4", "SM4-CBC", "SM4CBC":
		return "sm4"
	case "MD5":
		return "md5"
	case "SHA1", "SHA-1":
		return "sha1"
	case "SHA256", "SHA-256":
		return "sha256"
	case "SHA384", "SHA-384":
		return "sha384"
	case "SHA512", "SHA-512":
		return "sha512"
	case "SM3":
		return "sm3"
	default:
		return strings.ToLower(alg)
	}
}

// prfToken: 阶段一 PRF 令牌（prf<hash>）；空=不显式指定。
func prfToken(alg string) string {
	switch strings.ToUpper(alg) {
	case "MD5":
		return "prfmd5"
	case "SHA1", "SHA-1":
		return "prfsha1"
	case "SHA256", "SHA-256":
		return "prfsha256"
	case "SHA384", "SHA-384":
		return "prfsha384"
	case "SHA512", "SHA-512":
		return "prfsha512"
	case "SM3":
		return "prfsm3"
	default:
		return "prf" + strings.ToLower(alg)
	}
}

// dhToken: IANA DH 组号 → strongSwan 名（modp/ecp）。
func dhToken(dh string) string {
	switch dh {
	case "1":
		return "modp768"
	case "2":
		return "modp1024"
	case "5":
		return "modp1536"
	case "14":
		return "modp2048"
	case "15":
		return "modp3072"
	case "16":
		return "modp4096"
	case "17":
		return "modp6144"
	case "18":
		return "modp8192"
	case "19":
		return "ecp256"
	case "20":
		return "ecp384"
	case "21":
		return "ecp521"
	case "":
		return "modp2048"
	default:
		return dh
	}
}

// mlkemToken: 后量子 ML-KEM 强度档 → strongSwan 6.x 原生 ml 插件令牌。
// 空=不启用 PQC。仅 ML-KEM-512/768/1024（FIPS 203）。
func mlkemToken(strength string) string {
	switch strings.ToLower(strength) {
	case "mlkem512", "ml-kem-512", "512":
		return "mlkem512"
	case "mlkem768", "ml-kem-768", "768":
		return "mlkem768"
	case "mlkem1024", "ml-kem-1024", "1024":
		return "mlkem1024"
	default:
		return ""
	}
}

// IKEProposal: 阶段一提议串 enc-integ[-prf]-dh[-ke1_mlkemXXX]。
// PQC 启用时按 RFC 9370 在经典 DH 之后追加一个 ML-KEM 抗量子密钥交换（混合，非纯 PQC）。
// 例：sm4-sm3-prfsm3-ecp256-ke1_mlkem768（国密 + 后量子混合）。
func IKEProposal(p model.Policy) string {
	parts := []string{proposalToken(p.IKEEnc), proposalToken(p.IKEAuth)}
	if p.IKEPRF != "" {
		parts = append(parts, prfToken(p.IKEPRF))
	}
	parts = append(parts, dhToken(p.DHGroup))
	if t := mlkemToken(p.PQCGroup); t != "" {
		parts = append(parts, "ke1_"+t) // RFC 9370 追加密钥交换 1
	}
	return strings.Join(parts, "-")
}

// ESPProposal: 阶段二提议串 enc-auth[-dh][-ke1_mlkemXXX]（PFS/PQC 时追加）。
func ESPProposal(p model.Policy) string {
	parts := []string{proposalToken(p.ESPEnc), proposalToken(p.ESPAuth)}
	if p.PFS {
		g := p.PFSGroup
		if g == "" {
			g = p.DHGroup
		}
		parts = append(parts, dhToken(g))
		if t := mlkemToken(p.PQCGroup); t != "" {
			parts = append(parts, "ke1_"+t)
		}
	}
	return strings.Join(parts, "-")
}

// AHProposal: ESP+AH 时的 AH 提议（仅完整性算法[+PFS dh/ke1]，AH 无加密）。
func AHProposal(p model.Policy) string {
	parts := []string{proposalToken(p.ESPAuth)}
	if p.PFS {
		g := p.PFSGroup
		if g == "" {
			g = p.DHGroup
		}
		parts = append(parts, dhToken(g))
		if t := mlkemToken(p.PQCGroup); t != "" {
			parts = append(parts, "ke1_"+t)
		}
	}
	return strings.Join(parts, "-")
}

func protoHasAH(proto string) bool { return strings.Contains(strings.ToUpper(proto), "AH") }

// ── 校验（防配置注入/路径穿越；对齐烛龙 Validate）─────────────────────

var identRE = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

func hasUnsafe(s string) bool {
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '"' || r == '{' || r == '}' || r < 0x20 {
			return true
		}
	}
	return false
}

var (
	encAlgs   = map[string]bool{"DES": true, "3DES": true, "AES128": true, "AES192": true, "AES256": true, "SM4": true}
	authAlgs  = map[string]bool{"MD5": true, "SHA1": true, "SHA256": true, "SHA384": true, "SHA512": true, "SM3": true}
	dhGroups  = map[string]bool{"1": true, "2": true, "5": true, "14": true, "15": true, "16": true, "17": true, "18": true, "19": true, "20": true, "21": true}
	mlkemAlgs = map[string]bool{"MLKEM512": true, "MLKEM768": true, "MLKEM1024": true}
)

func inSet(set map[string]bool, v string) bool { return v == "" || set[strings.ToUpper(v)] }

// Validate 在下发前校验策略，挡住会破坏 swanctl 配置或穿越文件系统的输入。
func Validate(p model.Policy) error {
	if !identRE.MatchString(p.Name) {
		return fmt.Errorf("隧道名仅允许字母数字 . _ - 且不超过 64 字符：%q", p.Name)
	}
	for label, v := range map[string]string{
		"localAddr": p.LocalAddr, "peerAddr": p.PeerAddr, "srcTs": p.SrcTS, "dstTs": p.DstTS,
		"localId": p.LocalID, "peerId": p.PeerID, "localCert": p.LocalCert, "caCert": p.CACert, "psk": p.PSK,
	} {
		if hasUnsafe(v) {
			return fmt.Errorf("字段 %s 含非法字符（换行/引号/花括号/控制符）", label)
		}
	}
	switch strings.ToLower(p.TSProto) {
	case "", "tcp", "udp", "icmp":
	default:
		return fmt.Errorf("流量协议限定仅支持 tcp/udp/icmp：%q", p.TSProto)
	}
	for label, v := range map[string]string{"ikeEnc": p.IKEEnc, "espEnc": p.ESPEnc} {
		if !inSet(encAlgs, v) {
			return fmt.Errorf("%s 加密算法不支持：%q（DES/3DES/AES128/AES192/AES256/SM4）", label, v)
		}
	}
	for label, v := range map[string]string{"ikeAuth": p.IKEAuth, "espAuth": p.ESPAuth, "ikePrf": p.IKEPRF} {
		if !inSet(authAlgs, v) {
			return fmt.Errorf("%s 认证/PRF 算法不支持：%q（MD5/SHA1/SHA256/SHA384/SHA512/SM3）", label, v)
		}
	}
	if !inSet(dhGroups, p.DHGroup) {
		return fmt.Errorf("dhGroup DH 组不支持：%q（1/2/5/14/15/16/17/18/19/20/21）", p.DHGroup)
	}
	if p.PFS && !inSet(dhGroups, p.PFSGroup) {
		return fmt.Errorf("pfsGroup DH 组不支持：%q", p.PFSGroup)
	}
	// 后量子：强度档枚举 + 仅 IKEv2（RFC 9242 IKE_INTERMEDIATE）+ 拒绝纯 PQC（恒混合）。
	if p.PQCGroup != "" {
		if !mlkemAlgs[strings.ToUpper(p.PQCGroup)] {
			return fmt.Errorf("pqcGroup 后量子算法不支持：%q（mlkem512/mlkem768/mlkem1024）", p.PQCGroup)
		}
		if p.IKEVersion == "V1" {
			return fmt.Errorf("后量子（PQC/ML-KEM）混合密钥交换仅支持 IKEv2")
		}
	}
	return nil
}

// RenderSwanctlConf 把策略渲染为 strongSwan swanctl 配置（conf.d/<name>.conf）。对齐烛龙。
func RenderSwanctlConf(p model.Policy) string {
	ver := "2"
	if p.IKEVersion == "V1" {
		ver = "1"
	}
	auth := "psk"
	cert := p.Auth == "sm2" || p.Auth == "rsa"
	if cert {
		auth = "pubkey"
	}
	// swanctl child dpd_action 仅支持 clear|trap|restart；hold 是旧 ipsec.conf(stroke) 语法，
	// swanctl 下会判为非法导致整条连接被丢弃，故映射 hold→trap。
	dpd := map[string]string{"hold": "trap", "trap": "trap", "restart": "restart", "clear": "clear"}[p.DPDAction]
	if dpd == "" {
		dpd = "trap"
	}
	remoteAddrs := p.PeerAddr
	if p.PeerIsFQDN {
		remoteAddrs = "%any"
	}
	espMode := p.ESPMode
	if espMode == "" {
		espMode = "tunnel"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "connections {\n  %s {\n", p.Name)
	fmt.Fprintf(&b, "    version = %s\n", ver)
	fmt.Fprintf(&b, "    local_addrs  = %s\n", p.LocalAddr)
	fmt.Fprintf(&b, "    remote_addrs = %s\n", remoteAddrs)
	fmt.Fprintf(&b, "    proposals = %s\n", IKEProposal(p))
	if p.IKEMode == "aggressive" {
		fmt.Fprintf(&b, "    aggressive = yes\n")
	}
	if p.NATT {
		fmt.Fprintf(&b, "    encap = yes\n")
	}
	if p.DPDDelay > 0 {
		fmt.Fprintf(&b, "    dpd_delay = %ds\n", p.DPDDelay)
	}
	if p.DPDTimeout > 0 {
		fmt.Fprintf(&b, "    dpd_timeout = %ds\n", p.DPDTimeout)
	}
	if p.IKELife > 0 {
		fmt.Fprintf(&b, "    rekey_time = %ds\n", p.IKELife)
	}
	fmt.Fprintf(&b, "    local {\n      auth = %s\n", auth)
	if cert && p.LocalCert != "" {
		fmt.Fprintf(&b, "      certs = %s\n", p.LocalCert)
	}
	fmt.Fprintf(&b, "      id = %q\n    }\n", p.LocalID)
	fmt.Fprintf(&b, "    remote {\n      auth = %s\n", auth)
	if cert && p.CACert != "" {
		fmt.Fprintf(&b, "      cacerts = %s\n", p.CACert)
	}
	fmt.Fprintf(&b, "      id = %q\n    }\n", p.PeerID)
	srcTS, dstTS := p.SrcTS, p.DstTS
	if p.TSProto != "" {
		srcTS = fmt.Sprintf("%s[%s]", srcTS, strings.ToLower(p.TSProto))
		dstTS = fmt.Sprintf("%s[%s]", dstTS, strings.ToLower(p.TSProto))
	}
	fmt.Fprintf(&b, "    children {\n      %s-c {\n", p.Name)
	fmt.Fprintf(&b, "        mode = %s\n", espMode)
	fmt.Fprintf(&b, "        esp_proposals = %s\n", ESPProposal(p))
	if protoHasAH(p.Proto) { // ESP+AH：补 AH 提议（此前被静默丢弃）
		fmt.Fprintf(&b, "        ah_proposals = %s\n", AHProposal(p))
	}
	fmt.Fprintf(&b, "        local_ts  = %s\n", srcTS)
	fmt.Fprintf(&b, "        remote_ts = %s\n", dstTS)
	if p.ESPLife > 0 {
		fmt.Fprintf(&b, "        life_time = %ds\n", p.ESPLife)
	}
	if p.LifeBytes > 0 {
		fmt.Fprintf(&b, "        life_bytes = %d\n", p.LifeBytes)
	}
	if p.ReplayWindow > 0 {
		fmt.Fprintf(&b, "        replay_window = %d\n", p.ReplayWindow)
	}
	fmt.Fprintf(&b, "        dpd_action = %s\n", dpd)
	fmt.Fprintf(&b, "        start_action = trap\n")
	fmt.Fprintf(&b, "      }\n    }\n  }\n}\n")
	return b.String()
}

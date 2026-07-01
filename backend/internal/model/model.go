// Package model holds the DTOs shared across the management-plane backend.
// Field semantics are aligned with the reverse-engineered firmware
// (strongSwan 6.0.0 swanctl/VICI + VPP 25.10), so they map 1:1 onto the
// Vue/Arco frontend forms.
package model

// Role — 三员分立 (separation of three officers, 等保/商密 requirement).
type Role string

const (
	RoleSystem Role = "系统管理员" // device/network/ops config
	RoleSecure Role = "安全管理员" // keys, certs, password policy
	RoleAudit  Role = "审计管理员" // read-only: logs/audit
)

// Admin — a management user.
type Admin struct {
	ID        int64  `json:"id"`
	Account   string `json:"account"`
	Role      Role   `json:"role"`
	Enabled   bool   `json:"enabled"`
	HasCert   bool   `json:"hasCert"`
	RealName  string `json:"realName"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	CreatedAt string `json:"createdAt"`
	// PassHash is never serialized to the API.
	PassHash string `json:"-"`
}

// Policy — an IPsec connection (= swanctl conf.d/<name>.conf).
type Policy struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Enabled   bool   `json:"enabled"`
	LocalAddr string `json:"localAddr"`
	PeerAddr  string `json:"peerAddr"`
	SrcTS     string `json:"srcTs"` // 待加密数据流-源 (local_ts)
	DstTS     string `json:"dstTs"` // 待加密数据流-目的 (remote_ts)

	// 认证: psk | rsa | sm2
	Auth      string `json:"auth"`
	PSK       string `json:"psk,omitempty"`
	Cert      string `json:"cert,omitempty"`
	LocalID   string `json:"localId"`
	PeerID    string `json:"peerId"`
	LocalCert string `json:"localCert,omitempty"` // 本端证书文件名（SM2/RSA），swanctl/x509
	CACert    string `json:"caCert,omitempty"`    // CA 信任锚文件名，swanctl/x509ca

	// 阶段一 IKE_SA（穷举可配，对齐烛龙）
	IKEVersion string `json:"ikeVersion"`       // V1 | V2
	IKEMode    string `json:"ikeMode"`          // main | aggressive（IKEv1）
	IKEEnc     string `json:"ikeEnc"`           // DES|3DES|AES128|AES192|AES256|SM4
	IKEAuth    string `json:"ikeAuth"`          // MD5|SHA1|SHA256|SHA384|SHA512|SM3
	IKEPRF     string `json:"ikePrf,omitempty"` // 阶段一 PRF（空=取认证算法对应 PRF）
	DHGroup    string `json:"dhGroup"`          // 1|2|5|14|15|16|17|18|19|20|21
	IKELife    int    `json:"ikeLifetime"`

	// 阶段二 CHILD_SA (ESP)
	ESPMode  string `json:"espMode"` // tunnel | transport
	Proto    string `json:"proto"`   // ESP | ESP+AH
	ESPEnc   string `json:"espEnc"`
	ESPAuth  string `json:"espAuth"`
	PFS      bool   `json:"pfs"`
	PFSGroup string `json:"pfsGroup,omitempty"` // PFS 的 DH 组（空=取 DHGroup）
	ESPLife  int    `json:"espLifetime"`

	// 后量子（PQC，对齐烛龙 IPSEC 新增）——RFC 9370 混合密钥交换：
	// 经典 DH（DHGroup）之外再叠加一个 ML-KEM 抗量子密钥交换（ke1_mlkemXXX）。
	// 空=不启用 PQC；可选 mlkem512 | mlkem768 | mlkem1024。
	PQCGroup string `json:"pqcGroup,omitempty"`

	// 组网/隧道丰富化（零值=向后兼容）
	NATT         bool   `json:"natt,omitempty"`
	PeerIsFQDN   bool   `json:"peerIsFqdn,omitempty"`
	LifeBytes    int64  `json:"lifeBytes,omitempty"`
	ReplayWindow int    `json:"replayWindow,omitempty"`
	TSProto      string `json:"tsProto,omitempty"`  // tcp|udp|icmp
	Topology     string `json:"topology,omitempty"` // point|star|hub-spoke（仅元数据）

	// DPD
	DPDDelay   int    `json:"dpdDelay"`
	DPDTimeout int    `json:"dpdTimeout"`
	DPDAction  string `json:"dpdAction"`

	CreatedAt string `json:"createdAt"`
}

// SA — a live Security Association (= status.sh / VICI list-sas). Not persisted.
type SA struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	LocalAddr string `json:"localAddr"`
	PeerAddr  string `json:"peerAddr"`
	InBytes   string `json:"inBytes"`
	OutBytes  string `json:"outBytes"`
	SrcNet    string `json:"srcNet"`
	DstNet    string `json:"dstNet"`
	IKE       string `json:"ike"`
	Proto     string `json:"proto"` // e.g. SM4-SM3
}

// Cert — an IPsec certificate (= etc/swanctl/x509).
type Cert struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Issuer    string `json:"issuer"`
	UpdatedAt string `json:"updatedAt"`
	Validity  string `json:"validity"`
}

// CACert — a third-party root CA (= etc/swanctl/x509ca, e.g. SM2_CA.crt).
type CACert struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Subject string `json:"subject"`
	Alg     string `json:"alg"` // SM2 | RSA | ECDSA
	Status  string `json:"status"`
}

// LogEntry — system/operation/ipsec log row.
type LogEntry struct {
	ID      int64  `json:"id"`
	Kind    string `json:"-"`
	Module  string `json:"module,omitempty"`
	User    string `json:"user,omitempty"`
	LocalIP string `json:"localIp,omitempty"`
	DstIP   string `json:"dstIp,omitempty"`
	Content string `json:"content"`
	Level   string `json:"level,omitempty"`
	IP      string `json:"ip,omitempty"`
	Time    string `json:"time"`
	HMAC    string `json:"hmac,omitempty"` // 审计链指纹（前12位，操作日志）
}

// Nic / Route / Bond — data-plane network objects (VPP + boot.cfg).
type Nic struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	IPv4   string `json:"ipv4"`
	GW4    string `json:"gw4"`
	IPv6   string `json:"ipv6"`
	GW6    string `json:"gw6"`
}

type Route struct {
	ID       int64  `json:"id"`
	Dest     string `json:"dest"`
	Gateway  string `json:"gateway"`
	Iface    string `json:"iface"`
	Priority int    `json:"priority"`
	Type     string `json:"type"`
}

// SelfCheckRecord — GM/T crypto self-test record.
type SelfCheckRecord struct {
	ID     int64  `json:"id"`
	Type   string `json:"type"`
	Result string `json:"result"`
	Time   string `json:"time"`
}

// Overview — dashboard summary.
type Overview struct {
	SystemStatus string  `json:"systemStatus"`
	BootTime     string  `json:"bootTime"`
	Uptime       string  `json:"uptime"`
	License      string  `json:"license"`
	CPU          float64 `json:"cpu"`
	Memory       float64 `json:"memory"`
	Disk         float64 `json:"disk"`
}

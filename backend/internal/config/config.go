package config

import (
	"fmt"
	"os"
)

// 内置默认签名密钥 —— 仅供 dev/mock 使用；real(生产) 必须经环境变量覆盖。
const (
	defaultJWTSecret = "zhulong-ipsec-dev-secret-change-me"
	defaultAuditKey  = "zhulong-audit-sm3-chain-key-change-me"
)

// Config holds runtime configuration, overridable via environment variables.
type Config struct {
	Addr      string // HTTP listen address
	DBPath    string // SQLite file
	JWTSecret string // token signing secret
	// Driver selects how the backend talks to the appliance:
	//   "mock"  — in-memory fakes (dev / macOS, no strongSwan/VPP needed)
	//   "real"  — live govici / govpp / system commands (build with -tags real)
	Driver string
	// TLS: "off" (plain HTTP, default) | "tlcp" (国密 TLCP via gotlcp+gmsm)
	TLS        string
	TLSCertDir string
	// AuditKey signs the HMAC-SM3 tamper-evident audit chain.
	// Production: keep in a 密码卡/HSM, not an env var.
	AuditKey string
	// WebDir, if set, makes the backend also serve the built frontend (SPA)
	// so a single process serves both UI and API. Empty = API only.
	WebDir string
}

func Load() Config {
	return Config{
		Addr:       env("MGMT_ADDR", ":8088"),
		DBPath:     env("MGMT_DB", "zhulong.db"),
		JWTSecret:  env("MGMT_SECRET", defaultJWTSecret),
		Driver:     env("MGMT_DRIVER", "mock"),
		TLS:        env("MGMT_TLS", "off"),
		TLSCertDir: env("MGMT_TLS_DIR", "certs"),
		AuditKey:   env("MGMT_AUDIT_KEY", defaultAuditKey),
		WebDir:     env("MGMT_WEB", ""),
	}
}

// EnsureSecrets 在生产(real 驱动)下拒绝以内置默认签名密钥启动：
// 默认 JWT 密钥可被伪造任意 uid/role 的令牌；默认审计密钥可被伪造/重算审计链。
// dev/mock 允许默认值以便本机开箱即用。
func (c Config) EnsureSecrets() error {
	if c.Driver != "real" {
		return nil
	}
	if c.JWTSecret == "" || c.JWTSecret == defaultJWTSecret {
		return fmt.Errorf("MGMT_SECRET 未配置或仍为内置默认值，拒绝启动（可被伪造 JWT 令牌）")
	}
	if c.AuditKey == "" || c.AuditKey == defaultAuditKey {
		return fmt.Errorf("MGMT_AUDIT_KEY 未配置或仍为内置默认值，拒绝启动（审计链可被伪造）")
	}
	return nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

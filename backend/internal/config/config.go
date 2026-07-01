package config

import "os"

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
		JWTSecret:  env("MGMT_SECRET", "zhulong-ipsec-dev-secret-change-me"),
		Driver:     env("MGMT_DRIVER", "mock"),
		TLS:        env("MGMT_TLS", "off"),
		TLSCertDir: env("MGMT_TLS_DIR", "certs"),
		AuditKey:   env("MGMT_AUDIT_KEY", "zhulong-audit-sm3-chain-key-change-me"),
		WebDir:     env("MGMT_WEB", ""),
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

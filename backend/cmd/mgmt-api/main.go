// Command mgmt-api is the management-plane backend for the 烛龙 国密 IPSEC VPN
// gateway. It orchestrates strongSwan (VICI) + VPP (data plane) + the OS, and
// serves the Vue/Arco admin console over a REST API.
//
// Default build uses in-memory mock drivers so it runs anywhere (e.g. macOS,
// no strongSwan/VPP needed). On the appliance, build with the real drivers
// (see internal/drivers/*/*_real.go.example and README).
package main

import (
	"crypto/tls"
	"log"
	"net/http"

	"github.com/zhulong/ipsec-gateway-backend/internal/api"
	"github.com/zhulong/ipsec-gateway-backend/internal/audit"
	"github.com/zhulong/ipsec-gateway-backend/internal/auth"
	"github.com/zhulong/ipsec-gateway-backend/internal/config"
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers"
	"github.com/zhulong/ipsec-gateway-backend/internal/gmtls"
	"github.com/zhulong/ipsec-gateway-backend/internal/model"
	"github.com/zhulong/ipsec-gateway-backend/internal/store"
)

func main() {
	cfg := config.Load()
	if err := cfg.EnsureSecrets(); err != nil {
		log.Fatalf("拒绝以不安全配置启动: %v", err)
	}

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()
	st.SetAuditKey([]byte(cfg.AuditKey)) // HMAC-SM3 tamper-evident audit chain
	seed(st)

	// drivers: compiled-in set (mock by default, `-tags real` for the appliance)
	viciDrv := drivers.NewVici(func() []model.Policy {
		ps, _ := st.ListPolicies()
		return ps
	})
	_ = viciDrv.Reload() // load persisted policies on boot

	srv := &api.Server{
		St:     st,
		Auth:   auth.New(cfg.JWTSecret),
		Audit:  audit.New(st),
		Vici:   viciDrv,
		Vpp:    drivers.NewVpp(),
		Sys:    drivers.NewSystem(),
		WebDir: cfg.WebDir,
	}

	handler := srv.Handler()
	log.Printf("烛龙 IPSEC VPN 网关 管理后端 启动: %s (driver=%s, tls=%s, db=%s)", cfg.Addr, drivers.Kind, cfg.TLS, cfg.DBPath)
	log.Printf("默认账号: admin / admin123 (安全管理员)，sysadmin / auditor 同密码")

	if cfg.TLS == "tlcp" {
		ln, err := gmtls.Listener(cfg.Addr, cfg.TLSCertDir)
		if err != nil {
			log.Fatalf("国密 TLCP 启动失败: %v", err)
		}
		log.Printf("国密 TLS(TLCP) 已启用 — %s", gmtls.Describe(cfg.TLSCertDir))
		if err := http.Serve(ln, handler); err != nil {
			log.Fatal(err)
		}
		return
	}
	if cfg.TLS == "https" {
		tc, err := stdTLSConfig(cfg.TLSCertDir)
		if err != nil {
			log.Fatalf("HTTPS 启动失败: %v", err)
		}
		ln, err := tls.Listen("tcp", cfg.Addr, tc)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("标准 TLS(HTTPS) 已启用（自签证书目录 %s；浏览器首次需信任）", cfg.TLSCertDir)
		if err := http.Serve(ln, handler); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := http.ListenAndServe(cfg.Addr, handler); err != nil {
		log.Fatal(err)
	}
}

// seed creates the 三员 accounts and a few sample policies on first run.
func seed(st *store.Store) {
	n, _ := st.CountAdmins()
	if n > 0 {
		return
	}
	log.Println("首次启动：初始化三员账号与示例数据")
	officers := []struct {
		acc  string
		role model.Role
		name string
	}{
		{"admin", model.RoleSecure, "安全管理员"},
		{"sysadmin", model.RoleSystem, "系统管理员"},
		{"auditor", model.RoleAudit, "审计管理员"},
	}
	for _, o := range officers {
		_ = st.CreateAdmin(&model.Admin{
			Account: o.acc, Role: o.role, Enabled: true, HasCert: true,
			RealName: o.name, Phone: "13000000000", Email: o.acc + "@zhulong.local",
			CreatedAt: "2024/01/01", PassHash: auth.HashPassword("admin123"),
		})
	}

	for i := 1; i <= 3; i++ {
		_ = st.CreatePolicy(&model.Policy{
			Name: pname(i), Enabled: true, LocalAddr: "1.1.1.1", PeerAddr: "2.2.2.2",
			SrcTS: "172.81.0.0/21", DstTS: "172.16.16.0/21",
			Auth: []string{"psk", "rsa", "sm2"}[i%3], LocalID: "10.50.91.200", PeerID: "10.50.91.199",
			IKEVersion: "V2", IKEMode: "main", IKEEnc: "SM4", IKEAuth: "SM3", DHGroup: "18", IKELife: 28800,
			ESPMode: "tunnel", Proto: "ESP", ESPEnc: "SM4", ESPAuth: "SM3", PFS: false, ESPLife: 28800,
			DPDDelay: 30, DPDTimeout: 120, DPDAction: "hold", CreatedAt: "2024/12/20 00:00",
		})
	}
	_ = st.CreateCA(&model.CACert{Name: "SM2 国密根CA", Subject: "CN=SM2_CA,O=烛龙", Alg: "SM2", Status: "有效"})
	_ = st.CreateCA(&model.CACert{Name: "RSA 根CA", Subject: "CN=RSA_CA,O=烛龙", Alg: "RSA", Status: "有效"})
	_ = st.CreateCert(&model.Cert{Name: "SM2-本端签名证书", Type: "签名", Issuer: "烛龙", UpdatedAt: "2024/10/13 00:00", Validity: "2024/11/21 至 2025/11/21"})
}

func pname(i int) string { return "policy" + string(rune('0'+i)) }

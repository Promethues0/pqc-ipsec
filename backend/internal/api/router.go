package api

import (
	"net/http"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

// routes registers all authenticated endpoints. RBAC is applied per-route.
func (s *Server) routes(m *http.ServeMux) {
	sys := model.RoleSystem
	sec := model.RoleSecure

	// auth / session
	m.HandleFunc("GET /api/auth/me", s.me)
	m.HandleFunc("POST /api/auth/logout", s.logout)

	// dashboard
	m.HandleFunc("GET /api/dashboard/overview", s.overview)
	m.HandleFunc("GET /api/dashboard/traffic", s.traffic)

	// IPSec VPN — policies (system admin writes; everyone reads)
	m.HandleFunc("GET /api/ipsec/policies", s.listPolicies)
	m.HandleFunc("POST /api/ipsec/policies", guard(sys, s.createPolicy))
	m.HandleFunc("PUT /api/ipsec/policies/{id}", guard(sys, s.updatePolicy))
	m.HandleFunc("DELETE /api/ipsec/policies/{id}", guard(sys, s.deletePolicy))
	m.HandleFunc("POST /api/ipsec/reload", guard(sys, s.reloadPolicies))
	m.HandleFunc("GET /api/ipsec/sas", s.listSAs)
	// certs (security admin)
	m.HandleFunc("GET /api/ipsec/certs", s.listCerts)
	m.HandleFunc("POST /api/ipsec/certs", guard(sec, s.importCert))
	m.HandleFunc("DELETE /api/ipsec/certs/{id}", guard(sec, s.deleteCert))
	m.HandleFunc("GET /api/ipsec/cas", s.listCAs)
	m.HandleFunc("POST /api/ipsec/cas", guard(sec, s.saveCA))
	m.HandleFunc("DELETE /api/ipsec/cas/{id}", guard(sec, s.deleteCA))

	// admins — 三员 (security admin manages users)
	m.HandleFunc("GET /api/admins", s.listAdmins)
	m.HandleFunc("POST /api/admins", guard(sec, s.createAdmin))
	m.HandleFunc("DELETE /api/admins/{id}", guard(sec, s.deleteAdmin))
	m.HandleFunc("POST /api/admins/{id}/reset-password", guard(sec, s.resetPassword))

	// network (system admin)
	m.HandleFunc("GET /api/network/nics", s.listNics)
	m.HandleFunc("GET /api/network/routes", s.listRoutes)
	m.HandleFunc("POST /api/network/routes", guard(sys, s.addRoute))
	m.HandleFunc("DELETE /api/network/routes", guard(sys, s.delRoute)) // fields via query (dest/gateway/iface/id)
	m.HandleFunc("GET /api/network/bonds", s.listBonds)
	m.HandleFunc("POST /api/network/bonds", guard(sys, s.addBond))
	m.HandleFunc("DELETE /api/network/bonds", guard(sys, s.delBond)) // name via query

	// logs
	m.HandleFunc("GET /api/logs/audit/verify", s.verifyAudit) // 审计链完整性校验（精确路由优先于 {kind}）
	m.HandleFunc("GET /api/logs/{kind}", s.listLogs)

	// maintenance
	m.HandleFunc("GET /api/maint/selfcheck", s.selfCheckRecords)
	m.HandleFunc("POST /api/maint/selfcheck", guard(sys, s.runSelfCheck))
	m.HandleFunc("GET /api/maint/monitor", s.monitor)
	m.HandleFunc("POST /api/maint/ping", guard(sys, s.opsPing))
	m.HandleFunc("POST /api/maint/port", guard(sys, s.opsPort))
	m.HandleFunc("GET /api/maint/debug-log", s.opsDebug)
	m.HandleFunc("POST /api/maint/action", guard(sys, s.deviceAction))
	m.HandleFunc("GET /api/maint/update", s.updateInfo)
	m.HandleFunc("POST /api/maint/upgrade", guard(sys, s.upgrade))
	m.HandleFunc("GET /api/maint/backups", s.listBackups)
	m.HandleFunc("POST /api/maint/backups", guard(sys, s.createBackup))
	m.HandleFunc("DELETE /api/maint/backups/{id}", guard(sys, s.deleteBackup))

	// settings (exact routes win over the generic {key})
	m.HandleFunc("GET /api/settings/version", s.version)
	m.HandleFunc("GET /api/settings/ha", s.haStatus)
	m.HandleFunc("POST /api/settings/ha/configure", guard(sys, s.haConfigure))
	m.HandleFunc("POST /api/settings/ha/switch", guard(sys, s.haSwitch))
	m.HandleFunc("POST /api/settings/ha/sync", guard(sys, s.haSync))
	m.HandleFunc("GET /api/settings/license", s.license)
	m.HandleFunc("GET /api/settings/{key}", s.getSetting)
	m.HandleFunc("PUT /api/settings/{key}", s.putSetting)
}

// guard applies role-based access control to a write handler.
func guard(role model.Role, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c := claims(r)
		if c == nil || c.Role != role {
			fail(w, 403, "无权限，需要角色: "+string(role))
			return
		}
		h(w, r)
	}
}

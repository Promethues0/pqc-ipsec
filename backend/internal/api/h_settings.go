package api

import (
	"net/http"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

// Generic key/value settings for config-only pages (date/time, product custom,
// login policy, syslog). Stored in the settings table. version/ha/license have
// dedicated handlers (registered as exact routes, which win over {key}).

var settingDefaults = map[string]any{
	"datetime":       map[string]any{"mode": "ntp", "ntp": "ntp.aliyun.com", "interval": 60, "tz": "Asia/Shanghai", "time": ""},
	"product":        map[string]any{"nameMode": "custom", "name": "烛龙 IPSEC VPN 网关", "vendorMode": "custom", "vendor": "烛龙", "slogan": "国密 SM2/SM3/SM4 · 后量子 ML-KEM · 三员管理", "color": "#B4552D", "logo": map[string]string{"login": "custom", "console": "custom", "favicon": "custom"}},
	"login-policy":   map[string]any{"elements": []string{"upper", "lower", "digit", "symbol"}, "min": 8, "max": 64, "expire": 90, "timeoutEnabled": true, "timeoutMinutes": 30, "ukey": true},
	"syslog-other":   map[string]any{"level": "debug", "keepDays": 180, "capacity": 500},
	"syslog-servers": []map[string]any{{"id": 1, "host": "10.50.91.10", "port": 514, "proto": "UDP", "level": "info", "enabled": true}},
	"backup-policy":  map[string]any{"auto": true, "cycle": "daily", "keep": 7},
}

// settings that only the 安全管理员 may write; others default to 系统管理员.
var settingSecure = map[string]bool{"login-policy": true, "syslog-other": true, "syslog-servers": true}

func (s *Server) getSetting(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	def, known := settingDefaults[key]
	if !known {
		fail(w, 404, "未知配置项: "+key)
		return
	}
	var v any
	found, err := s.St.GetSetting("cfg."+key, &v)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if !found {
		v = def
	}
	ok(w, v)
}

func (s *Server) putSetting(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if _, known := settingDefaults[key]; !known {
		fail(w, 404, "未知配置项: "+key)
		return
	}
	// RBAC
	c := claims(r)
	want := model.RoleSystem
	if settingSecure[key] {
		want = model.RoleSecure
	}
	if c == nil || c.Role != want {
		fail(w, 403, "无权限，需要角色: "+string(want))
		return
	}
	var v any
	if err := decode(r, &v); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if err := s.St.SetSetting("cfg."+key, v); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Audit.Log(r, "修改配置 "+key, "信息")
	ok(w, v)
}

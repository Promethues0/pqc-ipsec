package api

import "net/http"

// High-availability (keepalived/VRRP). The HA config (mode/vip/peer) is stored
// in settings; live node status comes from the system driver. Configure renders
// keepalived.conf (real driver); switch/sync trigger failover / config rsync.

type haConfig struct {
	Mode    string `json:"mode"` // single | primary
	LocalIP string `json:"localIp"`
	PeerIP  string `json:"peerIp"`
	VIP     string `json:"vip"`
}

func (s *Server) haStatus(w http.ResponseWriter, _ *http.Request) {
	base := s.Sys.HAStatus() // live nodes + syncState
	var cfg haConfig
	if found, _ := s.St.GetSetting("ha.config", &cfg); found {
		base["mode"] = cfg.Mode
		if cfg.VIP != "" {
			base["vip"] = cfg.VIP
		}
	}
	ok(w, base)
}

func (s *Server) haConfigure(w http.ResponseWriter, r *http.Request) {
	var cfg haConfig
	if err := decode(r, &cfg); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if cfg.Mode == "" {
		cfg.Mode = "primary"
	}
	if cfg.LocalIP == "" || cfg.PeerIP == "" || cfg.VIP == "" {
		fail(w, 1, "请完善本机/对端/虚拟 IP")
		return
	}
	if err := s.Sys.HAConfigure(cfg.Mode, cfg.LocalIP, cfg.PeerIP, cfg.VIP); err != nil {
		fail(w, 500, err.Error())
		return
	}
	_ = s.St.SetSetting("ha.config", cfg)
	s.Audit.Log(r, "配置高可用 "+cfg.Mode+" vip="+cfg.VIP, "警告")
	ok(w, cfg)
}

func (s *Server) haSwitch(w http.ResponseWriter, r *http.Request) {
	if err := s.Sys.HASwitch(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Audit.Log(r, "主备切换", "警告")
	ok(w, nil)
}

func (s *Server) haSync(w http.ResponseWriter, r *http.Request) {
	logs := s.Sys.HASync()
	s.Audit.Log(r, "高可用手动同步", "信息")
	ok(w, map[string]any{"log": logs})
}

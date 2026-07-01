package api

import (
	"net/http"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

func (s *Server) overview(w http.ResponseWriter, _ *http.Request) {
	m := s.Sys.Monitor() // CPU/内存/磁盘统一由系统驱动提供（与设备监控同源，避免重复/不一致）
	ok(w, model.Overview{
		SystemStatus: "正常",
		BootTime:     "2024/12/02 22:59",
		Uptime:       "0.79 h",
		License:      "已激活",
		CPU:          asFloat(m["cpu"]), Memory: asFloat(m["mem"]), Disk: asFloat(m["disk"]),
	})
}

func (s *Server) traffic(w http.ResponseWriter, _ *http.Request) {
	rx, tx := s.Vpp.Traffic()
	ok(w, map[string]any{"up": rx, "down": tx})
}

func asFloat(v any) float64 { x, _ := v.(float64); return x }

package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

// listLogs serves system / operation / ipsec logs.
// operation logs come from the audit store; system/ipsec are read from the
// appliance (here: generated). All support pagination + simple filters.
func (s *Server) listLogs(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	var rows []model.LogEntry

	switch kind {
	case "operation":
		rows, _ = s.St.ListOpLogs()
		if u := r.URL.Query().Get("user"); u != "" {
			rows = filter(rows, func(e model.LogEntry) bool { return e.User == u })
		}
		if kw := r.URL.Query().Get("keyword"); kw != "" {
			rows = filter(rows, func(e model.LogEntry) bool { return strings.Contains(e.Content, kw) })
		}
	case "ipsec":
		rows = genIPSecLogs()
		if ip := r.URL.Query().Get("localIp"); ip != "" {
			rows = filter(rows, func(e model.LogEntry) bool { return strings.Contains(e.LocalIP, ip) })
		}
	default: // system
		rows = genSystemLogs()
		if lv := r.URL.Query().Get("level"); lv != "" {
			rows = filter(rows, func(e model.LogEntry) bool { return e.Level == lv })
		}
	}

	page, total := paginate(r, rows)
	okList(w, page, total)
}

// verifyAudit walks the HMAC-SM3 chain and reports integrity (tamper-evidence).
func (s *Server) verifyAudit(w http.ResponseWriter, r *http.Request) {
	res, err := s.St.VerifyChain()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Audit.Log(r, "审计日志完整性校验: "+res.Detail, "信息")
	ok(w, res)
}

func filter(in []model.LogEntry, keep func(model.LogEntry) bool) []model.LogEntry {
	var out []model.LogEntry
	for _, e := range in {
		if keep(e) {
			out = append(out, e)
		}
	}
	return out
}

func genIPSecLogs() []model.LogEntry {
	msgs := []string{"阶段1隧道建立成功", "阶段2隧道建立成功", "IKE_SA 协商成功", "CHILD_SA 重协商", "DPD 检测对端无响应"}
	out := make([]model.LogEntry, 0, 50)
	for i := 1; i <= 50; i++ {
		out = append(out, model.LogEntry{ID: int64(i), Kind: "ipsec", LocalIP: "192.168.1.1", DstIP: "1.1.1.1", Content: msgs[i%len(msgs)], Time: "2024/12/23 00:00"})
	}
	return out
}

func genSystemLogs() []model.LogEntry {
	msgs := []string{"系统启动完成", "VPP 服务已加载", "charon 守护进程启动", "配置已重载", "检测到网卡 eth0 UP"}
	mods := []string{"VPP", "charon", "kernel", "system"}
	lvls := []string{"INFO", "WARN", "ERROR"}
	out := make([]model.LogEntry, 0, 50)
	for i := 1; i <= 50; i++ {
		out = append(out, model.LogEntry{ID: int64(i), Kind: "system", Module: mods[i%4], Content: msgs[i%len(msgs)], Level: lvls[i%3], Time: fmt.Sprintf("2024/12/%02d 08:%02d", (i%28)+1, i%60)})
	}
	return out
}

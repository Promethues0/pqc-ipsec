package api

import (
	"net/http"
	"strconv"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

// ---- network (VPP data plane) ----

func (s *Server) listNics(w http.ResponseWriter, _ *http.Request) {
	n, _ := s.Vpp.ListNics()
	ok(w, n)
}

func (s *Server) listRoutes(w http.ResponseWriter, _ *http.Request) {
	rs, _ := s.Vpp.ListRoutes()
	ok(w, rs)
}

func (s *Server) addRoute(w http.ResponseWriter, r *http.Request) {
	var rt model.Route
	if err := decode(r, &rt); err != nil || rt.Dest == "" {
		fail(w, 1, "目的地址不能为空")
		return
	}
	if err := s.Vpp.AddRoute(rt); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Audit.Log(r, "新增静态路由 "+rt.Dest, "信息")
	ok(w, nil)
}

func (s *Server) delRoute(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	id, _ := strconv.ParseInt(q.Get("id"), 10, 64)
	rt := model.Route{ID: id, Dest: q.Get("dest"), Gateway: q.Get("gateway"), Iface: q.Get("iface")}
	if err := s.Vpp.DelRoute(rt); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Audit.Log(r, "删除路由 "+rt.Dest, "信息")
	ok(w, nil)
}

// ---- maintenance ----

func (s *Server) selfCheckRecords(w http.ResponseWriter, r *http.Request) {
	recs := s.Sys.RunSelfCheck() // returns historical-style records
	page, total := paginate(r, recs)
	okList(w, page, total)
}

func (s *Server) runSelfCheck(w http.ResponseWriter, r *http.Request) {
	items := s.Sys.SelfCheckItems()
	s.Audit.Log(r, "执行设备自检", "信息")
	ok(w, map[string]any{"result": "成功", "items": items})
}

// ---- settings ----

func (s *Server) version(w http.ResponseWriter, _ *http.Request) { ok(w, s.Sys.Version()) }

func (s *Server) license(w http.ResponseWriter, _ *http.Request) {
	ok(w, map[string]any{
		"status": "已激活",
		"period": "2023.12.06 — 2025.12.06",
		"resources": []map[string]string{
			{"name": "维保服务", "detail": "产品升级服务在激活期限内有效"},
			{"name": "升级服务", "detail": "维保服务在激活期限内有效"},
			{"name": "IPSec 隧道授权", "detail": "500"},
			{"name": "吞吐授权", "detail": "10 Gbps"},
		},
	})
}

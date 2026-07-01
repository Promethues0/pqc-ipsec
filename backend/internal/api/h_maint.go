package api

import (
	"net/http"
	"time"
)

// ---- device monitor ----

func (s *Server) monitor(w http.ResponseWriter, _ *http.Request) { ok(w, s.Sys.Monitor()) }

// ---- ops tools ----

func (s *Server) opsPing(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Host  string `json:"host"`
		Count int    `json:"count"`
	}
	_ = decode(r, &req)
	if req.Host == "" {
		fail(w, 1, "请输入目标IP")
		return
	}
	ok(w, map[string]string{"output": s.Sys.Ping(req.Host, req.Count)})
}

func (s *Server) opsPort(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	}
	_ = decode(r, &req)
	ok(w, map[string]string{"output": s.Sys.PortTest(req.Host, req.Port)})
}

func (s *Server) opsDebug(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]string{"output": s.Sys.DebugLog(r.URL.Query().Get("module"))})
}

// ---- device management ----

func (s *Server) deviceAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
	}
	_ = decode(r, &req)
	if err := s.Sys.Action(req.Action); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Audit.Log(r, "设备操作: "+req.Action, "警告")
	ok(w, nil)
}

// ---- system update ----

func (s *Server) updateInfo(w http.ResponseWriter, _ *http.Request) {
	v := s.Sys.Version()
	ok(w, map[string]string{"version": v["version"], "strongswan": v["strongswan"], "vpp": v["vpp"], "build": v["build"]})
}

func (s *Server) upgrade(w http.ResponseWriter, r *http.Request) {
	if err := s.Sys.Upgrade(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Audit.Log(r, "系统升级", "警告")
	ok(w, nil)
}

// ---- backups (stored as a settings list) ----

type backup struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	Size string `json:"size"`
	Time string `json:"time"`
}

func (s *Server) listBackups(w http.ResponseWriter, _ *http.Request) {
	var list []backup
	if _, err := s.St.GetSetting("maint.backups", &list); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if list == nil {
		list = []backup{{ID: 1, Name: "auto-20241222", Type: "自动", Size: "2.2 MB", Time: "2024/12/22 00:00"}}
	}
	ok(w, list)
}

func (s *Server) createBackup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	_ = decode(r, &req)
	if req.Name == "" {
		fail(w, 1, "请输入备份名称")
		return
	}
	var list []backup
	_, _ = s.St.GetSetting("maint.backups", &list)
	b := backup{ID: time.Now().Unix(), Name: req.Name, Type: "手动", Size: "2.3 MB", Time: time.Now().Format("2006/01/02 15:04")}
	list = append([]backup{b}, list...)
	_ = s.St.SetSetting("maint.backups", list)
	s.Audit.Log(r, "创建备份 "+req.Name, "信息")
	ok(w, b)
}

func (s *Server) deleteBackup(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var list []backup
	_, _ = s.St.GetSetting("maint.backups", &list)
	out := list[:0]
	for _, b := range list {
		if b.ID != id {
			out = append(out, b)
		}
	}
	_ = s.St.SetSetting("maint.backups", out)
	s.Audit.Log(r, "删除备份", "信息")
	ok(w, nil)
}

// ---- network bonds ----

func (s *Server) listBonds(w http.ResponseWriter, _ *http.Request) {
	b, _ := s.Vpp.ListBonds()
	ok(w, b)
}

func (s *Server) addBond(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string   `json:"name"`
		Mode    string   `json:"mode"`
		Members []string `json:"members"`
	}
	_ = decode(r, &req)
	if req.Name == "" {
		fail(w, 1, "请输入逻辑网卡名称")
		return
	}
	if err := s.Vpp.AddBond(req.Name, req.Mode, req.Members); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Audit.Log(r, "创建网口绑定 "+req.Name, "信息")
	ok(w, nil)
}

func (s *Server) delBond(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if err := s.Vpp.DelBond(name); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Audit.Log(r, "删除网口绑定 "+name, "信息")
	ok(w, nil)
}

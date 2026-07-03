package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/vici"
	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

// ---- policies ----

func (s *Server) listPolicies(w http.ResponseWriter, r *http.Request) {
	all, err := s.St.ListPolicies()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if kw := r.URL.Query().Get("keyword"); kw != "" {
		var f []model.Policy
		for _, p := range all {
			if strings.Contains(p.Name, kw) {
				f = append(f, p)
			}
		}
		all = f
	}
	page, total := paginate(r, all)
	okList(w, page, total)
}

func (s *Server) createPolicy(w http.ResponseWriter, r *http.Request) {
	var p model.Policy
	if err := decode(r, &p); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if p.Name == "" {
		fail(w, 1, "策略名称不能为空")
		return
	}
	if err := vici.Validate(p); err != nil {
		fail(w, 1, err.Error())
		return
	}
	p.CreatedAt = time.Now().Format("2006/01/02 15:04")
	if err := s.St.CreatePolicy(&p); err != nil {
		fail(w, 500, err.Error())
		return
	}
	// 下发: 渲染 swanctl conf → VICI load-conn (mock: 记录状态)
	if err := s.Vici.LoadPolicy(p); err != nil {
		fail(w, 500, "策略已保存但下发失败: "+err.Error())
		return
	}
	s.Audit.Log(r, "新建策略 "+p.Name, "信息")
	ok(w, p)
}

func (s *Server) updatePolicy(w http.ResponseWriter, r *http.Request) {
	cur, err := s.St.GetPolicy(pathID(r))
	if err != nil || cur == nil {
		fail(w, 404, "策略不存在")
		return
	}
	var p model.Policy
	if err := decode(r, &p); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	p.ID = cur.ID
	p.CreatedAt = cur.CreatedAt
	if err := vici.Validate(p); err != nil {
		fail(w, 1, err.Error())
		return
	}
	if err := s.St.UpdatePolicy(&p); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if err := s.Vici.LoadPolicy(p); err != nil {
		fail(w, 500, "策略已更新但下发失败: "+err.Error())
		return
	}
	s.Audit.Log(r, "编辑策略 "+p.Name, "信息")
	ok(w, p)
}

func (s *Server) deletePolicy(w http.ResponseWriter, r *http.Request) {
	cur, err := s.St.GetPolicy(pathID(r))
	if err != nil || cur == nil {
		fail(w, 404, "策略不存在")
		return
	}
	_ = s.Vici.UnloadPolicy(cur.Name)
	if err := s.St.DeletePolicy(cur.ID); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Audit.Log(r, "删除策略 "+cur.Name, "信息")
	ok(w, nil)
}

func (s *Server) reloadPolicies(w http.ResponseWriter, r *http.Request) {
	if err := s.Vici.Reload(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.Audit.Log(r, "重载配置 (swanctl --load-all)", "信息")
	ok(w, nil)
}

// ---- SAs (live) ----

func (s *Server) listSAs(w http.ResponseWriter, r *http.Request) {
	sas, err := s.Vici.ListSAs()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	page, total := paginate(r, sas)
	okList(w, page, total)
}

// ---- certs / CAs ----

func (s *Server) listCerts(w http.ResponseWriter, r *http.Request) {
	cs, _ := s.St.ListCerts()
	page, total := paginate(r, cs)
	okList(w, page, total)
}

func (s *Server) importCert(w http.ResponseWriter, r *http.Request) {
	var c model.Cert
	if err := decode(r, &c); err != nil || c.Name == "" {
		fail(w, 1, "证书名称不能为空")
		return
	}
	c.Type, c.Issuer = "签名", "烛龙"
	c.UpdatedAt = time.Now().Format("2006/01/02 15:04")
	c.Validity = "2024/12/23 00:00 至 2025/12/23 00:00"
	_ = s.St.CreateCert(&c)
	s.Audit.Log(r, "导入证书 "+c.Name, "信息")
	ok(w, c)
}

func (s *Server) deleteCert(w http.ResponseWriter, r *http.Request) {
	_ = s.St.DeleteCert(pathID(r))
	s.Audit.Log(r, "删除证书", "信息")
	ok(w, nil)
}

func (s *Server) listCAs(w http.ResponseWriter, _ *http.Request) {
	cs, _ := s.St.ListCAs()
	ok(w, cs)
}

func (s *Server) saveCA(w http.ResponseWriter, r *http.Request) {
	var c model.CACert
	if err := decode(r, &c); err != nil || c.Name == "" {
		fail(w, 1, "CA名称不能为空")
		return
	}
	if c.Alg == "" {
		c.Alg = "SM2"
	}
	if c.ID > 0 {
		_ = s.St.UpdateCA(&c)
		s.Audit.Log(r, "更新CA根证书 "+c.Name, "信息")
	} else {
		c.Status = "有效"
		c.Subject = "CN=" + c.Name + ",O=烛龙"
		_ = s.St.CreateCA(&c)
		s.Audit.Log(r, "导入CA根证书 "+c.Name, "信息")
	}
	ok(w, c)
}

func (s *Server) deleteCA(w http.ResponseWriter, r *http.Request) {
	_ = s.St.DeleteCA(pathID(r))
	s.Audit.Log(r, "删除CA根证书", "信息")
	ok(w, nil)
}

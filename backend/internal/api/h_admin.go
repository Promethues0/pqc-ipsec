package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/zhulong/ipsec-gateway-backend/internal/auth"
	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

func (s *Server) listAdmins(w http.ResponseWriter, r *http.Request) {
	all, _ := s.St.ListAdmins()
	q := r.URL.Query()
	name, role, status := q.Get("name"), q.Get("role"), q.Get("status")
	var f []model.Admin
	for _, a := range all {
		if name != "" && !strings.Contains(a.Account, name) {
			continue
		}
		if role != "" && string(a.Role) != role {
			continue
		}
		if status == "on" && !a.Enabled || status == "off" && a.Enabled {
			continue
		}
		a.PassHash = ""
		f = append(f, a)
	}
	page, total := paginate(r, f)
	okList(w, page, total)
}

type createAdminReq struct {
	Account  string     `json:"account"`
	Role     model.Role `json:"role"`
	Password string     `json:"pwd"`
	RealName string     `json:"realName"`
	Phone    string     `json:"phone"`
	Email    string     `json:"email"`
	HasCert  bool       `json:"hasCert"`
}

func (s *Server) createAdmin(w http.ResponseWriter, r *http.Request) {
	var req createAdminReq
	if err := decode(r, &req); err != nil || req.Account == "" {
		fail(w, 1, "用户名不能为空")
		return
	}
	if req.Password == "" {
		req.Password = "Zhl@123456"
	}
	a := &model.Admin{
		Account: req.Account, Role: req.Role, Enabled: true, HasCert: req.HasCert,
		RealName: req.RealName, Phone: req.Phone, Email: req.Email,
		CreatedAt: time.Now().Format("2006/01/02"),
		PassHash:  auth.HashPassword(req.Password),
	}
	if err := s.St.CreateAdmin(a); err != nil {
		fail(w, 1, "创建失败（用户名可能已存在）")
		return
	}
	s.Audit.Log(r, "创建用户 "+a.Account+" ("+string(a.Role)+")", "信息")
	a.PassHash = ""
	ok(w, a)
}

func (s *Server) deleteAdmin(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	_ = s.St.DeleteAdmins([]int64{id})
	s.Auth.Revoke(id) // 删除用户后其活动 token 立即失效
	s.Audit.Log(r, "删除用户", "信息")
	ok(w, nil)
}

type resetReq struct {
	Mode            string `json:"mode"`            // default | custom
	Password        string `json:"password"`        // for custom
	OfficerPassword string `json:"officerPassword"` // 安全员二次校验
}

// resetPassword implements the 3-step flow: choose mode → 安全员校验 → success.
// The frontend drives the steps; the backend enforces the officer verification.
func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetReq
	if err := decode(r, &req); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	// 三员校验: the calling 安全管理员 must re-enter their own password.
	c := claims(r)
	officer, _ := s.St.GetAdmin(c.UID)
	if officer == nil || !auth.VerifyPassword(req.OfficerPassword, officer.PassHash) {
		fail(w, 1, "安全员密码校验失败")
		return
	}
	target, err := s.St.GetAdmin(pathID(r))
	if err != nil || target == nil {
		fail(w, 404, "用户不存在")
		return
	}
	newPwd := req.Password
	if req.Mode == "default" || newPwd == "" {
		newPwd = "Zhl@123456"
	}
	target.PassHash = auth.HashPassword(newPwd)
	_ = s.St.UpdateAdmin(target)
	s.Auth.Revoke(target.ID) // 改密后该用户旧会话立即失效，须用新密码重登
	s.Audit.Log(r, "重置用户密码 "+target.Account, "警告")

	resp := map[string]any{"ok": true}
	if req.Mode == "default" {
		resp["newPassword"] = newPwd // shown once in UI for default mode
	}
	ok(w, resp)
}

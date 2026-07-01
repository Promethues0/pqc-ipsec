package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/zhulong/ipsec-gateway-backend/internal/auth"
)

type loginReq struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	Captcha   string `json:"captcha"`
	CaptchaId string `json:"captchaId"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := decode(r, &req); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	// 暴力破解防护：按 账号|来源IP 节流，连续失败锁定。
	key := strings.ToLower(req.Username) + "|" + clientIP(r)
	if okAttempt, wait := loginThrottle.allowed(key, time.Now()); !okAttempt {
		s.Audit.Log(r, "登录被拦截(尝试过于频繁，疑似暴力破解): "+req.Username, "警告")
		fail(w, 1, fmt.Sprintf("登录尝试过于频繁，请 %d 秒后再试", int(wait.Seconds())+1))
		return
	}
	// 验证码：连续失败达阈值后强制；前端始终提交则每次都做真实校验。code=2 提示前端刷新验证码。
	needCaptcha := loginThrottle.failCount(key, time.Now()) >= captchaAfterFails
	if needCaptcha && req.CaptchaId == "" {
		fail(w, 2, "请输入验证码")
		return
	}
	if (needCaptcha || req.CaptchaId != "") && !captchas.verify(req.CaptchaId, req.Captcha) {
		s.Audit.Log(r, "登录验证码校验失败: "+req.Username, "警告")
		fail(w, 2, "验证码错误或已过期，请刷新")
		return
	}
	a, err := s.St.GetAdminByAccount(req.Username)
	if err != nil || a == nil || !a.Enabled || !auth.VerifyPassword(req.Password, a.PassHash) {
		loginThrottle.fail(key, time.Now())
		s.Audit.Log(r, "登录失败: "+req.Username, "警告")
		fail(w, 1, "用户名或密码错误")
		return
	}
	loginThrottle.reset(key)
	// 平滑升级：旧 SHA 哈希在登录成功后重算为 argon2id 并落库。
	if auth.NeedsRehash(a.PassHash) {
		a.PassHash = auth.HashPassword(req.Password)
		_ = s.St.UpdateAdmin(a)
	}
	token := s.Auth.Issue(a, 8*time.Hour)
	s.Audit.Log(r, "登录成功", "信息")
	a.PassHash = ""
	ok(w, map[string]any{"token": token, "user": a})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	a, err := s.St.GetAdmin(c.UID)
	if err != nil || a == nil {
		fail(w, 404, "用户不存在")
		return
	}
	a.PassHash = ""
	ok(w, a)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c := claims(r); c != nil {
		s.Auth.Revoke(c.UID) // 服务端吊销该用户当前会话纪元，登出立即失效
	}
	s.Audit.Log(r, "退出登录", "信息")
	ok(w, nil)
}

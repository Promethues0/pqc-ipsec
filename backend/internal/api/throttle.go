package api

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// 登录暴力破解防护：按 账号|来源IP 计数失败，连续失败达阈值后指数退避锁定。
// 进程内内存态（管理面单实例 + HA 主备，足够）。与图形验证码配合：连续失败达
// captchaAfterFails 后服务端强制校验验证码（见 h_captcha.go / h_auth.go），
// 此节流则是登录门的另一道实际防爆破手段。
const (
	loginMaxFails   = 5                // 连续失败达到此数开始锁定
	loginFailWindow = 15 * time.Minute // 失败计数窗口（窗口内无新失败则清零）
	loginBaseLock   = 60 * time.Second // 首次锁定时长（之后每多失败一次翻倍）
	loginMaxLock    = 15 * time.Minute // 锁定时长上限
)

type failRec struct {
	count     int
	first     time.Time
	lockUntil time.Time
}

type throttle struct {
	mu sync.Mutex
	m  map[string]*failRec
}

func newThrottle() *throttle { return &throttle{m: map[string]*failRec{}} }

// loginThrottle 是进程级单例（每进程一个 Server）。
var loginThrottle = newThrottle()

// allowed 报告 key 当前是否可尝试登录；若处于锁定中，返回剩余等待时长。
func (t *throttle) allowed(key string, now time.Time) (bool, time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	r := t.m[key]
	if r == nil {
		return true, 0
	}
	if now.Before(r.lockUntil) {
		return false, r.lockUntil.Sub(now)
	}
	if now.Sub(r.first) > loginFailWindow {
		delete(t.m, key) // 窗口过期，清零
	}
	return true, 0
}

// fail 记一次失败；达阈值后设置指数退避锁定。
func (t *throttle) fail(key string, now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	r := t.m[key]
	if r == nil || now.Sub(r.first) > loginFailWindow {
		r = &failRec{first: now}
		t.m[key] = r
	}
	r.count++
	if r.count >= loginMaxFails {
		d := loginBaseLock << (r.count - loginMaxFails)
		if d <= 0 || d > loginMaxLock {
			d = loginMaxLock
		}
		r.lockUntil = now.Add(d)
	}
}

// reset 清除 key 的失败记录（登录成功时调用）。
func (t *throttle) reset(key string) {
	t.mu.Lock()
	delete(t.m, key)
	t.mu.Unlock()
}

// failCount 返回窗口内的连续失败次数（用于决定是否升级要求验证码）。
func (t *throttle) failCount(key string, now time.Time) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	r := t.m[key]
	if r == nil || now.Sub(r.first) > loginFailWindow {
		return 0
	}
	return r.count
}

// clientIP 取请求来源 IP（信任 X-Forwarded-For 首段，用于 nginx/Tongsuo 反代场景）。
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := strings.IndexByte(xff, ','); i >= 0 {
			return strings.TrimSpace(xff[:i])
		}
		return strings.TrimSpace(xff)
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

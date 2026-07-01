package api

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// 服务端图形验证码：颁发(GET /api/auth/captcha)→ 登录时一次性校验。
// 默认登录正常无需验证码；连续失败达到阈值后强制要求（与 throttle 配合）。
// 前端始终展示并提交服务端验证码，故人工登录每次都做真实校验。
const (
	captchaTTL        = 3 * time.Minute
	captchaLen        = 4
	captchaAfterFails = 2 // 连续失败达到此数后强制验证码
)

// 去掉易混字符（0/O/1/I/L）
var captchaAlphabet = []byte("ABCDEFGHJKMNPQRSTUVWXYZ23456789")

type captchaEntry struct {
	code string
	exp  time.Time
}

type captchaStore struct {
	mu sync.Mutex
	m  map[string]captchaEntry
}

var captchas = &captchaStore{m: map[string]captchaEntry{}}

func randBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}

func (c *captchaStore) issue() (id, code string) {
	id = hex.EncodeToString(randBytes(8))
	cb := randBytes(captchaLen)
	for i := range cb {
		cb[i] = captchaAlphabet[int(cb[i])%len(captchaAlphabet)]
	}
	code = string(cb)
	now := time.Now()
	c.mu.Lock()
	for k, v := range c.m { // 顺手清理过期
		if now.After(v.exp) {
			delete(c.m, k)
		}
	}
	c.m[id] = captchaEntry{code: code, exp: now.Add(captchaTTL)}
	c.mu.Unlock()
	return
}

// verify 一次性校验（无论成败都消费该 id，防重放）。
func (c *captchaStore) verify(id, answer string) bool {
	if id == "" || answer == "" {
		return false
	}
	c.mu.Lock()
	e, ok := c.m[id]
	delete(c.m, id)
	c.mu.Unlock()
	if !ok || time.Now().After(e.exp) {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(answer), e.code)
}

// captcha 颁发验证码（公开端点）。
func (s *Server) captcha(w http.ResponseWriter, _ *http.Request) {
	id, code := captchas.issue()
	ok(w, map[string]any{"id": id, "svg": captchaSVG(code)})
}

func captchaSVG(code string) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="104" height="38" viewBox="0 0 104 38">`)
	b.WriteString(`<rect width="104" height="38" rx="6" fill="#f7f0ea"/>`)
	colors := []string{"#b4552d", "#a34824", "#8a6d3b", "#6f4a2d"}
	for i, ch := range code {
		x := 16 + i*22
		rot := int(ch)%14 - 7
		fmt.Fprintf(&b, `<text x="%d" y="27" font-family="JetBrains Mono,monospace" font-size="23" font-weight="700" fill="%s" transform="rotate(%d %d 22)">%c</text>`,
			x, colors[i%len(colors)], rot, x, ch)
	}
	b.WriteString(`<line x1="6" y1="11" x2="98" y2="29" stroke="#d8b9a6" stroke-width="1"/>`)
	b.WriteString(`<line x1="8" y1="31" x2="96" y2="9" stroke="#e3c7b6" stroke-width="1"/>`)
	b.WriteString(`</svg>`)
	return b.String()
}

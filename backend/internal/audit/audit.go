// Package audit records every write operation to the operation log
// (= 前端「操作日志」页). In production the chain should be HMAC-SM3 protected
// to make the audit trail tamper-evident.
package audit

import (
	"net/http"
	"strings"
	"time"

	"github.com/zhulong/ipsec-gateway-backend/internal/auth"
	"github.com/zhulong/ipsec-gateway-backend/internal/store"
)

type Logger struct{ st *store.Store }

func New(st *store.Store) *Logger { return &Logger{st: st} }

func (l *Logger) Log(r *http.Request, content, level string) {
	user := "anonymous"
	if c := auth.FromContext(r.Context()); c != nil {
		user = c.Acc
	}
	_ = l.st.AddOpLog(time.Now().Format("2006/01/02 15:04:05"), user, content, clientIP(r), level)
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host := r.RemoteAddr
	if i := strings.LastIndex(host, ":"); i >= 0 {
		host = host[:i]
	}
	return host
}

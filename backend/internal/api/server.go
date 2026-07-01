package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhulong/ipsec-gateway-backend/internal/audit"
	"github.com/zhulong/ipsec-gateway-backend/internal/auth"
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/system"
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/vici"
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/vpp"
	"github.com/zhulong/ipsec-gateway-backend/internal/store"
)

// Server bundles all dependencies for the HTTP handlers.
type Server struct {
	St     *store.Store
	Auth   *auth.Manager
	Audit  *audit.Logger
	Vici   vici.Driver
	Vpp    vpp.Driver
	Sys    system.Driver
	WebDir string // if set, serve the built frontend (SPA) for non-/api paths
}

// Handler builds the full http.Handler: public routes (login) + authed routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// ---- public ----
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("GET /api/auth/captcha", s.captcha)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) { ok(w, map[string]string{"status": "ok"}) })

	// ---- authed ----
	authed := http.NewServeMux()
	s.routes(authed)

	mux.Handle("/api/", s.Auth.Middleware(authed))

	// Static SPA: serve the built frontend for all non-/api paths, with
	// history-fallback to index.html so deep links (/ipsec/policy …) work.
	if s.WebDir != "" {
		mux.HandleFunc("/", s.spa)
	}

	return cors(logRequests(mux))
}

func (s *Server) spa(w http.ResponseWriter, r *http.Request) {
	clean := filepath.Clean(r.URL.Path)
	p := filepath.Join(s.WebDir, clean)
	// only serve files inside WebDir; fall back to index.html otherwise
	if !strings.HasPrefix(p, filepath.Clean(s.WebDir)) {
		http.NotFound(w, r)
		return
	}
	if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
		http.ServeFile(w, r, p)
		return
	}
	http.ServeFile(w, r, filepath.Join(s.WebDir, "index.html"))
}

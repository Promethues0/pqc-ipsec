// Package auth provides token auth, password hashing and 三员 RBAC.
//
// NOTE: for the skeleton, passwords use a salted SHA-256 (stdlib only) and the
// token is a compact HMAC-signed payload. In production replace with bcrypt/
// scrypt and, per 商密 requirements, terminate TLS with Tongsuo (国密 TLCP).
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

// ---------- password hashing (argon2id, 内存硬，抗 GPU/ASIC 爆破) ----------
//
// 存储格式（自描述）：argon2id$<memKiB>$<time>$<par>$<saltB64>$<hashB64>
// 旧库为 salted-SHA256（<saltHex>$<hash>）；VerifyPassword 兼容旧格式，
// 登录成功后由上层依 NeedsRehash 平滑升级，无需停机迁移。
const (
	a2Mem     = 64 * 1024 // 64 MiB
	a2Time    = 2
	a2Par     = 1
	a2KeyLen  = 32
	a2SaltLen = 16
)

func HashPassword(pw string) string {
	salt := make([]byte, a2SaltLen)
	_, _ = rand.Read(salt)
	key := argon2.IDKey([]byte(pw), salt, a2Time, a2Mem, a2Par, a2KeyLen)
	return fmt.Sprintf("argon2id$%d$%d$%d$%s$%s", a2Mem, a2Time, a2Par,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key))
}

func VerifyPassword(pw, stored string) bool {
	if strings.HasPrefix(stored, "argon2id$") {
		return verifyArgon2(pw, stored)
	}
	return verifyLegacySHA(pw, stored)
}

// NeedsRehash 报告 stored 是否为旧格式、登录成功后应升级为 argon2id。
func NeedsRehash(stored string) bool { return !strings.HasPrefix(stored, "argon2id$") }

func verifyArgon2(pw, stored string) bool {
	p := strings.Split(stored, "$") // [argon2id mem time par salt hash]
	if len(p) != 6 {
		return false
	}
	mem, e1 := strconv.Atoi(p[1])
	tm, e2 := strconv.Atoi(p[2])
	par, e3 := strconv.Atoi(p[3])
	salt, e4 := base64.RawStdEncoding.DecodeString(p[4])
	want, e5 := base64.RawStdEncoding.DecodeString(p[5])
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil || len(want) == 0 {
		return false
	}
	got := argon2.IDKey([]byte(pw), salt, uint32(tm), uint32(mem), uint8(par), uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

func verifyLegacySHA(pw, stored string) bool {
	parts := strings.SplitN(stored, "$", 2)
	if len(parts) != 2 {
		return false
	}
	salt, err := hex.DecodeString(parts[0])
	if err != nil {
		return false
	}
	return hmac.Equal([]byte(legacySHAHash(pw, salt)), []byte(parts[1]))
}

func legacySHAHash(pw string, salt []byte) string {
	h := append([]byte{}, salt...)
	h = append(h, []byte(pw)...)
	sum := sha256.Sum256(h)
	for i := 0; i < 50000; i++ { // stretch
		sum = sha256.Sum256(sum[:])
	}
	return hex.EncodeToString(sum[:])
}

// ---------- token ----------

type Claims struct {
	UID   int64      `json:"uid"`
	Acc   string     `json:"acc"`
	Role  model.Role `json:"role"`
	Exp   int64      `json:"exp"`
	Epoch int        `json:"ep"` // 会话纪元：< 当前纪元的 token 视为已吊销
}

// Manager 签发/校验 token，并维护按 uid 的会话纪元用于吊销。
// 纪元为进程内内存态（重启清零）；配合 8h TTL，足够覆盖登出/改密/禁用即时失效。
type Manager struct {
	secret []byte
	mu     sync.Mutex
	epochs map[int64]int
}

func New(secret string) *Manager { return &Manager{secret: []byte(secret), epochs: map[int64]int{}} }

func (m *Manager) currentEpoch(uid int64) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.epochs[uid]
}

// Revoke 使该 uid 此刻之前签发的所有 token 立即失效（登出 / 改密 / 禁用 / 删除调用）。
func (m *Manager) Revoke(uid int64) {
	m.mu.Lock()
	m.epochs[uid]++
	m.mu.Unlock()
}

func (m *Manager) Issue(a *model.Admin, ttl time.Duration) string {
	c := Claims{UID: a.ID, Acc: a.Account, Role: a.Role, Exp: time.Now().Add(ttl).Unix(), Epoch: m.currentEpoch(a.ID)}
	body, _ := json.Marshal(c)
	payload := base64.RawURLEncoding.EncodeToString(body)
	return payload + "." + m.sign(payload)
}

func (m *Manager) Parse(token string) (*Claims, error) {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 || !hmac.Equal([]byte(parts[1]), []byte(m.sign(parts[0]))) {
		return nil, errors.New("invalid token")
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}
	var c Claims
	if err := json.Unmarshal(body, &c); err != nil {
		return nil, err
	}
	if time.Now().Unix() > c.Exp {
		return nil, errors.New("token expired")
	}
	return &c, nil
}

func (m *Manager) sign(payload string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// ---------- middleware / RBAC ----------

type ctxKey struct{}

func WithClaims(ctx context.Context, c *Claims) context.Context {
	return context.WithValue(ctx, ctxKey{}, c)
}
func FromContext(ctx context.Context) *Claims {
	c, _ := ctx.Value(ctxKey{}).(*Claims)
	return c
}

// Middleware authenticates every request (login is mounted outside it).
func (m *Manager) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		c, err := m.Parse(tok)
		if err != nil {
			http.Error(w, `{"code":401,"msg":"未登录或登录已过期"}`, http.StatusUnauthorized)
			return
		}
		if c.Epoch < m.currentEpoch(c.UID) { // 已被吊销（登出/改密/禁用）
			http.Error(w, `{"code":401,"msg":"会话已失效，请重新登录"}`, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithClaims(r.Context(), c)))
	})
}

// RequireRole wraps a handler so only the given roles may call it.
func RequireRole(roles ...model.Role) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			c := FromContext(r.Context())
			if c == nil || !contains(roles, c.Role) {
				http.Error(w, fmt.Sprintf(`{"code":403,"msg":"无权限，需要角色: %v"}`, roles), http.StatusForbidden)
				return
			}
			next(w, r)
		}
	}
}

func contains(roles []model.Role, r model.Role) bool {
	for _, x := range roles {
		if x == r {
			return true
		}
	}
	return false
}

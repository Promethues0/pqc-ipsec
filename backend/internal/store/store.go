// Package store is the persistence layer (SQLite, pure-Go driver).
// It holds the "user intent" (policies, admins, certs, settings, audit log).
// Live runtime state (SAs, traffic, NICs) is NOT stored here — it is queried
// from the drivers (VICI/VPP) on demand to avoid drift.
package store

import (
	"crypto/hmac"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/emmansun/gmsm/sm3"
	"github.com/zhulong/ipsec-gateway-backend/internal/model"
	_ "modernc.org/sqlite"
)

type Store struct {
	db       *sql.DB
	auditKey []byte
	auditMu  sync.Mutex // serialize chain append (read-last-hmac → insert)
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // sqlite: serialize writes
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS admins   (id INTEGER PRIMARY KEY AUTOINCREMENT, account TEXT UNIQUE, data TEXT, pass TEXT);
CREATE TABLE IF NOT EXISTS policies (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, data TEXT);
CREATE TABLE IF NOT EXISTS certs    (id INTEGER PRIMARY KEY AUTOINCREMENT, data TEXT);
CREATE TABLE IF NOT EXISTS cas      (id INTEGER PRIMARY KEY AUTOINCREMENT, data TEXT);
CREATE TABLE IF NOT EXISTS op_logs  (id INTEGER PRIMARY KEY AUTOINCREMENT, ts TEXT, usr TEXT, content TEXT, ip TEXT, lvl TEXT, hmac TEXT);
CREATE TABLE IF NOT EXISTS settings (k TEXT PRIMARY KEY, v TEXT);
`)
	if err != nil {
		return err
	}
	// for DBs created before the audit chain: add the column (ignore if exists)
	_, _ = s.db.Exec("ALTER TABLE op_logs ADD COLUMN hmac TEXT")
	return nil
}

// SetAuditKey enables the HMAC-SM3 tamper-evident audit chain.
func (s *Store) SetAuditKey(k []byte) { s.auditKey = k }

// auditMAC = HMAC-SM3(key, prevHmac ⨁ ts ⨁ user ⨁ content ⨁ ip ⨁ level).
// Linking each row to the previous MAC makes any edit/delete/reorder detectable.
func (s *Store) auditMAC(prev, ts, user, content, ip, level string) string {
	mac := hmac.New(sm3.New, s.auditKey)
	const sep = "\x1f"
	mac.Write([]byte(prev + sep + ts + sep + user + sep + content + sep + ip + sep + level))
	return hex.EncodeToString(mac.Sum(nil))
}

// ---------- generic json-blob helpers ----------

func insertJSON(db *sql.DB, table string, v any) (int64, error) {
	b, _ := json.Marshal(v)
	res, err := db.Exec("INSERT INTO "+table+"(data) VALUES(?)", string(b))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func scanJSON[T any](rows *sql.Rows) ([]T, error) {
	defer rows.Close()
	var out []T
	for rows.Next() {
		var id int64
		var data string
		if err := rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		var v T
		if err := json.Unmarshal([]byte(data), &v); err != nil {
			return nil, err
		}
		setID(&v, id)
		out = append(out, v)
	}
	return out, rows.Err()
}

// setID writes the row id into the struct's ID field (best-effort via JSON round-trip map).
func setID[T any](v *T, id int64) {
	switch p := any(v).(type) {
	case *model.Admin:
		p.ID = id
	case *model.Policy:
		p.ID = id
	case *model.Cert:
		p.ID = id
	case *model.CACert:
		p.ID = id
	}
}

// ---------- Admins ----------

func (s *Store) CountAdmins() (int, error) {
	var n int
	return n, s.db.QueryRow("SELECT COUNT(*) FROM admins").Scan(&n)
}

func (s *Store) CreateAdmin(a *model.Admin) error {
	b, _ := json.Marshal(a)
	res, err := s.db.Exec("INSERT INTO admins(account,data,pass) VALUES(?,?,?)", a.Account, string(b), a.PassHash)
	if err != nil {
		return err
	}
	a.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) ListAdmins() ([]model.Admin, error) {
	rows, err := s.db.Query("SELECT id,data,pass FROM admins ORDER BY id")
	if err != nil {
		return nil, err
	}
	return scanAdmins(rows)
}

func (s *Store) GetAdminByAccount(account string) (*model.Admin, error) {
	return s.oneAdmin("SELECT id,data,pass FROM admins WHERE account=?", account)
}

func (s *Store) GetAdmin(id int64) (*model.Admin, error) {
	return s.oneAdmin("SELECT id,data,pass FROM admins WHERE id=?", id)
}

func (s *Store) oneAdmin(q string, arg any) (*model.Admin, error) {
	rows, err := s.db.Query(q, arg)
	if err != nil {
		return nil, err
	}
	as, err := scanAdmins(rows)
	if err != nil || len(as) == 0 {
		return nil, err
	}
	return &as[0], nil
}

func scanAdmins(rows *sql.Rows) ([]model.Admin, error) {
	defer rows.Close()
	var out []model.Admin
	for rows.Next() {
		var id int64
		var data, pass string
		if err := rows.Scan(&id, &data, &pass); err != nil {
			return nil, err
		}
		var a model.Admin
		if err := json.Unmarshal([]byte(data), &a); err != nil {
			return nil, err
		}
		a.ID, a.PassHash = id, pass
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) UpdateAdmin(a *model.Admin) error {
	b, _ := json.Marshal(a)
	_, err := s.db.Exec("UPDATE admins SET account=?, data=?, pass=? WHERE id=?", a.Account, string(b), a.PassHash, a.ID)
	return err
}

func (s *Store) DeleteAdmins(ids []int64) error {
	for _, id := range ids {
		if _, err := s.db.Exec("DELETE FROM admins WHERE id=?", id); err != nil {
			return err
		}
	}
	return nil
}

// ---------- Policies ----------

func (s *Store) ListPolicies() ([]model.Policy, error) {
	rows, err := s.db.Query("SELECT id,data FROM policies ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	return scanJSON[model.Policy](rows)
}

func (s *Store) GetPolicy(id int64) (*model.Policy, error) {
	rows, err := s.db.Query("SELECT id,data FROM policies WHERE id=?", id)
	if err != nil {
		return nil, err
	}
	ps, err := scanJSON[model.Policy](rows)
	if err != nil || len(ps) == 0 {
		return nil, err
	}
	return &ps[0], nil
}

func (s *Store) CreatePolicy(p *model.Policy) error {
	b, _ := json.Marshal(p)
	res, err := s.db.Exec("INSERT INTO policies(name,data) VALUES(?,?)", p.Name, string(b))
	if err != nil {
		return err
	}
	p.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) UpdatePolicy(p *model.Policy) error {
	b, _ := json.Marshal(p)
	_, err := s.db.Exec("UPDATE policies SET name=?, data=? WHERE id=?", p.Name, string(b), p.ID)
	return err
}

func (s *Store) DeletePolicy(id int64) error {
	_, err := s.db.Exec("DELETE FROM policies WHERE id=?", id)
	return err
}

// ---------- Certs / CAs ----------

func (s *Store) ListCerts() ([]model.Cert, error) {
	rows, err := s.db.Query("SELECT id,data FROM certs ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	return scanJSON[model.Cert](rows)
}
func (s *Store) CreateCert(c *model.Cert) error {
	id, err := insertJSON(s.db, "certs", c)
	c.ID = id
	return err
}
func (s *Store) DeleteCert(id int64) error {
	_, err := s.db.Exec("DELETE FROM certs WHERE id=?", id)
	return err
}

func (s *Store) ListCAs() ([]model.CACert, error) {
	rows, err := s.db.Query("SELECT id,data FROM cas ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	return scanJSON[model.CACert](rows)
}
func (s *Store) CreateCA(c *model.CACert) error {
	id, err := insertJSON(s.db, "cas", c)
	c.ID = id
	return err
}
func (s *Store) UpdateCA(c *model.CACert) error {
	b, _ := json.Marshal(c)
	_, err := s.db.Exec("UPDATE cas SET data=? WHERE id=?", string(b), c.ID)
	return err
}
func (s *Store) DeleteCA(id int64) error {
	_, err := s.db.Exec("DELETE FROM cas WHERE id=?", id)
	return err
}

// ---------- Operation log (audit) ----------

func (s *Store) AddOpLog(ts, user, content, ip, level string) error {
	s.auditMu.Lock()
	defer s.auditMu.Unlock()
	var prev string
	_ = s.db.QueryRow("SELECT hmac FROM op_logs ORDER BY id DESC LIMIT 1").Scan(&prev) // "" if first
	h := s.auditMAC(prev, ts, user, content, ip, level)
	_, err := s.db.Exec("INSERT INTO op_logs(ts,usr,content,ip,lvl,hmac) VALUES(?,?,?,?,?,?)", ts, user, content, ip, level, h)
	return err
}

// ChainResult reports audit-chain integrity.
type ChainResult struct {
	OK       bool   `json:"ok"`
	Total    int    `json:"total"`
	BrokenID int64  `json:"brokenId"` // first tampered row id (0 if OK)
	Detail   string `json:"detail"`
}

// VerifyChain recomputes the HMAC-SM3 chain over all op_logs (oldest→newest)
// and reports the first row whose stored MAC doesn't match — i.e. tampering,
// deletion (breaks the next row) or reordering.
func (s *Store) VerifyChain() (ChainResult, error) {
	rows, err := s.db.Query("SELECT id,ts,usr,content,ip,lvl,hmac FROM op_logs ORDER BY id ASC")
	if err != nil {
		return ChainResult{}, err
	}
	defer rows.Close()
	prev := ""
	total := 0
	for rows.Next() {
		var id int64
		var ts, usr, content, ip, lvl, stored string
		if err := rows.Scan(&id, &ts, &usr, &content, &ip, &lvl, &stored); err != nil {
			return ChainResult{}, err
		}
		total++
		want := s.auditMAC(prev, ts, usr, content, ip, lvl)
		if !hmac.Equal([]byte(want), []byte(stored)) {
			return ChainResult{OK: false, Total: total, BrokenID: id, Detail: fmt.Sprintf("第 %d 条审计记录校验失败（疑似被篡改/删除/重排）", id)}, nil
		}
		prev = stored
	}
	return ChainResult{OK: true, Total: total, Detail: fmt.Sprintf("审计链完整，共 %d 条记录", total)}, rows.Err()
}

func (s *Store) ListOpLogs() ([]model.LogEntry, error) {
	rows, err := s.db.Query("SELECT id,ts,usr,content,ip,lvl,hmac FROM op_logs ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.LogEntry
	for rows.Next() {
		var e model.LogEntry
		var mac string
		if err := rows.Scan(&e.ID, &e.Time, &e.User, &e.Content, &e.IP, &e.Level, &mac); err != nil {
			return nil, err
		}
		e.Kind = "operation"
		if len(mac) >= 12 {
			e.HMAC = mac[:12] // short fingerprint for display
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ---------- Settings (kv json) ----------

func (s *Store) SetSetting(k string, v any) error {
	b, _ := json.Marshal(v)
	_, err := s.db.Exec("INSERT INTO settings(k,v) VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v", k, string(b))
	return err
}

func (s *Store) GetSetting(k string, dst any) (bool, error) {
	var v string
	err := s.db.QueryRow("SELECT v FROM settings WHERE k=?", k).Scan(&v)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal([]byte(v), dst)
}

func (s *Store) String() string { return fmt.Sprintf("store(%p)", s.db) }

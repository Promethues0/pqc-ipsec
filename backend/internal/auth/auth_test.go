package auth

import (
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

func TestTokenRevocation(t *testing.T) {
	m := New("test-secret")
	a := &model.Admin{ID: 7, Account: "u", Role: model.RoleSystem}
	tok := m.Issue(a, time.Hour)
	c, err := m.Parse(tok)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if c.Epoch < m.currentEpoch(a.ID) {
		t.Fatal("fresh token must not be considered revoked")
	}
	m.Revoke(a.ID) // 登出/改密/删除
	if !(c.Epoch < m.currentEpoch(a.ID)) {
		t.Fatal("after Revoke, the old token's epoch must be below current → rejected")
	}
	// 吊销后重新签发的 token 又有效
	c2, _ := m.Parse(m.Issue(a, time.Hour))
	if c2.Epoch < m.currentEpoch(a.ID) {
		t.Fatal("re-issued token after Revoke should be valid")
	}
}

func TestPassword_Argon2RoundTrip(t *testing.T) {
	h := HashPassword("s3cret!")
	if !strings.HasPrefix(h, "argon2id$") {
		t.Fatalf("expected argon2id format, got %q", h)
	}
	if !VerifyPassword("s3cret!", h) {
		t.Fatal("correct password should verify")
	}
	if VerifyPassword("wrong", h) {
		t.Fatal("wrong password must not verify")
	}
	if NeedsRehash(h) {
		t.Fatal("argon2id hash should not need rehash")
	}
}

func TestPassword_LegacySHACompat(t *testing.T) {
	salt := []byte("0123456789ab")
	legacy := hex.EncodeToString(salt) + "$" + legacySHAHash("oldpw", salt)
	if !VerifyPassword("oldpw", legacy) {
		t.Fatal("legacy SHA password should still verify")
	}
	if VerifyPassword("nope", legacy) {
		t.Fatal("legacy wrong password must not verify")
	}
	if !NeedsRehash(legacy) {
		t.Fatal("legacy hash should be flagged for rehash")
	}
}

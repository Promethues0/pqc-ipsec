package store

import (
	"path/filepath"
	"strconv"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	st.SetAuditKey([]byte("test-audit-key"))
	return st
}

func TestAuditChain_Intact(t *testing.T) {
	st := newTestStore(t)
	for i := 0; i < 6; i++ {
		if err := st.AddOpLog("2024/12/23 00:0"+strconv.Itoa(i), "admin", "op"+strconv.Itoa(i), "127.0.0.1", "信息"); err != nil {
			t.Fatal(err)
		}
	}
	res, err := st.VerifyChain()
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || res.Total != 6 {
		t.Fatalf("expected intact chain of 6, got %+v", res)
	}
}

func TestAuditChain_DetectsTamper(t *testing.T) {
	st := newTestStore(t)
	for i := 0; i < 6; i++ {
		_ = st.AddOpLog("t", "admin", "op"+strconv.Itoa(i), "127.0.0.1", "信息")
	}
	// 直接篡改第 3 条内容（绕过 AddOpLog，不更新 hmac）
	if _, err := st.db.Exec("UPDATE op_logs SET content=? WHERE id=?", "DELETED-EVIDENCE", 3); err != nil {
		t.Fatal(err)
	}
	res, _ := st.VerifyChain()
	if res.OK || res.BrokenID != 3 {
		t.Fatalf("expected tamper at id=3, got %+v", res)
	}
}

func TestAuditChain_DetectsDeletion(t *testing.T) {
	st := newTestStore(t)
	for i := 0; i < 6; i++ {
		_ = st.AddOpLog("t", "admin", "op"+strconv.Itoa(i), "127.0.0.1", "信息")
	}
	// 删除中间一条 → 其后一条的 prev 链断裂
	if _, err := st.db.Exec("DELETE FROM op_logs WHERE id=?", 3); err != nil {
		t.Fatal(err)
	}
	res, _ := st.VerifyChain()
	if res.OK {
		t.Fatalf("expected broken chain after deletion, got OK: %+v", res)
	}
	if res.BrokenID != 4 { // 第4条原以第3条MAC为prev，删除后断在第4条
		t.Fatalf("expected break at id=4 after deleting id=3, got %+v", res)
	}
}

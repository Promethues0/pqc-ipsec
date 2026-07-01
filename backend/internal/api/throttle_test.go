package api

import (
	"testing"
	"time"
)

func TestThrottle_LocksAfterMaxFails(t *testing.T) {
	tr := newThrottle()
	now := time.Unix(1_700_000_000, 0)
	key := "admin|1.2.3.4"

	// 前 maxFails-1 次失败仍可继续尝试
	for i := 0; i < loginMaxFails-1; i++ {
		tr.fail(key, now)
		if ok, _ := tr.allowed(key, now); !ok {
			t.Fatalf("应在第 %d 次失败后仍可尝试", i+1)
		}
	}
	// 第 maxFails 次失败后应锁定
	tr.fail(key, now)
	ok, wait := tr.allowed(key, now)
	if ok {
		t.Fatal("达到阈值后应被锁定")
	}
	if wait <= 0 || wait > loginMaxLock {
		t.Fatalf("锁定剩余时长异常: %v", wait)
	}
	// 锁定到期后放行
	if ok, _ := tr.allowed(key, now.Add(loginBaseLock+time.Second)); !ok {
		t.Fatal("锁定到期后应放行")
	}
}

func TestThrottle_ResetOnSuccess(t *testing.T) {
	tr := newThrottle()
	now := time.Unix(1_700_000_000, 0)
	key := "admin|1.2.3.4"
	for i := 0; i < loginMaxFails; i++ {
		tr.fail(key, now)
	}
	if ok, _ := tr.allowed(key, now); ok {
		t.Fatal("应被锁定")
	}
	tr.reset(key) // 成功登录清零
	if ok, _ := tr.allowed(key, now); !ok {
		t.Fatal("reset 后应放行")
	}
}

func TestThrottle_WindowExpiryClears(t *testing.T) {
	tr := newThrottle()
	now := time.Unix(1_700_000_000, 0)
	key := "admin|1.2.3.4"
	for i := 0; i < loginMaxFails-1; i++ {
		tr.fail(key, now)
	}
	// 窗口过期后再失败应从头计数，不应立即锁定
	later := now.Add(loginFailWindow + time.Minute)
	tr.fail(key, later)
	if ok, _ := tr.allowed(key, later); !ok {
		t.Fatal("窗口过期后计数应重置，不应锁定")
	}
}

func TestThrottle_KeysIndependent(t *testing.T) {
	tr := newThrottle()
	now := time.Unix(1_700_000_000, 0)
	for i := 0; i < loginMaxFails; i++ {
		tr.fail("admin|1.1.1.1", now)
	}
	if ok, _ := tr.allowed("admin|2.2.2.2", now); !ok {
		t.Fatal("不同来源IP 应互不影响")
	}
}

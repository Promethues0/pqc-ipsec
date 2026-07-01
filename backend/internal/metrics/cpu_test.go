package metrics

import "testing"

func TestParseCPULine(t *testing.T) {
	// user nice system idle iowait irq softirq steal guest guest_nice
	idle, total, ok := parseCPULine("cpu  100 0 50 800 40 5 5 0 0 0")
	if !ok {
		t.Fatal("should parse")
	}
	if idle != 840 { // idle(800) + iowait(40)
		t.Fatalf("idle = %d, want 840", idle)
	}
	if total != 1000 { // 100+0+50+800+40+5+5+0 (guest/guest_nice excluded)
		t.Fatalf("total = %d, want 1000", total)
	}
}

func TestParseCPULine_Reject(t *testing.T) {
	if _, _, ok := parseCPULine("cpu0 1 2 3 4 5"); ok {
		t.Fatal("per-core line (cpu0) must not match aggregate")
	}
	if _, _, ok := parseCPULine("intr 1 2 3"); ok {
		t.Fatal("non-cpu line must be rejected")
	}
}

func TestCPUBusyPercent(t *testing.T) {
	// 两次快照之间 total 增加 1000，idle 增加 250 → busy = 75%
	if got := cpuBusyPercent(1000, 5000, 1250, 6000); got != 75 {
		t.Fatalf("busy = %v, want 75", got)
	}
	// 全空闲：idle 增量 == total 增量 → 0%
	if got := cpuBusyPercent(1000, 5000, 2000, 6000); got != 0 {
		t.Fatalf("idle busy = %v, want 0", got)
	}
	// 满载：idle 不变 → 100%
	if got := cpuBusyPercent(1000, 5000, 1000, 6000); got != 100 {
		t.Fatalf("full busy = %v, want 100", got)
	}
	// 无推进 / 回绕 → 0（保守）
	if got := cpuBusyPercent(1000, 6000, 1000, 6000); got != 0 {
		t.Fatalf("no-progress = %v, want 0", got)
	}
	if got := cpuBusyPercent(2000, 6000, 1000, 5000); got != 0 {
		t.Fatalf("wrap = %v, want 0", got)
	}
}

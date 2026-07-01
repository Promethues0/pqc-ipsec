package metrics

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// CPUPercent 返回整机 CPU 利用率百分比（0-100，保留两位），基于 /proc/stat 两次采样差值。
// 自包含：自取两次快照（间隔 ~80ms）算 dBusy/dTotal，无共享状态，可同时供
// 后台采样协程（3s 一次）与一次性 HTTP 调用使用，互不干扰。
// 非 Linux（如 macOS 开发机，无 /proc/stat）返回 0；仅在 -tags real(Linux) 驱动中调用。
//
// 取代旧的 loadavg×10 估算：loadavg 不是 CPU%，空闲机会显示 0、满载也不封顶。
func CPUPercent() float64 {
	i1, t1, ok1 := readProcStatCPU()
	if !ok1 {
		return 0
	}
	time.Sleep(80 * time.Millisecond)
	i2, t2, ok2 := readProcStatCPU()
	if !ok2 {
		return 0
	}
	return cpuBusyPercent(i1, t1, i2, t2)
}

// cpuBusyPercent 由两次 (idle,total) 快照算 %busy；回绕/无推进时保守返回 0。
func cpuBusyPercent(i1, t1, i2, t2 uint64) float64 {
	if t2 <= t1 || i2 < i1 {
		return 0
	}
	dTotal := t2 - t1
	dIdle := i2 - i1
	busy := float64(dTotal-dIdle) / float64(dTotal) * 100
	if busy < 0 {
		busy = 0
	}
	if busy > 100 {
		busy = 100
	}
	return float64(int(busy*100)) / 100
}

func readProcStatCPU() (idle, total uint64, ok bool) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, 0, false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "cpu ") {
			return parseCPULine(line)
		}
	}
	return 0, 0, false
}

// parseCPULine 解析 /proc/stat 的 "cpu " 聚合行。
// 字段：user nice system idle iowait irq softirq steal guest guest_nice
// idle = idle + iowait；total = user..steal 之和（不含 guest/guest_nice，二者已并入 user/nice，避免重复计数）。
func parseCPULine(line string) (idle, total uint64, ok bool) {
	fields := strings.Fields(line)
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0, 0, false
	}
	for i, s := range fields[1:] {
		if i >= 8 { // 忽略 guest / guest_nice
			break
		}
		v, e := strconv.ParseUint(s, 10, 64)
		if e != nil {
			return 0, 0, false
		}
		total += v
		if i == 3 || i == 4 { // idle, iowait
			idle += v
		}
	}
	return idle, total, true
}

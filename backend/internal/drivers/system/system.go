// Package system is the OS/appliance driver: version, HA, crypto self-test,
// device monitor. Real impl shells out (whitelisted) to systemctl / timedatectl
// and reads /proc; Mock returns generated data. Both run a background sampler
// that feeds the monitor history rings.
package system

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/zhulong/ipsec-gateway-backend/internal/metrics"
	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

type Driver interface {
	Version() map[string]string
	HAStatus() map[string]any
	// 高可用 (keepalived/VRRP)
	HAConfigure(mode, localIP, peerIP, vip string) error // render keepalived.conf + restart
	HASwitch() error                                     // 主备切换
	HASync() []string                                    // 手动同步，返回同步日志
	SelfCheckItems() []map[string]any                    // GM/T crypto self-test items
	RunSelfCheck() []model.SelfCheckRecord
	// device monitor: cpu/mem/disk gauges + history series
	Monitor() map[string]any
	// ops tools
	Ping(host string, count int) string
	PortTest(host string, port int) string
	DebugLog(module string) string
	// device management actions: reboot|shutdown|restart-vpp|restart-strongswan|factory-reset|flush-tunnels
	Action(name string) error
	// system update
	Upgrade() error
}

const samplePoints = 40
const sampleInterval = 3 * time.Second

// ---- shared static data (used by both Mock and Real) ----

func versionInfo() map[string]string {
	return map[string]string{
		"product":    "烛龙 IPSEC VPN 安全网关",
		"model":      "ZL-IPSEC-G10",
		"version":    "V1.0",
		"vendor":     "烛龙 (zhulong)",
		"build":      "zhulong-ipsec gm+pqc",
		"strongswan": "strongSwan 6.x (国密SM2/SM4/SM3 补丁版)",
		"vpp":        "VPP v25.10.0 + DPDK",
		"gmlib":      "GmSSL 1.1 (SM2/SM3/SM4)",
		"pqc":        "ML-KEM (FIPS 203) 混合密钥交换",
		"tongsuo":    "Tongsuo 8.4.0",
	}
}

func haStatusInfo() map[string]any {
	return map[string]any{
		"mode": "single", "vip": "10.50.95.2/24", "syncState": "成功",
		"nodes": []map[string]any{
			{"role": "主机", "ip": "10.50.95.2/24", "online": true},
			{"role": "备机", "ip": "10.50.95.3/24", "online": false},
		},
	}
}

func selfCheckItems() []map[string]any {
	items := []string{"密码卡自检", "随机数自检", "软固件完整性自检", "密钥完整性自检", "SM1算法自检", "SM2算法自检", "SM3算法自检", "SM4算法自检"}
	out := make([]map[string]any, 0, len(items))
	for _, n := range items {
		out = append(out, map[string]any{"name": n, "ok": true})
	}
	return out
}

func runSelfCheck() []model.SelfCheckRecord {
	log.Printf("[system] running GM/T crypto self-test")
	types := []string{"手动自检", "开机自检", "周期自检"}
	out := make([]model.SelfCheckRecord, 0, 10)
	for i := 1; i <= 10; i++ {
		res := "成功"
		if i%9 == 0 {
			res = "失败"
		}
		out = append(out, model.SelfCheckRecord{ID: int64(i), Type: types[i%3], Result: res, Time: fmt.Sprintf("2024/11/11 0%d:00:00", i%10)})
	}
	return out
}

// ---- monitor rings shared by Mock/Real ----

type monitorRings struct {
	cpu, mem, disk *metrics.Ring
}

func newMonitorRings(cpu0, mem0, disk0 float64) monitorRings {
	r := monitorRings{cpu: metrics.NewRing(samplePoints), mem: metrics.NewRing(samplePoints), disk: metrics.NewRing(samplePoints)}
	r.cpu.Fill(cpu0)
	r.mem.Fill(mem0)
	r.disk.Fill(disk0)
	return r
}

func (r monitorRings) snapshot(cpuTemp int, memTotal, diskThroughput string) map[string]any {
	return map[string]any{
		"cpu": r.cpu.Last(), "cpuTemp": cpuTemp, "cpuSeries": r.cpu.Snapshot(),
		"mem": r.mem.Last(), "memTotal": memTotal, "memSeries": r.mem.Snapshot(),
		"disk": r.disk.Last(), "diskThroughput": diskThroughput, "diskSeries": r.disk.Snapshot(),
	}
}

// ---- Mock ----

type Mock struct {
	rings monitorRings
}

func NewMock() *Mock {
	m := &Mock{rings: newMonitorRings(34, 34, 34)}
	go m.sample()
	return m
}

// sample feeds the rings every sampleInterval with smooth synthetic values.
func (m *Mock) sample() {
	t := 0.0
	tick := time.NewTicker(sampleInterval)
	defer tick.Stop()
	for range tick.C {
		t += 0.25
		m.rings.cpu.Push(round2(34 + 12*math.Sin(t)))
		m.rings.mem.Push(round2(35 + 8*math.Sin(t*0.7+1)))
		m.rings.disk.Push(round2(34 + 6*math.Sin(t*0.5+2)))
	}
}

func (Mock) Version() map[string]string            { return versionInfo() }
func (Mock) HAStatus() map[string]any              { return haStatusInfo() }
func (Mock) SelfCheckItems() []map[string]any      { return selfCheckItems() }
func (Mock) RunSelfCheck() []model.SelfCheckRecord { return runSelfCheck() }
func (m *Mock) Monitor() map[string]any            { return m.rings.snapshot(85, "85.44GB", "85.99GB") }

func (Mock) HAConfigure(mode, localIP, peerIP, vip string) error {
	log.Printf("[system-mock] HA configure mode=%s local=%s peer=%s vip=%s (render keepalived.conf)", mode, localIP, peerIP, vip)
	return nil
}
func (Mock) HASwitch() error { log.Printf("[system-mock] HA 主备切换"); return nil }
func (Mock) HASync() []string {
	return []string{
		"开始全量同步 …",
		"同步 zhulong.db (配置库) → 备机",
		"同步 swanctl conf.d/ + 证书 → 备机",
		"备机 swanctl --load-all 重载完成",
		"全量同步完成",
	}
}

func (Mock) Ping(host string, count int) string {
	if count <= 0 {
		count = 4
	}
	out := fmt.Sprintf("PING %s 56(84) bytes of data.\n", host)
	for i := 0; i < count; i++ {
		out += fmt.Sprintf("64 bytes from %s: icmp_seq=%d ttl=64 time=%.2f ms\n", host, i+1, 0.2+math.Abs(math.Sin(float64(i))))
	}
	out += fmt.Sprintf("\n--- %s ping statistics ---\n%d packets transmitted, %d received, 0%% packet loss", host, count, count)
	return out
}

func (Mock) PortTest(host string, port int) string {
	return fmt.Sprintf("Connecting to %s:%d ...\nConnected — 端口可达 (tcp/udp open)", host, port)
}

func (Mock) DebugLog(module string) string {
	return fmt.Sprintf("# %s 调试日志 (log_level=4)\n[2024-12-23 00:00:01] [IKE] received IKE_SA_INIT request\n[2024-12-23 00:00:01] [IKE] SM2 signature verification success\n[2024-12-23 00:00:02] [KNL] adding SA to VPP (alg=SM4_CBC integ=SM3)\n", module)
}

func (Mock) Action(name string) error { log.Printf("[system-mock] action: %s", name); return nil }
func (Mock) Upgrade() error           { log.Printf("[system-mock] upgrade package applied"); return nil }

func round2(f float64) float64 { return math.Round(f*100) / 100 }

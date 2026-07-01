//go:build real

// Real VPP data-plane driver:
//   - throughput via govpp stats client (/run/vpp/stats.sock), sampled in the
//     background and rate-converted (Δbytes → Mbps) — "govpp 真连 VPP"
//   - config (interfaces/routes/bonds) via the firmware's vppctl wrapper
//
// Built with -tags real.
package vpp

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/zhulong/ipsec-gateway-backend/internal/metrics"
	"github.com/zhulong/ipsec-gateway-backend/internal/model"
	"go.fd.io/govpp/adapter/statsclient"
	govppapi "go.fd.io/govpp/api"
	"go.fd.io/govpp/core"
)

const (
	vppctlSh    = "/usr/local/vpp/scripts/vppctl.sh"
	setRouteSh  = "/usr/local/vpp/scripts/vpp_set_route.sh"
	statsSocket = "/run/vpp/stats.sock"
)

type Real struct {
	rx, tx           *metrics.Ring
	lastRxB, lastTxB uint64
	lastTime         time.Time
}

func NewReal() *Real {
	r := &Real{rx: metrics.NewRing(samplePoints), tx: metrics.NewRing(samplePoints)}
	r.rx.Fill(0)
	r.tx.Fill(0)
	r.lastTime = time.Now()
	go r.sample()
	return r
}

// sample reads cumulative interface byte counters via govpp and pushes the
// per-interval rate (Mbps) into the rings.
func (r *Real) sample() {
	tick := time.NewTicker(sampleInterval)
	defer tick.Stop()
	for now := range tick.C {
		rxB, txB, err := vppByteCounters()
		if err != nil {
			continue
		}
		dt := now.Sub(r.lastTime).Seconds()
		if dt <= 0 {
			dt = sampleInterval.Seconds()
		}
		if r.lastRxB > 0 || r.lastTxB > 0 {
			r.rx.Push(rate(rxB-r.lastRxB, dt))
			r.tx.Push(rate(txB-r.lastTxB, dt))
		}
		r.lastRxB, r.lastTxB, r.lastTime = rxB, txB, now
	}
}

func rate(deltaBytes uint64, secs float64) float64 {
	mbps := float64(deltaBytes) * 8 / 1e6 / secs
	return float64(int(mbps*10)) / 10
}

func vppctl(args ...string) (string, error) {
	out, err := exec.Command("bash", append([]string{vppctlSh}, args...)...).CombinedOutput()
	return string(out), err
}

// ListNics parses `vppctl show int addr`.
func (r *Real) ListNics() ([]model.Nic, error) {
	out, err := vppctl("show", "int", "addr")
	if err != nil {
		return kernelNics() // 无 VPP → 回退读内核网卡
	}
	var nics []model.Nic
	var cur *model.Nic
	var id int64
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, " ") { // interface header
			if cur != nil {
				nics = append(nics, *cur)
			}
			f := strings.Fields(line)
			id++
			status := "down"
			if strings.Contains(line, "up") {
				status = "up"
			}
			cur = &model.Nic{ID: id, Name: f[0], Status: status, IPv4: "—", GW4: "—", IPv6: "—", GW6: "—"}
		} else if cur != nil { // "  L3 10.50.77.200/24"
			f := strings.Fields(line)
			addr := f[len(f)-1]
			if strings.Contains(addr, ":") {
				cur.IPv6 = addr
			} else {
				cur.IPv4 = addr
			}
		}
	}
	if cur != nil {
		nics = append(nics, *cur)
	}
	return nics, nil
}

// ListRoutes best-effort parse of `vppctl show ip fib`.
func (r *Real) ListRoutes() ([]model.Route, error) {
	out, err := vppctl("show", "ip", "fib")
	if err != nil {
		return kernelRoutes() // 无 VPP → 回退读内核路由表
	}
	var routes []model.Route
	var id int64
	var dest string
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		if strings.Contains(line, "/") && !strings.HasPrefix(line, " ") {
			dest = strings.Fields(line)[0]
		}
		if strings.Contains(line, "via ") && dest != "" {
			id++
			gw, iface := parseVia(line)
			routes = append(routes, model.Route{ID: id, Dest: dest, Gateway: gw, Iface: iface, Type: "静态"})
		}
	}
	return routes, nil
}

func parseVia(line string) (gw, iface string) {
	f := strings.Fields(line)
	for i, w := range f {
		if w == "via" && i+1 < len(f) {
			gw = f[i+1]
		}
	}
	if len(f) > 0 {
		iface = f[len(f)-1]
	}
	return
}

func (r *Real) AddRoute(rt model.Route) error {
	out, err := exec.Command("bash", setRouteSh, "add", rt.Gateway, rt.Dest).CombinedOutput()
	if err != nil {
		return fmt.Errorf("vpp_set_route add: %v: %s", err, out)
	}
	return nil
}

// DelRoute uses the透传 dest/gateway to delete the FIB entry (vpp_set_route del).
func (r *Real) DelRoute(rt model.Route) error {
	if rt.Dest == "" || rt.Gateway == "" {
		return fmt.Errorf("删除路由需提供目的地址与下一跳")
	}
	out, err := exec.Command("bash", setRouteSh, "del", rt.Gateway, rt.Dest).CombinedOutput()
	if err != nil {
		return fmt.Errorf("vpp_set_route del: %v: %s", err, out)
	}
	return nil
}

func (r *Real) ListBonds() ([]map[string]any, error) {
	out, err := vppctl("show", "bond")
	if err != nil {
		return kernelBonds() // 无 VPP → 空绑定列表（不报错）
	}
	var bonds []map[string]any
	var id int64
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) > 0 && strings.HasPrefix(f[0], "BondEthernet") {
			id++
			bonds = append(bonds, map[string]any{"id": id, "name": f[0], "up": true, "mode": "active-backup", "members": "", "ipv4": "—", "gw4": "—", "ipv6": "—", "gw6": "—"})
		}
	}
	return bonds, nil
}

func (r *Real) AddBond(name, mode string, members []string) error {
	if _, err := vppctl("create", "bond", "mode", mode); err != nil {
		return err
	}
	for _, m := range members {
		_, _ = vppctl("bond", "add", name, m)
	}
	return nil
}

// DelBond deletes the bond interface by name (vppctl delete bond <if>).
func (r *Real) DelBond(name string) error {
	if name == "" {
		return fmt.Errorf("删除绑定需提供逻辑网卡名")
	}
	out, err := vppctl("delete", "bond", name)
	if err != nil {
		return fmt.Errorf("delete bond: %v: %s", err, out)
	}
	return nil
}

// Traffic: rx/tx 速率历史（来自后台 govpp 采样环）。CPU/内存/磁盘统一由系统驱动提供。
func (r *Real) Traffic() (rx, tx []float64) {
	return r.rx.Snapshot(), r.tx.Snapshot()
}

func vppByteCounters() (rx, tx uint64, err error) {
	client := statsclient.NewStatsClient(statsSocket)
	conn, err := core.ConnectStats(client)
	if err != nil {
		return 0, 0, err
	}
	defer conn.Disconnect()
	var st govppapi.InterfaceStats
	if err = conn.GetInterfaceStats(&st); err != nil {
		return 0, 0, err
	}
	for _, c := range st.Interfaces {
		rx += c.Rx.Bytes
		tx += c.Tx.Bytes
	}
	return rx, tx, nil
}


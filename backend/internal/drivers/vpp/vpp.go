// Package vpp is the data-plane driver. Real impl uses go.fd.io/govpp against
// /run/vpp/api.sock + stats.sock and/or wraps the firmware scripts. Mock returns
// realistic data (with a traffic sampler) so the API runs without VPP.
package vpp

import (
	"log"
	"math"
	"sync"
	"time"

	"github.com/zhulong/ipsec-gateway-backend/internal/metrics"
	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

const samplePoints = 48
const sampleInterval = 3 * time.Second

type Driver interface {
	ListNics() ([]model.Nic, error)
	ListRoutes() ([]model.Route, error)
	AddRoute(r model.Route) error // = vpp_set_route.sh add (VPP + Linux)
	DelRoute(r model.Route) error // carries dest/gateway/iface so real deletes work
	Traffic() (rxMbps, txMbps []float64) // 仅吞吐历史；CPU/内存/磁盘由 system 驱动统一提供
	// 网口绑定 (= auto_bind.sh DPDK bond)
	ListBonds() ([]map[string]any, error)
	AddBond(name, mode string, members []string) error
	DelBond(name string) error // by 逻辑网卡名
}

type Mock struct {
	mu     sync.Mutex
	routes []model.Route
	bonds  []map[string]any
	nextID int64
	rx, tx *metrics.Ring
}

func NewMock() *Mock {
	m := &Mock{
		nextID: 100,
		rx:     metrics.NewRing(samplePoints),
		tx:     metrics.NewRing(samplePoints),
		bonds: []map[string]any{
			{"id": int64(1), "name": "bond0", "up": true, "mode": "active-backup", "members": "eth0, eth1", "ipv4": "12.12.12.10", "gw4": "12.12.12.1", "ipv6": "2001:db8::8a2e:10", "gw6": "2001:db8::1"},
		},
		routes: []model.Route{
			{ID: 1, Dest: "11.1.0.0/24", Gateway: "10.50.91.221", Iface: "eth0", Priority: 1, Type: "静态"},
			{ID: 2, Dest: "12.1.0.0/24", Gateway: "172.16.1.2", Iface: "tap1", Priority: 2, Type: "直连"},
		},
	}
	m.rx.Fill(8)
	m.tx.Fill(6)
	go m.sample()
	return m
}

// sample feeds the traffic rings with smooth synthetic throughput.
func (m *Mock) sample() {
	t := 0.0
	tick := time.NewTicker(sampleInterval)
	defer tick.Stop()
	for range tick.C {
		t += 0.3
		m.rx.Push(math.Round((10+8*math.Abs(math.Sin(t)))*10) / 10)
		m.tx.Push(math.Round((7+6*math.Abs(math.Cos(t*0.8)))*10) / 10)
	}
}

func (m *Mock) ListNics() ([]model.Nic, error) {
	return []model.Nic{
		{ID: 1, Name: "eth0", Status: "up", IPv4: "10.50.77.200", GW4: "10.50.77.1", IPv6: "2001:db8::8a2e:03", GW6: "2001:db8::1"},
		{ID: 2, Name: "eth1", Status: "up", IPv4: "10.50.78.200", GW4: "10.50.78.1", IPv6: "2001:db8::8a2e:04", GW6: "2001:db8::1"},
		{ID: 3, Name: "eth2", Status: "down", IPv4: "12.12.12.12", GW4: "12.12.12.1", IPv6: "—", GW6: "—"},
	}, nil
}

func (m *Mock) ListRoutes() ([]model.Route, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.Route, len(m.routes))
	copy(out, m.routes)
	return out, nil
}

func (m *Mock) AddRoute(r model.Route) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	r.ID = m.nextID
	if r.Type == "" {
		r.Type = "静态"
	}
	m.routes = append([]model.Route{r}, m.routes...)
	log.Printf("[vpp-mock] ip route add %s via %s %s", r.Dest, r.Gateway, r.Iface)
	return nil
}

func (m *Mock) DelRoute(r model.Route) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := m.routes[:0]
	for _, x := range m.routes {
		// match by id when present, else by dest/gateway/iface (real path)
		if (r.ID != 0 && x.ID == r.ID) || (r.ID == 0 && x.Dest == r.Dest && x.Gateway == r.Gateway && x.Iface == r.Iface) {
			continue
		}
		out = append(out, x)
	}
	m.routes = out
	log.Printf("[vpp-mock] ip route del %s via %s %s", r.Dest, r.Gateway, r.Iface)
	return nil
}

func (m *Mock) ListBonds() ([]map[string]any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]map[string]any, len(m.bonds))
	copy(out, m.bonds)
	return out, nil
}

func (m *Mock) AddBond(name, mode string, members []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	memberStr := ""
	for i, mb := range members {
		if i > 0 {
			memberStr += ", "
		}
		memberStr += mb
	}
	m.bonds = append([]map[string]any{{"id": m.nextID, "name": name, "up": true, "mode": mode, "members": memberStr, "ipv4": "—", "gw4": "—", "ipv6": "—", "gw6": "—"}}, m.bonds...)
	log.Printf("[vpp-mock] create bond %s mode=%s members=%v", name, mode, members)
	return nil
}

func (m *Mock) DelBond(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := m.bonds[:0]
	for _, b := range m.bonds {
		if b["name"] != name {
			out = append(out, b)
		}
	}
	m.bonds = out
	log.Printf("[vpp-mock] delete bond %s", name)
	return nil
}

func (m *Mock) Traffic() (rx, tx []float64) {
	return m.rx.Snapshot(), m.tx.Snapshot()
}

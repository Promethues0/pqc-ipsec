//go:build real

// Kernel fallback for hosts without VPP (e.g. plain cloud VMs running kernel
// XFRM instead of the VPP/DPDK data plane): read interfaces/routes from the
// kernel via `ip -j ...` so the 网络配置 page is usable without VPP.
package vpp

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

func kernelNics() ([]model.Nic, error) {
	out, err := exec.Command("ip", "-j", "addr", "show").Output()
	if err != nil {
		return nil, err
	}
	var raw []struct {
		Ifname    string `json:"ifname"`
		Operstate string `json:"operstate"`
		AddrInfo  []struct {
			Family    string `json:"family"`
			Local     string `json:"local"`
			Prefixlen int    `json:"prefixlen"`
		} `json:"addr_info"`
	}
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, err
	}
	gws := kernelGateways()
	var nics []model.Nic
	var id int64
	for _, it := range raw {
		if it.Ifname == "lo" {
			continue
		}
		id++
		n := model.Nic{ID: id, Name: it.Ifname, Status: strings.ToLower(it.Operstate), IPv4: "—", GW4: "—", IPv6: "—", GW6: "—"}
		if n.Status == "" || n.Status == "unknown" {
			n.Status = "up"
		}
		for _, a := range it.AddrInfo {
			cidr := fmt.Sprintf("%s/%d", a.Local, a.Prefixlen)
			if a.Family == "inet" && n.IPv4 == "—" {
				n.IPv4 = cidr
			} else if a.Family == "inet6" && n.IPv6 == "—" {
				n.IPv6 = cidr
			}
		}
		if gw, ok := gws[it.Ifname]; ok {
			n.GW4 = gw
		}
		nics = append(nics, n)
	}
	return nics, nil
}

func kernelGateways() map[string]string {
	m := map[string]string{}
	out, err := exec.Command("ip", "-j", "route", "show", "default").Output()
	if err != nil {
		return m
	}
	var rt []struct {
		Dev     string `json:"dev"`
		Gateway string `json:"gateway"`
	}
	_ = json.Unmarshal(out, &rt)
	for _, x := range rt {
		if x.Dev != "" && x.Gateway != "" {
			m[x.Dev] = x.Gateway
		}
	}
	return m
}

func kernelRoutes() ([]model.Route, error) {
	out, err := exec.Command("ip", "-j", "route", "show").Output()
	if err != nil {
		return nil, err
	}
	var rt []struct {
		Dst      string `json:"dst"`
		Gateway  string `json:"gateway"`
		Dev      string `json:"dev"`
		Protocol string `json:"protocol"`
	}
	if err := json.Unmarshal(out, &rt); err != nil {
		return nil, err
	}
	var routes []model.Route
	var id int64
	for _, x := range rt {
		id++
		dest := x.Dst
		if dest == "default" {
			dest = "0.0.0.0/0"
		}
		gw := x.Gateway
		typ := "静态"
		if gw == "" {
			gw, typ = "直连", "直连"
		}
		routes = append(routes, model.Route{ID: id, Dest: dest, Gateway: gw, Iface: x.Dev, Type: typ})
	}
	return routes, nil
}

// kernelBonds：内核 bonding 罕见且与 VPP bond 语义不同，无 VPP 时返回空（页面显示无绑定，不报错）。
func kernelBonds() ([]map[string]any, error) { return []map[string]any{}, nil }

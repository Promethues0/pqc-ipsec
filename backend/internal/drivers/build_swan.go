//go:build swan

// strongSwan-only build (-tags swan): 真 VICI 驱动接真 strongSwan（govici，纯 Go 无 CGO），
// 但 VPP 与 system 仍用 mock —— 用于「隔离 strongSwan（如 /opt/strongswan6）不带 VPP」的场景。
// 与 -tags real（appliance 全真含 VPP）区分开，避免为了真网关被迫拖入 govpp/VPP。
package drivers

import (
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/system"
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/vici"
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/vpp"
	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

const Kind = "swan"

func NewVici(lister func() []model.Policy) vici.Driver { return vici.NewReal(lister) }
func NewVpp() vpp.Driver                               { return vpp.NewMock() }
func NewSystem() system.Driver                         { return system.NewMock() }

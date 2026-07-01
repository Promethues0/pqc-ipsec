//go:build real

// Appliance build (-tags real): live drivers talking to strongSwan (govici),
// VPP (govpp stats + vppctl) and the OS. Build on the device with:
//
//	go get github.com/strongswan/govici/vici go.fd.io/govpp
//	go build -tags real ./cmd/mgmt-api
package drivers

import (
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/system"
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/vici"
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/vpp"
	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

const Kind = "real"

func NewVici(lister func() []model.Policy) vici.Driver { return vici.NewReal(lister) }
func NewVpp() vpp.Driver                               { return vpp.NewReal() }
func NewSystem() system.Driver                         { return system.NewReal() }

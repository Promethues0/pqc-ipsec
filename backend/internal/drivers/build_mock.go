//go:build !real && !swan

// Default build: in-memory mock drivers. Runs anywhere (macOS, CI) with no
// strongSwan/VPP. Select with MGMT_DRIVER=mock (the default).
package drivers

import (
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/system"
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/vici"
	"github.com/zhulong/ipsec-gateway-backend/internal/drivers/vpp"
	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

// Kind reports which driver set is compiled in.
const Kind = "mock"

func NewVici(lister func() []model.Policy) vici.Driver { return vici.NewMock(lister) }
func NewVpp() vpp.Driver                               { return vpp.NewMock() }
func NewSystem() system.Driver                         { return system.NewMock() }

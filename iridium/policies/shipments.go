package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
)

// ShipmentPolicy: staff manage shipments under an order; deletions are
// admin-only.
type ShipmentPolicy struct{}

func (p *ShipmentPolicy) View(ctx context.CustomContext, model *database.Shipment) bool {
	_, ok := ctx.User()
	return ok
}

func (p *ShipmentPolicy) ViewAll(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *ShipmentPolicy) Edit(ctx context.CustomContext, model *database.Shipment) bool {
	_, ok := ctx.User()
	return ok
}

func (p *ShipmentPolicy) Create(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *ShipmentPolicy) Delete(ctx context.CustomContext, model *database.Shipment) bool {
	iu, ok := ctx.User()
	return ok && database.IsAdmin(iu)
}

func init() {
	policy.RegisterTypedPolicy[database.Shipment](&ShipmentPolicy{})
}

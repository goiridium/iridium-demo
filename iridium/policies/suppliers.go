package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
)

// SupplierPolicy: staff manage suppliers and their product links; deleting a
// supplier is admin-only.
type SupplierPolicy struct{}

func (p *SupplierPolicy) View(ctx context.CustomContext, model *database.Supplier) bool {
	_, ok := ctx.User()
	return ok
}

func (p *SupplierPolicy) ViewAll(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *SupplierPolicy) Edit(ctx context.CustomContext, model *database.Supplier) bool {
	_, ok := ctx.User()
	return ok
}

func (p *SupplierPolicy) Create(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *SupplierPolicy) Delete(ctx context.CustomContext, model *database.Supplier) bool {
	iu, ok := ctx.User()
	return ok && database.IsAdmin(iu)
}

// DeliveryPolicy: deliveries are a record of received stock. They are created
// by the receiving page and never edited or deleted.
type DeliveryPolicy struct{}

func (p *DeliveryPolicy) View(ctx context.CustomContext, model *database.Delivery) bool {
	_, ok := ctx.User()
	return ok
}

func (p *DeliveryPolicy) ViewAll(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *DeliveryPolicy) Edit(ctx context.CustomContext, model *database.Delivery) bool {
	return false
}

func (p *DeliveryPolicy) Create(ctx context.CustomContext) bool {
	return false
}

func (p *DeliveryPolicy) Delete(ctx context.CustomContext, model *database.Delivery) bool {
	return false
}

func init() {
	policy.RegisterTypedPolicy[database.Supplier](&SupplierPolicy{})
	policy.RegisterTypedPolicy[database.Delivery](&DeliveryPolicy{})
}

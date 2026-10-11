package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
)

// OrderPolicy: staff run the order queue; cancelling or deleting orders is
// admin-only.
type OrderPolicy struct{}

func (p *OrderPolicy) View(ctx context.CustomContext, model *database.Order) bool {
	_, ok := ctx.User()
	return ok
}

func (p *OrderPolicy) ViewAll(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *OrderPolicy) Edit(ctx context.CustomContext, model *database.Order) bool {
	_, ok := ctx.User()
	return ok
}

func (p *OrderPolicy) Create(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *OrderPolicy) Delete(ctx context.CustomContext, model *database.Order) bool {
	iu, ok := ctx.User()
	return ok && database.IsAdmin(iu)
}

func init() {
	policy.RegisterTypedPolicy[database.Order](&OrderPolicy{})
}

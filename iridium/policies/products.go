package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
)

// ProductPolicy: any signed-in team member can view and edit the catalogue,
// but only admins delete products.
type ProductPolicy struct{}

func (p *ProductPolicy) View(ctx context.CustomContext, model *database.Product) bool {
	_, ok := ctx.User()
	return ok
}

func (p *ProductPolicy) ViewAll(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *ProductPolicy) Edit(ctx context.CustomContext, model *database.Product) bool {
	_, ok := ctx.User()
	return ok
}

func (p *ProductPolicy) Create(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *ProductPolicy) Delete(ctx context.CustomContext, model *database.Product) bool {
	iu, ok := ctx.User()
	return ok && database.IsAdmin(iu)
}

func init() {
	policy.RegisterTypedPolicy[database.Product](&ProductPolicy{})
}

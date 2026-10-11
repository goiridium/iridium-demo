package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
)

// CustomerPolicy: signed-in staff manage customers; deletions are admin-only.
type CustomerPolicy struct{}

func (p *CustomerPolicy) View(ctx context.CustomContext, model *database.Customer) bool {
	_, ok := ctx.User()
	return ok
}

func (p *CustomerPolicy) ViewAll(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *CustomerPolicy) Edit(ctx context.CustomContext, model *database.Customer) bool {
	_, ok := ctx.User()
	return ok
}

func (p *CustomerPolicy) Create(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *CustomerPolicy) Delete(ctx context.CustomContext, model *database.Customer) bool {
	iu, ok := ctx.User()
	return ok && database.IsAdmin(iu)
}

func init() {
	policy.RegisterTypedPolicy[database.Customer](&CustomerPolicy{})
}

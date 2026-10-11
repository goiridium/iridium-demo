package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
)

// CategoryPolicy: signed-in staff manage the catalogue tree; deletions are
// admin-only because they can orphan products.
type CategoryPolicy struct{}

func (p *CategoryPolicy) View(ctx context.CustomContext, model *database.Category) bool {
	_, ok := ctx.User()
	return ok
}

func (p *CategoryPolicy) ViewAll(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *CategoryPolicy) Edit(ctx context.CustomContext, model *database.Category) bool {
	_, ok := ctx.User()
	return ok
}

func (p *CategoryPolicy) Create(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *CategoryPolicy) Delete(ctx context.CustomContext, model *database.Category) bool {
	iu, ok := ctx.User()
	return ok && database.IsAdmin(iu)
}

func init() {
	policy.RegisterTypedPolicy[database.Category](&CategoryPolicy{})
}

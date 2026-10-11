package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
)

// UserPolicy guards team accounts: everyone signed in can read the team, but
// only admins manage accounts.
type UserPolicy struct{}

func (p *UserPolicy) View(ctx context.CustomContext, model *database.User) bool {
	_, ok := ctx.User()
	return ok
}

func (p *UserPolicy) ViewAll(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	return ok
}

func (p *UserPolicy) Edit(ctx context.CustomContext, model *database.User) bool {
	iu, ok := ctx.User()
	return ok && database.IsAdmin(iu)
}

func (p *UserPolicy) Create(ctx context.CustomContext) bool {
	iu, ok := ctx.User()
	return ok && database.IsAdmin(iu)
}

func (p *UserPolicy) Delete(ctx context.CustomContext, model *database.User) bool {
	iu, ok := ctx.User()
	return ok && database.IsAdmin(iu)
}

func init() {
	policy.RegisterTypedPolicy[database.User](&UserPolicy{})
}

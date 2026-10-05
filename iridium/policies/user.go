package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
)

type UserPolicy struct{}

func (p *UserPolicy) View(ctx context.CustomContext, appointment *database.User) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func (p *UserPolicy) ViewAll(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func (p *UserPolicy) Edit(ctx context.CustomContext, appointment *database.User) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func (p *UserPolicy) Delete(ctx context.CustomContext, appointment *database.User) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func init() {
	policy.RegisterTypedPolicy[database.User](&UserPolicy{})
}

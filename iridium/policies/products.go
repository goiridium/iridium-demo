package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
)

type ProductPolicy struct{}

func (p *ProductPolicy) View(ctx context.CustomContext, appointment *database.Product) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func (p *ProductPolicy) ViewAll(ctx context.CustomContext) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func (p *ProductPolicy) Edit(ctx context.CustomContext, appointment *database.Product) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func (p *ProductPolicy) Delete(ctx context.CustomContext, appointment *database.Product) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func init() {
	policy.RegisterTypedPolicy[database.Product](&ProductPolicy{})
}

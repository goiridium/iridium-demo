package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/core/context"
)

// The checks every policy here is built from. Each takes the model so it fits
// policy.Ability; none of them reads it.

func signedIn[T any](ctx context.CustomContext, _ *T) bool {
	_, ok := ctx.User()
	return ok
}

func adminOnly[T any](ctx context.CustomContext, _ *T) bool {
	iu, ok := ctx.User()
	return ok && database.IsAdmin(iu)
}

func never[T any](context.CustomContext, *T) bool {
	return false
}

package policies

import (
	"github.com/goiridium/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium-demo/database"
)

// Orders: staff run the order queue; cancelling or deleting orders is
// admin-only.
func init() {
	policy.RegisterTypedPolicy[database.Order](policy.For[database.Order]().
		Ability("view", signedIn[database.Order]).
		Ability("viewAll", signedIn[database.Order]).
		Ability("edit", signedIn[database.Order]).
		Ability("create", signedIn[database.Order]).
		Ability("delete", adminOnly[database.Order]))
}

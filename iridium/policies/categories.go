package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
)

// Categories: signed-in staff manage the catalogue tree; deletions are
// admin-only because they can orphan products.
func init() {
	policy.RegisterTypedPolicy[database.Category](policy.For[database.Category]().
		Ability("view", signedIn[database.Category]).
		Ability("viewAll", signedIn[database.Category]).
		Ability("edit", signedIn[database.Category]).
		Ability("create", signedIn[database.Category]).
		Ability("delete", adminOnly[database.Category]))
}

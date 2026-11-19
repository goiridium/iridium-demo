package policies

import (
	"github.com/goiridium/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium-demo/database"
)

// Products: any signed-in team member can view and edit the catalogue,
// but only admins delete products.
func init() {
	policy.RegisterTypedPolicy[database.Product](policy.For[database.Product]().
		Ability("view", signedIn[database.Product]).
		Ability("viewAll", signedIn[database.Product]).
		Ability("edit", signedIn[database.Product]).
		Ability("create", signedIn[database.Product]).
		Ability("delete", adminOnly[database.Product]))
}

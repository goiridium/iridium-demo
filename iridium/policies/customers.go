package policies

import (
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium/bootstrap/auth/policy"
)

// Customers: signed-in staff manage customers; deletions are admin-only.
func init() {
	policy.RegisterTypedPolicy[database.Customer](policy.For[database.Customer]().
		Ability("view", signedIn[database.Customer]).
		Ability("viewAll", signedIn[database.Customer]).
		Ability("edit", signedIn[database.Customer]).
		Ability("create", signedIn[database.Customer]).
		Ability("delete", adminOnly[database.Customer]))
}

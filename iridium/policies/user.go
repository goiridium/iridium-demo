package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
)

// Users guard team accounts: everyone signed in can read the team, but
// only admins manage accounts.
func init() {
	policy.RegisterTypedPolicy[database.User](policy.For[database.User]().
		Ability("view", signedIn[database.User]).
		Ability("viewAll", signedIn[database.User]).
		Ability("edit", adminOnly[database.User]).
		Ability("create", adminOnly[database.User]).
		Ability("delete", adminOnly[database.User]))
}

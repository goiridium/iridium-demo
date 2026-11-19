package policies

import (
	"github.com/goiridium/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium-demo/database"
)

// Shipments: staff manage shipments under an order; deletions are
// admin-only.
func init() {
	policy.RegisterTypedPolicy[database.Shipment](policy.For[database.Shipment]().
		Ability("view", signedIn[database.Shipment]).
		Ability("viewAll", signedIn[database.Shipment]).
		Ability("edit", signedIn[database.Shipment]).
		Ability("create", signedIn[database.Shipment]).
		Ability("delete", adminOnly[database.Shipment]))
}

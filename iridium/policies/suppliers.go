package policies

import (
	"github.com/goiridium/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium-demo/database"
)

func init() {
	// Suppliers: staff manage suppliers and their product links; deleting a
	// supplier is admin-only.
	policy.RegisterTypedPolicy[database.Supplier](policy.For[database.Supplier]().
		Ability("view", signedIn[database.Supplier]).
		Ability("viewAll", signedIn[database.Supplier]).
		Ability("edit", signedIn[database.Supplier]).
		Ability("create", signedIn[database.Supplier]).
		Ability("delete", adminOnly[database.Supplier]))

	// Deliveries are a record of received stock. They are created by the
	// receiving page and never edited or deleted.
	policy.RegisterTypedPolicy[database.Delivery](policy.For[database.Delivery]().
		Ability("view", signedIn[database.Delivery]).
		Ability("viewAll", signedIn[database.Delivery]).
		Ability("edit", never[database.Delivery]).
		Ability("create", never[database.Delivery]).
		Ability("delete", never[database.Delivery]))
}

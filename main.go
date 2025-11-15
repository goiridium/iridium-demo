package main

import (
	"net/http"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/panels"
	"github.com/iridiumgo/iridium-demo/iridium/policies"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/panel_registry"
)

func main() {
	database.InitDB("./database.db")
	mux := http.NewServeMux()
	core.InitDefaultBootstraps()
	auth.SetUserResolver[*database.User]()

	// Register Policies
	policy.RegisterPolicies(map[interface{}]policy.Policy{
		database.Appointment{}: &policies.AppointmentPolicy{},
		database.User{}:        &policies.UserPolicy{},
		database.Product{}:     &policies.ProductPolicy{},
	})

	iridiumRegistry := panel_registry.Registry.RegisterPanels(
		panels.NewAdminPanel(mux),
	).RegisterExternalPages(
		// app.NewLoginPage(),
	)
	core.InitAndServe(mux, iridiumRegistry)
}

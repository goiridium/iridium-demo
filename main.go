package main

import (
	"net/http"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/panels"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/iridium"
)

func main() {
	database.InitDB("./database.db")
	mux := http.NewServeMux()
	auth.SetUserResolver[*database.User]()

	c := config.NewIridiumConfig()
	c.AppPort = "8080"
	config.Config = c
	iridium.NewIridiumApp(c).
		RegisterPanels(
			panels.NewAdminPanel(mux),
		).
		Serve(mux)
}

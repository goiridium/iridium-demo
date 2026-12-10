package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/applog"
	"github.com/goiridium/iridium-demo/iridium/floor"
	"github.com/goiridium/iridium-demo/iridium/panels"
	_ "github.com/goiridium/iridium-demo/iridium/policies"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium-demo/uploads"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/network/sse"
)

func newHandler() (http.Handler, error) {
	if _, err := database.InitDB("./database.db"); err != nil {
		return nil, err
	}
	return buildHandler(), nil
}

func buildHandler() http.Handler {
	mux := http.NewServeMux()
	registerSourcePreview(mux)
	user.RegisterType[*database.User]()
	gormdriver.SetGlobalDB(database.DB)

	iridium.NewApp(newConfig()).
		RegisterPanels(
			panels.NewAdminPanel(mux),
			panels.NewOpsPanel(mux),
		).
		Initialize(mux)
	// The demo opens on the Fleet monitor; Switch demo leads to the store.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ops", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /admin/media/{directory}/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx := ctxbase.NewContext(r, w)
		if _, ok := ctx.User(); !ok {
			http.Error(w, "Sign in to view uploaded files", http.StatusUnauthorized)
			return
		}
		if err := uploads.Driver().
			Load(w, r, r.PathValue("id"), r.PathValue("directory")); err != nil {
			http.NotFound(w, r)
		}
	})
	handler := middleware.Recovery(middleware.SecurityHeaders(middleware.CSRF(mux)))
	if applog.Dir() != "" {
		handler = applog.Requests(handler)
	}
	return handler
}

func main() {
	// The native server keeps log files for the System logs page; the browser
	// build has no filesystem.
	if !database.BrowserDemo {
		if err := applog.Open("./storage/logs"); err != nil {
			log.Printf("logs disabled: %v", err)
		} else {
			database.OnActivity = func(a database.Activity) {
				applog.Write(applog.StoreFile, "INFO", a.Message, "actor", a.Actor, "area", a.Kind)
			}
			applog.Write(applog.StoreFile, "INFO", "Northwind Store starting")
		}
	}
	h, err := newHandler()
	if err != nil {
		log.Fatal(err)
	}
	defer sse.GlobalBroker.Close()
	// The fulfilment floor runs for the life of the process. Tests build the
	// handler without it and step the floor themselves; DEMO_FLOOR=off keeps
	// it still for scripted checks of the built binary.
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	if os.Getenv("DEMO_FLOOR") != "off" {
		floor.Start(ctx, 1500*time.Millisecond)
	}
	// The Fleet monitor's sampler reads the simulated hosts every two seconds.
	// DEMO_FLEET=off holds the readings still.
	if os.Getenv("DEMO_FLEET") != "off" {
		telemetry.Start(ctx, telemetry.Interval)
	}
	if pool, err := database.DB.DB(); err == nil {
		defer pool.Close()
	}
	serve(h)
}

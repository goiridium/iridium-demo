package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/floor"
	"github.com/iridiumgo/iridium-demo/iridium/panels"
	_ "github.com/iridiumgo/iridium-demo/iridium/policies"
	"github.com/iridiumgo/iridium-demo/uploads"
	"github.com/iridiumgo/iridium/core/auth/user"
	ircontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/iridium"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/network/sse"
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

	iridium.NewIridiumApp(newConfig()).
		RegisterPanels(
			panels.NewAdminPanel(mux),
		).
		Initialize(mux)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /admin/media/{directory}/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx := ircontext.NewContext(r, w)
		if _, ok := ctx.User(); !ok {
			http.Error(w, "Sign in to view uploaded files", http.StatusUnauthorized)
			return
		}
		if err := uploads.Driver().Load(w, r, r.PathValue("id"), r.PathValue("directory")); err != nil {
			http.NotFound(w, r)
		}
	})
	return middleware.RecoveryMiddleware(middleware.SecurityHeaders(middleware.CSRFMiddleware(mux)))
}

func main() {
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
	if pool, err := database.DB.DB(); err == nil {
		defer pool.Close()
	}
	serve(h)
}

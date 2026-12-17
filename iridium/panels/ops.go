package panels

import (
	"context"
	"fmt"
	"net/http"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/alerts"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/hosts"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/provision"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/rules"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/sensors"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
)

// OpsPath is where the Fleet monitor panel is served.
const OpsPath = "ops"

// NewOpsPanel is the Fleet monitor: a second panel in the same app, beside the
// store. It watches a simulated server room held in memory and uses the same
// accounts, session and notification centre (the app's) as the store.
func NewOpsPanel(mux *http.ServeMux) *panel.Panel {
	telemetry.Default.OnAlert(notifyWatcher)
	// The overview is a layout manager page, which needs a slug of its own.
	// The panel's root opens it.
	toOverview := http.RedirectHandler("/"+OpsPath+"/overview", http.StatusSeeOther)
	mux.Handle("GET /"+OpsPath+"/{$}", toOverview)
	mux.Handle("GET /"+OpsPath, toOverview)
	items := []pages.IPanelItem{
		NewOpsOverview(),
		hosts.NewHostsPage(),
		hosts.NewHostPage(),
		sensors.NewSensorsPage(),
		alerts.NewAlertsPage(),
		rules.NewRulesPage(),
		provision.NewImportPage(),
	}
	return panel.New(mux).
		ID("ops").
		Path(OpsPath).
		PanelItems(items...).
		StandalonePages(loginPage(loginCopy{
			panel:    OpsPath,
			brand:    "Fleet monitor",
			eyebrow:  "AN IRIDIUM SHOWCASE",
			title:    "Fleet monitor demo",
			subtitle: "Sixteen simulated hosts with live readings.",
			source:   "fleet-login",
		})).
		NavTopTitle("Fleet monitor").
		NavTopDescription("Server room").
		NavTopIcon(icons.Server).
		NavTopLink("/"+OpsPath+"/overview").
		HeaderActions(switchDemo(OpsPath), starRepo(), backToSite()).
		NavStyle(panel.NavLeft).
		UserMenu(
			panel.NewUserMenu().
				Title("Fleet monitor").
				LabelFn(func(ctx *ctxpanel.PanelMenu) (string, error) {
					if account, ok := ctx.UserAs[*database.User](); ok {
						return account.Name, nil
					}
					return "My account", nil
				}).
				Actions(
					appearanceAction(),
					panel.NewMenuAction("logout").
						Label("Sign out").
						Icon(icons.LogOut).
						Callback(func(ctx *ctxpanel.PanelMenu) error {
							return ctx.LogoutUser()
						}),
				),
		).
		AuthMiddleware(
			middleware.RequireUserAccount,
		).
		PanelMiddleware(
			middleware.Spa,
			middleware.ErrorPages,
		)
}

// notifyWatcher tells the user who injected a fault when it trips an alert.
// ctx is the sampler's, which carries the app.
func notifyWatcher(ctx context.Context, a telemetry.Alert, watcher uint) {
	var u database.User
	if database.DB == nil {
		return
	}
	if database.DB.WithContext(ctx).
		First(&u, watcher).Error != nil {
		return
	}
	n := notification.New(fmt.Sprintf("%s on %s", a.Rule, a.Host)).
		Description(fmt.Sprintf("Your fault tripped a %s alert: %s at %s.", a.Severity, a.Metric, telemetry.FormatValue(a.Value, a.Unit)))
	if a.Severity == "critical" {
		n = n.Danger()
	} else {
		n = n.Warning()
	}
	n.SendTo(ctx, &u)
}

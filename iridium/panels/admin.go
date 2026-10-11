package panels

import (
	"net/http"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/applog"
	"github.com/iridiumgo/iridium-demo/iridium/pages/activity"
	"github.com/iridiumgo/iridium-demo/iridium/pages/fulfilment"
	"github.com/iridiumgo/iridium-demo/iridium/pages/logs"
	"github.com/iridiumgo/iridium-demo/iridium/pages/receiving"
	"github.com/iridiumgo/iridium-demo/iridium/pages/warehouse"
	"github.com/iridiumgo/iridium-demo/iridium/resources/categories"
	"github.com/iridiumgo/iridium-demo/iridium/resources/customers"
	"github.com/iridiumgo/iridium-demo/iridium/resources/deliveries"
	"github.com/iridiumgo/iridium-demo/iridium/resources/orders"
	"github.com/iridiumgo/iridium-demo/iridium/resources/products"
	"github.com/iridiumgo/iridium-demo/iridium/resources/suppliers"
	"github.com/iridiumgo/iridium-demo/iridium/resources/users"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/notification/gormstore"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	registerNotificationCentre()
	items := []IPanel.IPanelItem{
		NewDashboard(),
		customers.GetCustomerResource(),
		products.GetProductResource(),
		categories.GetCategoryResource(),
		orders.GetOrderResource(),
		receiving.NewReceivePage(),
		suppliers.GetSupplierResource(),
		deliveries.GetDeliveryResource(),
		NewControlRoom(),
		fulfilment.NewFloorPage(),
		warehouse.NewWarehouseNav(),
		activity.NewActivityPage(),
		users.NewUserResource(),
		NewShowcase(),
	}
	// Log files exist only on the native server.
	if applog.Dir() != "" {
		items = append(items, logs.NewLogsPage())
	}
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		PanelItems(items...).
		StandalonePages(NewLoginPage()).
		PersistedNotifications(notification.GetPersistedCentre()).
		NavStyle(panel.NavLeft).
		UserMenu(
			panel.NewUserMenu().
				Title("Northwind Store").
				LabelFn(func(ctx *ctxPanel.PanelMenu) string {
					if iu, ok := ctx.User(); ok {
						if account, ok := iu.(*database.User); ok {
							return account.Name
						}
					}
					return "My account"
				}).
				Actions(
					appearanceAction(),
					panel.NewMenuAction("logout").
						Label("Sign out").
						Icon(icons.LogOut).
						Callback(func(ctx *ctxPanel.PanelMenu) error {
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

// registerNotificationCentre wires the persisted inbox to the store's
// notification model. Every panel renders the bell and slide-over from the
// registered centre. The table itself is migrated with the other models in
// database.InitDB.
func registerNotificationCentre() {
	store := gormstore.New[*database.DatabaseNotification](database.DB)
	centre := notification.NewPersistedCentre(store, func() *database.DatabaseNotification {
		return &database.DatabaseNotification{}
	})
	notification.SetPersistedCentre(centre)
}

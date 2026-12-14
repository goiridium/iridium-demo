package panels

import (
	"net/http"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/activity"
	"github.com/goiridium/iridium-demo/iridium/pages/fulfilment"
	"github.com/goiridium/iridium-demo/iridium/pages/receiving"
	"github.com/goiridium/iridium-demo/iridium/pages/warehouse"
	"github.com/goiridium/iridium-demo/iridium/resources/categories"
	"github.com/goiridium/iridium-demo/iridium/resources/customers"
	"github.com/goiridium/iridium-demo/iridium/resources/deliveries"
	"github.com/goiridium/iridium-demo/iridium/resources/orders"
	"github.com/goiridium/iridium-demo/iridium/resources/products"
	"github.com/goiridium/iridium-demo/iridium/resources/suppliers"
	"github.com/goiridium/iridium-demo/iridium/resources/users"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/gormstore"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	registerNotificationCentre()
	items := []pages.IPanelItem{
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
	items = append(items, nativeItems()...)
	return panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(items...).
		StandalonePages(NewLoginPage()).
		PersistedNotifications(notification.GetPersistedCentre()).
		NavTopTitle("Northwind Store").
		NavTopLink("/admin").
		HeaderActions(switchDemo("admin")).
		NavStyle(panel.NavLeft).
		UserMenu(
			panel.NewUserMenu().
				Title("Northwind Store").
				LabelFn(func(ctx *ctxpanel.PanelMenu) (string, error) {
					if iu, ok := ctx.User(); ok {
						if account, ok := iu.(*database.User); ok {
							return account.Name, nil
						}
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

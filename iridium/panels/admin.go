package panels

import (
	"net/http"

	"github.com/iridiumgo/iridium-demo/iridium/resources/appointments"
	"github.com/iridiumgo/iridium-demo/iridium/resources/products"
	"github.com/iridiumgo/iridium-demo/iridium/resources/users"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		PanelItems(
			users.NewUserResource(),
			appointments.GetAppointmentResource(),
			products.GetProductResource(),
			NewDashboard(),
		).
		StandalonePages(NewLoginPage()).
		NavStyle(panel.NavLeft).
		UserMenu(
			panel.NewUserMenu().
				Title("Demo account").
				Actions(
					panel.NewMenuAction("logout").
						Label("Sign out").
						Icon(icons.LogOut).
						Callback(func(ctx *ctxPanel.PanelMenu) error {
							ctx.LogoutUser()
							return nil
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

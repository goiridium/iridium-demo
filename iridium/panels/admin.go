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
				Title("Admin").
				Actions(
					panel.NewMenuAction("hello").
						Label("Hello").
						Icon(icons.Album).
						Shortcut("cmd+L").
						Callback(func(ctx *ctxPanel.PanelMenu) error {
							return nil
						}),
					panel.NewMenuAction("logout").
						Label("Logout").
						Icon(icons.LogOut).
						Shortcut("CTRL+K").
						Callback(func(ctx *ctxPanel.PanelMenu) error {
							ctx.LogoutUser()
							return nil
						}),
				),
		).
		NavStyle(panel.NavLeft).
		AuthMiddleware(
			middleware.RequireUserAccount,
		).
		PanelMiddleware(
			middleware.Spa,
			middleware.ErrorPages,
		)
}

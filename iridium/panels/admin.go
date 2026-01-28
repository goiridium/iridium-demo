package panels

import (
	"net/http"

	"github.com/iridiumgo/iridium-demo/iridium/resources/appointments"
	"github.com/iridiumgo/iridium-demo/iridium/resources/products"
	"github.com/iridiumgo/iridium-demo/iridium/resources/users"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/view/icon/icons"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		Resources(
			users.NewUserResource(),
			appointments.GetAppointmentResource(),
			products.GetProductResource(),
		).
		Pages(
			NewDashboard(),
		).
		NavStyle(panel.NavLeft).
		UserMenu(
			panel.NewUserMenu().
				Title("Admin").
				Actions(
					panel.NewMenuAction("hello").
						Label("Hello").
						Icon(icons.Album).
						ShortCut("cmd+L").
						Callback(func(ctx *context.PanelMenu) {

						}),
					panel.NewMenuAction("logout").
						Label("Logout").
						Icon(icons.LogOut).
						TopSeparator().
						ShortCut("CTRL+K").
						Callback(func(ctx *context.PanelMenu) {
							ctx.LogoutUser()
						}),
				),
		).
		NavStyle(panel.NavLeft).
		RootMiddleware(
			middleware.SetPanel,
		).
		PanelMiddleware(
			middleware.Spa,
			middleware.ErrorPages,
		).
		SetThemePath("./static/theme.css").
		AuthMiddleware(
			middleware.RequireAuthMiddleware,
		)
}

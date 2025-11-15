package panels

import (
	"net/http"

	"github.com/iridiumgo/iridium-demo/iridium/resources/appointments"
	"github.com/iridiumgo/iridium-demo/iridium/resources/products"
	"github.com/iridiumgo/iridium-demo/iridium/resources/users"
	"github.com/iridiumgo/iridium-demo/iridium/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page/examples"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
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
			examples.NewDashboard().
				NavigationIcon(icons.House).
				HeaderWidgets(widgets.NewStatWidget()),
		).
		NavStyle(panel.NavLeft).
		LoginPage(
			examples.NewLoginPage[*models.User]().
				Title("Welcome to Iridium Admin").
				Description("Please login to continue").
				Icon(icons.Lock),
		).
		UserMenu(
			panel.NewUserMenu().
				Title("Admin").
				Actions(
					panel.NewMenuAction("hello").
						Label("Hello").
						Icon(icons.Album).
						ShortCut("cmd+L").
						Callback(func(ctx *context.PanelMenuContext) {
						}),
					panel.NewMenuAction("logout").
						Label("Logout").
						Icon(icons.LogOut).
						TopSeparator().
						ShortCut("CTRL+K").
						Callback(func(ctx *context.PanelMenuContext) {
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

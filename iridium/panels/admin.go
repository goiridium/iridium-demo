package panels

import (
	"net/http"

	"github.com/iridiumgo/iridium-demo/iridium/resources/appointments"
	"github.com/iridiumgo/iridium-demo/iridium/resources/products"
	"github.com/iridiumgo/iridium-demo/iridium/resources/users"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/view/pages"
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
			pages.NewDashboardPage(),
		).
		NavStyle(panel.NavLeft).
		Middleware(
			middleware.SetPanel,
			middleware.Spa,
			middleware.ErrorPages,
		).
		SetThemePath("./static/theme.css").
		AuthMiddleware()
}

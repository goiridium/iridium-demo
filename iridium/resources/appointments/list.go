package appointments

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/bootstrap/auth/gate"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/widget/chart"
)

func listPage() page.IPanelPage {
	return panel.NewPanelTablePage[database.Appointment]("view", "", GetAppointmentTable()).
		Title("Appointments").
		Description("List of appointments").
		HeaderWidgets(chart.NewResolvableChartWidget[*context.WidgetContext]("joe")).
		HeaderActions(
			actions.NewActionResolvable[*context.PanelPageContext]("create").
				Label("Create Appointments").
				Icon(icons.Hammer).
				Callback(func(ctx *context.PanelPageContext) {
					ctx.HXRedirect("/appointments/create")
				}),
		).
		CanAccess(func(ctx *context.PanelPageContext) bool {
			return gate.Can(ctx, "viewall", &database.Appointment{})
		}).ContentSize(enum.PageSize6Xl)
}

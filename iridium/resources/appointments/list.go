package appointments

import (
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-demo/iridium/resources/appointments/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func listPage() panelPage.IPanelPage {
	t := GetAppointmentTable()
	return PanelTablePage("", t).
		HeaderComponents(preview.Button("appointments-list")).
		Title("Appointments").
		Description("Schedule meetings, filter by status and mark appointments completed.").
		HeaderWidgets(widgets.NewAppointmentStats()).
		HeaderActions(
			Action("create").
				Label("Create Appointment").
				Icon(icons.Plus).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/appointments/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).ContentSize(enum.PageSize12Xl)
}

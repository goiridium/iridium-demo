package appointments

import (
	"github.com/iridiumgo/iridium-demo/iridium/resources/users/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func listPage() panelPage.IPanelPage {
	t := GetAppointmentTable()
	return PanelTablePage("", t).
		Title("Appointments").
		Description("List of appointments").
		HeaderWidgets(widgets.NewUserChart()).
		HeaderActions(
			Action("create").
				Label("Create Appointments").
				Icon(icons.Hammer).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/appointments/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).ContentSize(enum.PageSize6Xl)
}

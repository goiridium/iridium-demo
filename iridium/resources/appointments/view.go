package appointments

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/resources/users/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func viewPage() panelPage.IPanelPage {
	driver := gormdriver.Get[database.Appointment]()
	f := GetAppointmentForm()
	return PanelFormRecordPage("view", f.Disabled()).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Appointment]) string {
			return fmt.Sprintf("View Appointment #%d", ctx.Model.ID)
		}).
		HeaderWidgets(
			widgets.NewUserChart(),
		).
		HeaderActions(
			RecordAction("hello", driver).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				Label("Delete").
				RequiresConfirmation().ConfirmationTitle("Delete Appointment").
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Appointment]) error {
					if err := driver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Deleted appointment!").
						Type(notification.Danger).
						Send(ctx)
					ctx.HXRedirect("/appointments")
					return nil
				}),
			RecordAction("edit", driver).
				Label("Edit").
				Icon(icons.Pencil).
				Style(config.ButtonStyleOutline).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Appointment]) error {
					ctx.HXRedirect(fmt.Sprintf("/appointments/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("report", driver).
				Label("Generate Report").
				Icon(icons.Printer).
				Style(config.ButtonStyleOutline).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Appointment]) error {
					notification.New("Report has been queued.").
						Type(notification.Info).
						Description("This is a test notification. In a real app, this would have generated a report for this appointment.").
						Send(ctx)
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.Appointment]) bool {
			return true
		}).
		ContentSize(enum.PageSize6Xl)
}

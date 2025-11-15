package appointments

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/resources/users/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func viewPage() page.IPanelPage {
	d := drivers.NewGormDriver[database.Appointment](database.DB)
	return panel.NewPanelFormRecordPage[database.Appointment]("view", "/{id}/view", GetAppointmentForm(), d).
		TitleFn(func(ctx *context.PanelPageRecordContext[database.Appointment]) string {
			return fmt.Sprintf("View Appointment #%d", ctx.Model.ID)
		}).
		DataCallback(func(ctx *context.FormSubmitContext[database.Appointment]) (url.Values, error) {
			if ctx.Model == nil {
				return url.Values{}, errors.New("model is nil")
			}
			data, err := form.ParseTypeToValues[database.Appointment](*ctx.Model)
			if err != nil {
				return url.Values{}, err
			}
			return data, nil
		}).
		HeaderWidgets(
			widgets.NewUserChart(),
		).
		HeaderActions(
			actions.NewRecordActionResolvable[database.Appointment]("hello").
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				Label("Delete").
				Callback(func(ctx *context.PanelPageRecordContext[database.Appointment]) {
					notification.NewNotification("Deleted appointment!").
						Type(notification.Danger).
						Description("This is a test notification. In a real app, this would have deleted this appointment.").
						Send(ctx.Writer)
				}),
			actions.NewRecordActionResolvable[database.Appointment]("edit").
				Label("Edit").
				Icon(icons.Pencil).
				Style(config.ButtonStyleOutline).
				Callback(func(ctx *context.PanelPageRecordContext[database.Appointment]) {
					ctx.HXRedirect(fmt.Sprintf("/appointments/%d/edit", ctx.Model.ID))
				}),
			actions.NewRecordActionResolvable[database.Appointment]("report").
				Label("Generate Report").
				Icon(icons.Printer).
				Style(config.ButtonStyleOutline).
				Callback(func(ctx *context.PanelPageRecordContext[database.Appointment]) {
					notification.NewNotification("Report has been queued.").
						Type(notification.Info).
						Description("This is a test notification. In a real app, this would have generated a report for this appointment.").
						Send(ctx.Writer)
				}),
		).
		CanAccess(func(ctx *context.PanelPageRecordContext[database.Appointment]) bool {
			//return gate.Can(ctx, "view", ctx.Model)
			return true
		}).
		ContentSize(enum.PageSize6Xl)

}

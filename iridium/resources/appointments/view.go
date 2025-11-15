package appointments

import (
	"errors"
	"net/url"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/resources/users/widgets"
	"github.com/iridiumgo/iridium/bootstrap/auth/gate"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func viewPage() page.IPanelPage {
	d := drivers.NewGormDriver[database.Appointment](database.DB)
	return panel.NewPanelFormRecordPage[database.Appointment]("view", "/{id}/view", GetAppointmentForm(), d).
		TitleFn(func(ctx *context.PanelPageRecordContext[database.Appointment]) string {
			return "View Appointment " + ctx.Model.Description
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
				LabelFn(func(ctx *context.PanelPageRecordContext[database.Appointment]) string {
					return "Action for " + ctx.Model.Description
				}).
				Callback(func(ctx *context.PanelPageRecordContext[database.Appointment]) {
				}),
		).
		CanAccess(func(ctx *context.PanelPageRecordContext[database.Appointment]) bool {
			return gate.Can(ctx, "view", ctx.Model)
		}).
		ContentSize(enum.PageSize12Xl)
}

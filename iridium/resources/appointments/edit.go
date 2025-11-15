package appointments

import (
	"errors"
	"net/url"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewEditPage() page.IPanelPage {
	d := drivers.NewGormDriver[database.Appointment](database.DB)
	return panel.NewPanelFormRecordPage[database.Appointment]("create", "/{id}/edit", GetAppointmentForm(), d).
		TitleFn(func(ctx *context.PanelPageRecordContext[database.Appointment]) string {
			return "Create User"
		}).
		ActionCallback(func(ctx *context.FormSubmitContext[database.Appointment], data url.Values) error {
			data = form.ParseFormToGorilla(data)

			model, err := form.FormValuesToType[database.Appointment](data)
			if err != nil {
				return err
			}
			err = database.DB.Create(&model).Error
			if err != nil {
				return err
			}
			notification.NewNotification("Created user!").
				Send(ctx.Writer)
			ctx.HXRedirect("/appointments")
			return nil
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
		CanAccess(func(ctx *context.PanelPageRecordContext[database.Appointment]) bool {
			//return gate.Can(ctx, "view", ctx.Model)
			return true
		}).
		ContentSize(enum.PageSize12Xl)

}

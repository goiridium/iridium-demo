package products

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
	d := drivers.NewGormDriver[database.Product](database.DB)
	return panel.NewPanelFormRecordPage[database.Product]("edit", "/{id}/edit", GetProductForm(), d).
		TitleFn(func(ctx *context.PanelPageRecordContext[database.Product]) string {
			return "View Appointment #" + ctx.Model.Name
		}).
		ActionCallback(func(ctx *context.FormSubmitContext[database.Product], data url.Values) error {
			data = form.ParseFormToGorilla(data)

			model, err := form.FormValuesToType[database.Product](data)
			if err != nil {
				return err
			}
			err = database.DB.Create(&model).Error
			if err != nil {
				return err
			}
			notification.NewNotification("Created user!").
				Send(ctx.Writer)
			ctx.HXRedirect("/products")
			return nil
		}).
		DataCallback(func(ctx *context.FormSubmitContext[database.Product]) (url.Values, error) {
			if ctx.Model == nil {
				return url.Values{}, errors.New("model is nil")
			}
			data, err := form.ParseTypeToValues[database.Product](*ctx.Model)
			if err != nil {
				return url.Values{}, err
			}
			return data, nil
		}).
		CanAccess(func(ctx *context.PanelPageRecordContext[database.Product]) bool {
			//return gate.Can(ctx, "view", ctx.Model)
			return true
		}).
		ContentSize(enum.PageSize12Xl)

}

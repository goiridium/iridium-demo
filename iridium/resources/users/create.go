package users

import (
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

func NewCreatePage() page.IPanelPage {
	d := drivers.NewGormDriver[database.User](database.DB)
	return panel.NewPanelFormRecordPage[database.User]("create", "/create", userResourceForm(), d).
		TitleFn(func(ctx *context.PanelPageRecordContext[database.User]) string {
			return "Create User"
		}).
		ActionCallback(func(ctx *context.FormSubmitContext[database.User], data url.Values) error {
			data = form.ParseFormToGorilla(data)

			model, err := form.FormValuesToType[database.User](data)
			if err != nil {
				return err
			}
			err = database.DB.Create(&model).Error
			if err != nil {
				return err
			}
			notification.NewNotification("Created user!").
				Send(ctx.Writer)
			ctx.HXRedirect("/users")
			return nil
		}).
		CanAccess(func(ctx *context.PanelPageRecordContext[database.User]) bool {
			//return gate.Can(ctx, "view", ctx.Model)
			return true
		}).
		ContentSize(enum.PageSize12Xl)

}

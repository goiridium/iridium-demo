package users

import (
	"errors"
	"net/url"

	"github.com/iridiumgo/iridium-demo/database"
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
	d := drivers.NewGormDriver[database.User](database.DB)
	return panel.NewPanelFormRecordPage[database.User]("view", "/{id}/view", userResourceForm(), d).
		Title("View User").
		DescriptionFn(func(ctx *context.PanelPageRecordContext[database.User]) string {
			return "You're viewing " + ctx.Model.Name + "'s profile."
		}).
		DataCallback(func(ctx *context.FormSubmitContext[database.User]) (url.Values, error) {
			if ctx.Model == nil {
				return url.Values{}, errors.New("model is nil")
			}
			data, err := form.ParseTypeToValues[database.User](*ctx.Model)
			if err != nil {
				return url.Values{}, err
			}
			return data, nil
		}).
		HeaderActions(
			actions.NewRecordActionResolvable[database.User]("password-reset").
				Icon(icons.Lock).
				Style(config.ButtonStyleOutline).
				LabelFn(func(ctx *context.PanelPageRecordContext[database.User]) string {
					return "Reset " + ctx.Model.Name + "'s Password"
				}).
				Callback(func(ctx *context.PanelPageRecordContext[database.User]) {
					notification.NewNotification("Password reset for " + ctx.Model.Name + " successful.").
						Type(notification.Success).
						Description("This is a test notification. In a real app, this would have sent a password reset email.").
						Send(ctx.Writer)
				}),
			actions.NewRecordActionResolvable[database.User]("delete-account").
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				LabelFn(func(ctx *context.PanelPageRecordContext[database.User]) string {
					return "Delete User"
				}).
				Callback(func(ctx *context.PanelPageRecordContext[database.User]) {
					notification.NewNotification("Deleted " + ctx.Model.Name + "'s account.").
						Type(notification.Success).
						Description("This is a test notification. In a real app, this would have deleted this user's account.").
						Send(ctx.Writer)
				}),
		).
		CanAccess(func(ctx *context.PanelPageRecordContext[database.User]) bool {
			//return gate.Can(ctx, "view", ctx.Model)
			return true
		}).
		ContentSize(enum.PageSize7Xl)
}

package users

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
	d := drivers.NewGormDriver[database.User](database.DB)
	return panel.NewPanelFormRecordPage[database.User]("view", "/{id}/view", userResourceForm(), d).
		TitleFn(func(ctx *context.PanelPageRecordContext[database.User]) string {
			return "View User " + ctx.Model.Name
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
		HeaderWidgets(
			widgets.NewUserChart(),
		).
		HeaderActions(
			actions.NewRecordActionResolvable[database.User]("hello").
				LabelFn(func(ctx *context.PanelPageRecordContext[database.User]) string {
					return "Action for " + ctx.Model.Name
				}).
				Callback(func(ctx *context.PanelPageRecordContext[database.User]) {
				}),
		).
		CanAccess(func(ctx *context.PanelPageRecordContext[database.User]) bool {
			return gate.Can(ctx, "view", ctx.Model)
		}).
		ContentSize(enum.PageSize12Xl)
}

package users

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/resources/users/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func listPage() page.IPanelPage {
	return panel.NewPanelTablePage[database.User]("view", "", UserResourceTable()).
		Title("Appointments").
		Description("List of appointments").
		HeaderWidgets(widgets.NewUserStats()).
		HeaderActions(
			actions.NewActionResolvable[*context.PanelPageContext]("create").
				Label("Create a User").
				Icon(icons.Hammer).
				Callback(func(ctx *context.PanelPageContext) {
					ctx.HXRedirect("/users/create")
				}),
		).
		CanAccess(func(ctx *context.PanelPageContext) bool {
			//return gate.Can(ctx, "viewall", &database.User{})
			return true

		}).ContentSize(enum.PageSize6Xl)
}

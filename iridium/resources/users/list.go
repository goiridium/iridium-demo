package users

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-demo/iridium/resources/users/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func listPage() panelPage.IPanelPage {
	t := UserResourceTable()
	return PanelTablePage("", t).
		HeaderComponents(preview.Button("users-list")).
		Title("Team").
		Description("Staff accounts and roles. Admins manage the team; staff can browse it.").
		HeaderWidgets(widgets.NewUserStats()).
		HeaderActions(
			Action("create").
				Label("Invite Member").
				Icon(icons.UserPlus).
				HiddenFn(func(ctx *ctxPanel.PanelPage) bool {
					return !database.IsAdminContext(ctx)
				}).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/team/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).ContentSize(enum.PageSize12Xl)
}

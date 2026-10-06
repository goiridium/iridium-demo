package users

import (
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
		Title("Users").
		Description("Manage accounts and roles. Try search, role filters and a profile picture upload.").
		HeaderWidgets(widgets.NewUserStats()).
		HeaderActions(
			Action("create").
				Label("Create User").
				Icon(icons.Plus).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/users/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).ContentSize(enum.PageSize12Xl)
}

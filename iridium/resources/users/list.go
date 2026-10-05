package users

import (
	"github.com/iridiumgo/iridium-demo/iridium/resources/users/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func listPage() panelPage.IPanelPage {
	t := UserResourceTable()
	return PanelTablePage("", t).
		Title("Users").
		Description("Your active users").
		HeaderWidgets(widgets.NewUserStats()).
		HeaderActions(
			Action("create").
				Label("Create a User").
				Icon(icons.Hammer).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/users/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).ContentSize(enum.PageSize6Xl)
}

package users

import (
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/resources/users/widgets"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
)

func listPage() pages.IPanelPage {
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
				HiddenFn(func(ctx *ctxpanel.PanelPage) (bool, error) {
					return !database.IsAdminContext(ctx), nil
				}).
				Callback(func(ctx *ctxpanel.PanelPage) error {
					ctx.Redirect("/team/create")
					return nil
				}),
		).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPage) bool {
			return true
		})).
		ContentSize(enum.PageSize12Xl)
}

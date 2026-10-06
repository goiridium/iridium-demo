package users

import (
	"fmt"
	"github.com/iridiumgo/iridium-demo/iridium/preview"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func viewPage() panelPage.IPanelPage {
	driver := gormdriver.Get[database.User]()
	f := userResourceForm()
	return PanelFormRecordPage("view", f.Disabled()).
		HeaderComponents(preview.Button("users-view")).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.User]) string {
			return "View User"
		}).
		DescriptionFn(func(ctx *ctxPanel.PanelPageRecord[database.User]) string {
			return "You're viewing " + ctx.Model.Name + "'s profile."
		}).
		HeaderActions(
			RecordAction("edit", driver).
				Label("Edit").
				Icon(icons.Pencil).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.User]) error {
					ctx.HXRedirect(fmt.Sprintf("/users/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("delete-account", driver).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				LabelFn(func(ctx *ctxPanel.PanelPageRecord[database.User]) string {
					return "Delete User"
				}).
				RequiresConfirmation().ConfirmationTitle("Delete User").
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.User]) error {
					if err := driver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Deleted " + ctx.Model.Name + "'s account.").
						Type(notification.Success).
						Send(ctx)
					ctx.HXRedirect("/users")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.User]) bool {
			return true
		}).
		ContentSize(enum.PageSize7Xl)
}

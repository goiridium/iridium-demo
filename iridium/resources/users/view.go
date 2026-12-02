package users

import (
	"fmt"
	"github.com/goiridium/iridium-demo/iridium/preview"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func viewPage() pages.IPanelPage {
	driver := gormdriver.New[database.User]()
	return PanelFormRecordPage("view", userDetails()).
		HeaderComponents(preview.Button("users-view")).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.User]) string {
			return ctx.Model.Name
		}).
		DescriptionFn(func(ctx *ctxPanel.PanelPageRecord[database.User]) string {
			return "You're viewing " + ctx.Model.Name + "'s profile."
		}).
		HeaderActions(
			RecordAction("edit", driver).
				Can(func(ctx *ctxPanel.PanelPageRecord[database.User]) bool { return database.IsAdminContext(ctx) }).
				Label("Edit").
				Icon(icons.Pencil).
				HiddenFn(func(ctx *ctxPanel.PanelPageRecord[database.User]) bool {
					return !database.IsAdminContext(ctx)
				}).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.User]) error {
					ctx.Redirect(fmt.Sprintf("/team/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("delete-account", driver).
				Can(func(ctx *ctxPanel.PanelPageRecord[database.User]) bool {
					iu, ok := ctx.User()
					return ok && database.IsAdmin(iu) && iu.GetID() != ctx.Model.ID
				}).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				LabelFn(func(ctx *ctxPanel.PanelPageRecord[database.User]) string {
					return "Delete Account"
				}).
				HiddenFn(func(ctx *ctxPanel.PanelPageRecord[database.User]) bool {
					return !database.IsAdminContext(ctx)
				}).
				RequiresConfirmation().
				ConfirmationTitle("Delete Account").
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.User]) error {
					if err := driver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Deleted " + ctx.Model.Name + "'s account.").
						Type(notification.Success).
						Send(ctx)
					ctx.Redirect("/team")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.User]) bool {
			return true
		}).
		ContentSize(enum.PageSize7Xl)
}

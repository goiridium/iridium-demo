package users

import (
	"fmt"
	"github.com/goiridium/iridium-demo/iridium/preview"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func viewPage() pages.IPanelPage {
	driver := gormdriver.New[database.User](database.DB)
	return PanelFormRecordPage("view", userDetails()).
		HeaderComponents(preview.Button("users-view")).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.User]) (string, error) {
			return ctx.Model.Name, nil
		}).
		DescriptionFn(func(ctx *ctxpanel.PanelPageRecord[database.User]) (string, error) {
			return "You're viewing " + ctx.Model.Name + "'s profile.", nil
		}).
		HeaderActions(
			RecordAction("edit", driver).
				Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.User]) bool { return database.IsAdminContext(ctx) })).
				Label("Edit").
				Icon(icons.Pencil).
				HiddenFn(func(ctx *ctxpanel.PanelPageRecord[database.User]) (bool, error) {
					return !database.IsAdminContext(ctx), nil
				}).
				Callback(func(ctx *ctxpanel.PanelPageRecord[database.User]) error {
					ctx.Redirect(fmt.Sprintf("/team/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("delete-account", driver).
				Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.User]) bool {
					iu, ok := ctx.User()
					return ok && database.IsAdmin(iu) && iu.GetID() != ctx.Model.GetID()
				})).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				LabelFn(func(ctx *ctxpanel.PanelPageRecord[database.User]) (string, error) {
					return "Delete Account", nil
				}).
				HiddenFn(func(ctx *ctxpanel.PanelPageRecord[database.User]) (bool, error) {
					return !database.IsAdminContext(ctx), nil
				}).
				RequiresConfirmation().
				ConfirmationTitle("Delete Account").
				Callback(func(ctx *ctxpanel.PanelPageRecord[database.User]) error {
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
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.User]) bool {
			return true
		})).
		ContentSize(enum.PageSize7Xl)
}

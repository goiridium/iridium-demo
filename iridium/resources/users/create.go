package users

import (
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
)

func NewCreatePage() pages.IPanelPage {
	f := userResourceForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.User]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Created user!").
			Send(ctx)
		return nil
	})
	return PanelFormPage("create", f).
		// Reached from the list page's header action, so it stays out of the sidebar.
		NavHidden().
		HeaderComponents(preview.Button("users-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Invite Member").
		Description("Admins create team accounts. Staff see this page listed as locked.").
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return database.IsAdminContext(ctx)
		}).
		ContentSize(enum.PageSize12Xl)
}

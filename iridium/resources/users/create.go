package users

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewCreatePage() panelPage.IPanelPage {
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
		NavigationHidden().
		HeaderComponents(preview.Button("users-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Invite Member").
		Description("Admins create team accounts. Staff see this page listed as locked.").
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return database.IsAdminContext(ctx)
		}).
		ContentSize(enum.PageSize12Xl)
}

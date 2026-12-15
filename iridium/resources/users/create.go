package users

import (
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewCreatePage() pages.IPanelPage {
	f := userResourceForm()
	f.Action(func(ctx *ctxform.FormSubmit[database.User]) error {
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
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPage) bool {
			return database.IsAdminContext(ctx)
		})).
		ContentSize(enum.PageSize12Xl)
}

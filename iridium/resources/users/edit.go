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

func NewEditPage() pages.IPanelPage {
	f := userResourceForm()
	f.Action(func(ctx *ctxform.FormSubmit[database.User]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Updated user!").
			Send(ctx)
		return nil
	})
	return PanelFormRecordPage("edit", f).
		HeaderComponents(preview.Button("users-edit")).
		Operation(enum.FormOperationEdit.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.User]) (string, error) {
			return "Edit " + ctx.Model.Name, nil
		}).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.User]) bool {
			return database.IsAdminContext(ctx)
		})).
		ContentSize(enum.PageSize12Xl)
}

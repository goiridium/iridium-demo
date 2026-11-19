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

func NewEditPage() pages.IPanelPage {
	f := userResourceForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.User]) error {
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
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.User]) string {
			return "Edit " + ctx.Model.Name
		}).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.User]) bool {
			return database.IsAdminContext(ctx)
		}).
		ContentSize(enum.PageSize12Xl)
}

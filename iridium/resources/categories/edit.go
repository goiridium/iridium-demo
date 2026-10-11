package categories

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewEditPage() panelPage.IPanelPage {
	f := GetCategoryForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Category]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Category updated").Type(notification.Success).Send(ctx)
		return nil
	})
	return PanelFormRecordPage("edit", f).
		HeaderComponents(preview.Button("categories-edit")).
		Operation(enum.FormOperationEdit.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Category]) string {
			return "Edit " + ctx.Model.Name
		}).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.Category]) bool {
			return true
		}).
		ContentSize(enum.PageSize6Xl)
}

package categories

import (
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewEditPage() pages.IPanelPage {
	f := GetCategoryForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Category]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Category updated").
			Type(notification.Success).
			Send(ctx)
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

package categories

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
	f := GetCategoryForm()
	f.Action(func(ctx *ctxform.FormSubmit[database.Category]) error {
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
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.Category]) (string, error) {
			return "Edit " + ctx.Model.Name, nil
		}).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.Category]) bool {
			return true
		})).
		ContentSize(enum.PageSize6Xl)
}

package products

import (
	"fmt"

	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
)

func NewEditPage() pages.IPanelPage {
	f := GetProductForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Product]) error {
		product, err := ctx.Save()
		if err != nil {
			return err
		}
		notification.New("Product updated").
			Type(notification.Success).
			Send(ctx)
		database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "catalogue", "Product "+product.Name+" updated", fmt.Sprintf("/admin/products/%d/view", product.ID))
		return nil
	})
	return PanelFormRecordPage("edit", f).
		HeaderComponents(preview.Button("products-edit")).
		Operation(enum.FormOperationEdit.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Product]) string {
			return "Edit " + ctx.Model.Name
		}).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.Product]) bool {
			return true
		}).
		ContentSize(enum.PageSize10Xl)
}

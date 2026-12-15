package products

import (
	"fmt"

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
	f := GetProductForm()
	f.Action(func(ctx *ctxform.FormSubmit[database.Product]) error {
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
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.Product]) (string, error) {
			return "Edit " + ctx.Model.Name, nil
		}).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.Product]) bool {
			return true
		})).
		ContentSize(enum.PageSize10Xl)
}

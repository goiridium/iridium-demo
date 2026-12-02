package products

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/notification"
)

// productModalForm is the full product form for a modal over the table, with
// its live margin panel, uploads and below-cost confirmation. Saving refreshes
// the table. The dedicated create and edit pages stay for direct links.
func productModalForm(verb string) *ProductForm {
	return GetProductForm().
		Action(func(ctx *ctxForm.FormSubmit[database.Product]) error {
			product, err := ctx.Save()
			if err != nil {
				return err
			}
			ctx.Trigger("refresh-table", nil)
			notification.New("Product " + verb).
				Description(product.Name).
				Success().
				Send(ctx)
			database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "catalogue", fmt.Sprintf("Product %s %s", product.Name, verb), fmt.Sprintf("/admin/products/%d/view", product.ID))
			return nil
		})
}

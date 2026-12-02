package products

import (
	"fmt"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewCreatePage() pages.IPanelPage {
	f := GetProductForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Product]) error {
		model, err := ctx.Save()
		if err != nil {
			return err
		}
		notification.New("Product created").
			Description("The new product is now in the catalogue.").
			Type(notification.Success).
			Send(ctx)
		ctx.Redirect(fmt.Sprintf("/products/%d/view", model.ID))
		return nil
	})
	return PanelFormPage("create", f).
		// Reached from the list page's header action, so it stays out of the sidebar.
		NavHidden().
		HeaderComponents(preview.Button("products-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Create Product").
		ContentSize(enum.PageSize10Xl)
}

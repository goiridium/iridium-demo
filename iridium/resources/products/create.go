package products

import (
	"fmt"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewCreatePage() panelPage.IPanelPage {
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
		ctx.HXRedirect(fmt.Sprintf("/products/%d/view", model.ID))
		return nil
	})
	return PanelFormPage("create", f).
		// Reached from the list page's header action, so it stays out of the sidebar.
		NavigationHidden().
		HeaderComponents(preview.Button("products-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Create Product").
		ContentSize(enum.PageSize10Xl)
}

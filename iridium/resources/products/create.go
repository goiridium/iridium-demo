package products

import (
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
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Created product!").
			Send(ctx)
		return nil
	})
	return PanelFormPage("create", f).
		HeaderComponents(preview.Button("products-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Create Product").
		ContentSize(enum.PageSize12Xl)
}

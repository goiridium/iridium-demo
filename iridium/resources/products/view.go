package products

import (
	"fmt"
	"github.com/iridiumgo/iridium-demo/iridium/preview"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewViewPage() panelPage.IPanelPage {
	driver := gormdriver.Get[database.Product]()
	f := GetProductForm()
	return PanelFormRecordPage("view", f.Disabled()).
		HeaderComponents(preview.Button("products-view")).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Product]) string {
			return "View " + ctx.Model.Name
		}).
		HeaderActions(
			RecordAction("delete", driver).Label("Delete Product").Icon(icons.Trash).
				RequiresConfirmation().ConfirmationTitle("Delete Product").
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Product]) error {
					if err := driver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Deleted product!").Send(ctx)
					ctx.HXRedirect("/products")
					return nil
				}),
			RecordAction("edit", driver).
				Icon(icons.Pencil).
				LabelFn(func(ctx *ctxPanel.PanelPageRecord[database.Product]) string {
					return "Edit " + ctx.Model.Name
				}).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Product]) error {
					ctx.HXRedirect(fmt.Sprintf("/products/%d/edit", ctx.Model.ID))
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.Product]) bool {
			return true
		}).
		ContentSize(enum.PageSize12Xl)
}

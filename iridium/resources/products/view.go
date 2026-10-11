package products

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
	widgetTable "github.com/iridiumgo/iridium/core/widget/table"
)

func NewViewPage() panelPage.IPanelPage {
	driver := gormdriver.Get[database.Product]()
	f := GetProductForm()
	return PanelFormRecordPage("view", f.Disabled()).
		HeaderComponents(preview.Button("products-view")).
		// Named, because the suppliers table's own routes use {id}.
		RecordParam("product").
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Product]) string {
			return ctx.Model.Name
		}).
		DescriptionFn(func(ctx *ctxPanel.PanelPageRecord[database.Product]) string {
			return "Viewing product #" + fmt.Sprint(ctx.Model.ID)
		}).
		// The other side of the supplier relationship.
		FooterWidgets(
			widgetTable.NewTableWidgetResolvable("suppliers", ProductSuppliersTable()).Label("Supplied by"),
		).
		HeaderActions(
			RecordAction("edit", driver).
				Label("Edit").
				Icon(icons.Pencil).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Product]) error {
					ctx.HXRedirect(fmt.Sprintf("/products/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("delete-product", driver).
				Can(func(ctx *ctxPanel.PanelPageRecord[database.Product]) bool { return database.IsAdminContext(ctx) }).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				Label("Delete Product").
				RequiresConfirmation().ConfirmationTitle("Delete Product").
				ConfirmationMessage("This permanently removes the product from the catalogue.").
				HiddenFn(func(ctx *ctxPanel.PanelPageRecord[database.Product]) bool {
					return !database.IsAdminContext(ctx)
				}).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Product]) error {
					var orders int64
					if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Order{}).
						Where("EXISTS (SELECT 1 FROM json_each(orders.items) AS item WHERE json_extract(item.value, '$.product_id') = ?)", ctx.Model.ID).Count(&orders).Error; err != nil {
						return err
					}
					if orders > 0 {
						notification.New("This product belongs to an order").Description("Archive it instead to preserve the order history.").Type(notification.Warning).Send(ctx)
						return nil
					}
					if err := driver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Deleted " + ctx.Model.Name).
						Type(notification.Success).
						Send(ctx)
					ctx.HXRedirect("/products")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.Product]) bool {
			return true
		}).
		ContentSize(enum.PageSize10Xl)
}

package products

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget/tablewidget"
)

func NewViewPage() pages.IPanelPage {
	driver := gormdriver.New[database.Product](database.DB)
	return PanelFormRecordPage("view", ProductDetails()).
		HeaderComponents(preview.Button("products-view")).
		// Named, because the suppliers table's own routes use {id}.
		RecordParam("product").
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.Product]) (string, error) {
			return ctx.Model.Name, nil
		}).
		DescriptionFn(func(ctx *ctxpanel.PanelPageRecord[database.Product]) (string, error) {
			return "Viewing product #" + fmt.Sprint(ctx.Model.ID), nil
		}).
		// The other side of the supplier relationship.
		FooterWidgets(
			tablewidget.New("suppliers", ProductSuppliersTable()).
				Label("Supplied by"),
		).
		HeaderActions(
			RecordAction("edit", driver).
				Label("Edit").
				Icon(icons.Pencil).
				Callback(func(ctx *ctxpanel.PanelPageRecord[database.Product]) error {
					ctx.Redirect(fmt.Sprintf("/products/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("delete-product", driver).
				Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.Product]) bool { return database.IsAdminContext(ctx) })).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				Label("Delete Product").
				RequiresConfirmation().
				ConfirmationTitle("Delete Product").
				ConfirmationMessage("This permanently removes the product from the catalogue.").
				HiddenFn(func(ctx *ctxpanel.PanelPageRecord[database.Product]) (bool, error) {
					return !database.IsAdminContext(ctx), nil
				}).
				Callback(func(ctx *ctxpanel.PanelPageRecord[database.Product]) error {
					var orders int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Order{}).
						Where("EXISTS (SELECT 1 FROM json_each(orders.items) AS item WHERE json_extract(item.value, '$.product_id') = ?)", ctx.Model.ID).
						Count(&orders).Error; err != nil {
						return err
					}
					if orders > 0 {
						notification.New("This product belongs to an order").
							Description("Archive it instead to preserve the order history.").
							Type(notification.Warning).
							Send(ctx)
						return nil
					}
					if err := driver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Deleted " + ctx.Model.Name).
						Type(notification.Success).
						Send(ctx)
					ctx.Redirect("/products")
					return nil
				}),
		).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.Product]) bool {
			return true
		})).
		ContentSize(enum.PageSize10Xl)
}

package suppliers

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/resources/deliveries"
	"github.com/goiridium/iridium-demo/iridium/resources/products"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

// The supplier page shows both of its relationships beneath the record: the
// products it is linked to (many-to-many) and its deliveries (has-many).
func NewViewPage() pages.IPanelPage {
	driver := gormdriver.New[database.Supplier](database.DB)
	return PanelFormRecordPage("view", SupplierDetails()).
		HeaderComponents(preview.Button("suppliers-view")).
		RecordParam("supplier").
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.Supplier]) (string, error) {
			return ctx.Model.Name, nil
		}).
		DescriptionFn(func(ctx *ctxpanel.PanelPageRecord[database.Supplier]) (string, error) {
			return fmt.Sprintf("%s · %d-day lead time · %s", ctx.Model.Country, ctx.Model.LeadTimeDays, ctx.Model.Email), nil
		}).
		HeaderWidgets(SupplierMetrics()).
		FooterWidgets(
			products.TableWidget("products", products.SuppliedProductsTable()).
				Label("Products supplied"),
			deliveries.TableWidget("deliveries", deliveries.SupplierDeliveriesTable()).
				Label("Deliveries"),
		).
		HeaderActions(
			RecordAction("receive", driver).
				Label("Receive stock").
				Icon(icons.PackagePlus).
				Callback(func(ctx *ctxpanel.PanelPageRecord[database.Supplier]) error {
					ctx.Redirect(fmt.Sprintf("/receive?supplier=%d", ctx.Model.ID))
					return nil
				}),
			RecordAction("edit", driver).
				Label("Edit").
				Icon(icons.Pencil).
				Callback(func(ctx *ctxpanel.PanelPageRecord[database.Supplier]) error {
					ctx.Redirect(fmt.Sprintf("/suppliers/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("delete-supplier", driver).
				Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.Supplier]) bool { return database.IsAdminContext(ctx) })).
				HiddenFn(func(ctx *ctxpanel.PanelPageRecord[database.Supplier]) (bool, error) {
					return !database.IsAdminContext(ctx), nil
				}).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				Label("Delete").
				RequiresConfirmation().
				ConfirmationTitle("Delete supplier?").
				ConfirmationMessage("Suppliers with delivery history are kept. Otherwise the supplier and its product links are removed.").
				Callback(func(ctx *ctxpanel.PanelPageRecord[database.Supplier]) error {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Delivery{}).
						Where("supplier_id = ?", ctx.Model.ID).
						Count(&count).Error; err != nil {
						return err
					}
					if count > 0 {
						notification.New("This supplier has delivery history").
							Description("Keep the supplier so its deliveries stay readable.").
							Warning().
							Send(ctx)
						return nil
					}
					if err := database.DB.Model(ctx.Model).
						Association("Products").
						Clear(); err != nil {
						return err
					}
					if err := driver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Deleted " + ctx.Model.Name).
						Success().
						Send(ctx)
					ctx.Redirect("/suppliers")
					return nil
				}),
		).
		ContentSize(enum.PageSize10Xl)
}

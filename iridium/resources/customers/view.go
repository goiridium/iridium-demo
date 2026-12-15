package customers

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/resources/orders"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewViewPage() pages.IPanelPage {
	driver := gormdriver.New[database.Customer](database.DB)
	return PanelFormRecordPage("view", CustomerDetails()).
		HeaderComponents(preview.Button("customers-view")).
		RecordParam("customer").
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.Customer]) (string, error) {
			return ctx.Model.Name, nil
		}).
		DescriptionFn(func(ctx *ctxpanel.PanelPageRecord[database.Customer]) (string, error) {
			if ctx.Model.Company != "" {
				return ctx.Model.Company + " · " + ctx.Model.Email, nil
			}
			return ctx.Model.Email, nil
		}).
		HeaderWidgets(CustomerMetrics()).
		FooterWidgets(
			orders.TableWidget("orders", orders.CustomerOrdersTable().
				ClickRecordPage(orders.NewViewPage())).
				Label("Orders"),
		).
		HeaderActions(
			RecordAction("edit", driver).
				Label("Edit").
				Icon(icons.Pencil).
				Callback(func(ctx *ctxpanel.PanelPageRecord[database.Customer]) error {
					ctx.Redirect(fmt.Sprintf("/customers/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("delete-customer", driver).
				Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.Customer]) bool { return database.IsAdminContext(ctx) })).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				Label("Delete Customer").
				RequiresConfirmation().
				ConfirmationTitle("Delete Customer").
				HiddenFn(func(ctx *ctxpanel.PanelPageRecord[database.Customer]) (bool, error) {
					return !database.IsAdminContext(ctx), nil
				}).
				Callback(func(ctx *ctxpanel.PanelPageRecord[database.Customer]) error {
					var orders int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Order{}).
						Where("customer_id = ?", ctx.Model.ID).
						Count(&orders).Error; err != nil {
						return err
					}
					if orders > 0 {
						notification.New("This customer has order history").
							Description("Keep the customer so their orders remain available.").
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
					ctx.Redirect("/customers")
					return nil
				}),
		).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.Customer]) bool {
			return true
		})).
		ContentSize(enum.PageSize8Xl)
}

package customers

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-demo/iridium/resources/orders"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewViewPage() panelPage.IPanelPage {
	driver := gormdriver.Get[database.Customer]()
	return PanelFormRecordPage("view", CustomerDetails()).
		HeaderComponents(preview.Button("customers-view")).
		RecordParam("customer").
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Customer]) string {
			return ctx.Model.Name
		}).
		DescriptionFn(func(ctx *ctxPanel.PanelPageRecord[database.Customer]) string {
			if ctx.Model.Company != "" {
				return ctx.Model.Company + " · " + ctx.Model.Email
			}
			return ctx.Model.Email
		}).
		HeaderWidgets(CustomerMetrics()).
		FooterWidgets(
			orders.TableWidget("orders", orders.CustomerOrdersTable().ClickRecordPage(orders.NewViewPage())).
				Label("Orders"),
		).
		HeaderActions(
			RecordAction("edit", driver).
				Label("Edit").
				Icon(icons.Pencil).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Customer]) error {
					ctx.HXRedirect(fmt.Sprintf("/customers/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("delete-customer", driver).
				Can(func(ctx *ctxPanel.PanelPageRecord[database.Customer]) bool { return database.IsAdminContext(ctx) }).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				Label("Delete Customer").
				RequiresConfirmation().ConfirmationTitle("Delete Customer").
				HiddenFn(func(ctx *ctxPanel.PanelPageRecord[database.Customer]) bool {
					return !database.IsAdminContext(ctx)
				}).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Customer]) error {
					var orders int64
					if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Order{}).Where("customer_id = ?", ctx.Model.ID).Count(&orders).Error; err != nil {
						return err
					}
					if orders > 0 {
						notification.New("This customer has order history").Description("Keep the customer so their orders remain available.").Type(notification.Warning).Send(ctx)
						return nil
					}
					if err := driver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Deleted " + ctx.Model.Name).Type(notification.Success).Send(ctx)
					ctx.HXRedirect("/customers")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.Customer]) bool {
			return true
		}).
		ContentSize(enum.PageSize8Xl)
}

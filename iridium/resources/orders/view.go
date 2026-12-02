package orders

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/resources/shipments"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewViewPage() *pages.PanelFormRecordPage[database.Order] {
	driver := gormdriver.New[database.Order]()

	shipmentEdit := shipments.NewShipmentEditPage()
	shipmentCreate := shipments.NewShipmentCreatePage()

	addShipment := RecordAction("add-shipment", driver).
		Label("Add Shipment").
		Icon(icons.Truck).
		Callback(func(ctx *ctxPanel.PanelPageRecord[database.Order]) error {
			url, err := shipmentCreate.URL(ctx.Request)
			if err != nil {
				return err
			}
			ctx.Redirect(url)
			return nil
		})

	return PanelFormRecordPage("view", OrderDetails()).
		HeaderComponents(preview.Button("orders-view")).
		RecordParam("order").
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Order]) string {
			return ctx.Model.OrderNumber
		}).
		DescriptionFn(func(ctx *ctxPanel.PanelPageRecord[database.Order]) string {
			return fmt.Sprintf("$%.2f CAD · placed %s", ctx.Model.Total, ctx.Model.CreatedAt.Format("2006-01-02"))
		}).
		HeaderActions(
			addShipment,
			RecordAction("edit", driver).
				Label("Edit").
				Icon(icons.Pencil).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Order]) error {
					ctx.Redirect(fmt.Sprintf("/orders/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("delete-order", driver).
				Can(func(ctx *ctxPanel.PanelPageRecord[database.Order]) bool { return database.IsAdminContext(ctx) }).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				Label("Delete Order").
				RequiresConfirmation().
				ConfirmationTitle("Delete Order").
				HiddenFn(func(ctx *ctxPanel.PanelPageRecord[database.Order]) bool {
					return !database.IsAdminContext(ctx)
				}).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Order]) error {
					var shipments int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Shipment{}).
						Where("order_id = ?", ctx.Model.ID).
						Count(&shipments).Error; err != nil {
						return err
					}
					if shipments > 0 {
						notification.New("This order has shipments").
							Description("Keep the order to preserve its fulfilment history.").
							Type(notification.Warning).
							Send(ctx)
						return nil
					}
					if err := driver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Deleted " + ctx.Model.OrderNumber).
						Type(notification.Success).
						Send(ctx)
					ctx.Redirect("/orders")
					return nil
				}),
		).
		HeaderWidgets(OrderJourney()).
		FooterWidgets(
			shipments.TableWidget("shipments", shipments.ShipmentTableForOrder().
				ClickRecordPage(shipmentEdit)).
				Label("Shipments"),
		).
		NestedPages("shipments", shipmentEdit, shipmentCreate).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.Order]) bool {
			return true
		}).
		ContentSize(enum.PageSize8Xl)
}

//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Shipment -source=./database/database.go

package shipments

import (
	"context"
	"fmt"
	"strconv"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/notification"
	badgeConfig "github.com/goiridium/iridium/core/table/column/columns/config"
	"gorm.io/gorm"
)

// ShipmentTableForOrder returns a table of the shipments for the order resolved
// from the active route. It is used as a table widget on the order page, so the
// order parameter names the ancestor route value.
func ShipmentTableForOrder() *ShipmentTable {
	return Table().
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[database.Shipment], error) {
			orderID := ctx.Request.PathValue("order")
			return shipmentDriver(orderID), nil
		}).
		PerPage(5, 10, 25).
		Columns(
			TextColumn("Carrier").
				Searchable(),
			TextColumn("TrackingNumber").
				Label("Tracking").
				ClickToCopy(),
			BadgeColumn("Status").
				VariantFn(func(ctx *ctxdriver.TableCell[database.Shipment]) (badgeConfig.BadgeVariant, error) {
					switch ctx.Value {
					case "delivered":
						return badgeConfig.BadgePrimary, nil
					case "in_transit":
						return badgeConfig.BadgeSecondary, nil
					default:
						return badgeConfig.BadgeOutline, nil
					}
				}),
			TextColumn("ShippedAt").
				Label("Shipped").
				Sortable().
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Shipment]) (string, error) {
					if ctx.Model.ShippedAt.IsZero() {
						return "—", nil
					}
					return ctx.Model.ShippedAt.Format("2006-01-02 15:04"), nil
				}),
		).
		RowActions(
			RowAction("delivered").
				Label("Mark delivered").
				Icon(icons.PackageCheck).
				HiddenFn(func(ctx *ctxtable.TableRowAction[database.Shipment]) (bool, error) {
					return ctx.Model.Status == "delivered", nil
				}).
				DriverFn(func(ctx *ctxdriver.Resolve) (driver.IDriver[database.Shipment], error) {
					return shipmentDriver(ctx.Param("order")), nil
				}).
				Callback(func(ctx *ctxtable.TableRowAction[database.Shipment]) error {
					ctx.Model.Status = "delivered"
					if _, err := shipmentDriver(ctx.Param("order")).
						Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.RefreshTable()
					notification.New("Shipment delivered").
						Type(notification.Success).
						Send(ctx)
					return nil
				}),
		)
}

// ShipmentFormForOrder resolves the shipment through a driver scoped to the
// order named in the route, so a nested edit page can only touch its own order.
func ShipmentFormForOrder() *ShipmentForm {
	return Form().
		DriverFn(func(ctx *ctxdriver.Resolve) (driver.IDriver[database.Shipment], error) {
			orderID := ctx.Request.PathValue("order")
			return shipmentDriver(orderID), nil
		}).
		Schema(
			FormCard("shipment").
				Label("Shipment").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					FormSelect("Carrier").
						ColumnSpanFixed(1).
						Label("Carrier").
						Required().
						Options([]collections.Pair[string, string]{
							{Key: "DHL", Value: "DHL"},
							{Key: "FedEx", Value: "FedEx"},
							{Key: "UPS", Value: "UPS"},
							{Key: "Canada Post", Value: "Canada Post"},
						}),
					FormInput("TrackingNumber").
						ColumnSpanFixed(1).
						Label("Tracking number").
						Required().
						MaxLength(64).
						PrefixIcon(icons.Truck),
					FormRadio("Status").
						ColumnSpanFull().
						Label("Status").
						DefaultValue("pending").
						Options([]collections.Pair[string, string]{
							{Key: "pending", Value: "Pending"},
							{Key: "in_transit", Value: "In transit"},
							{Key: "delivered", Value: "Delivered"},
						}),
					FormTime("ShippedAt").
						ColumnSpanFull().
						Label("Shipped at").
						ShowTime().
						Time24Hr(),
				),
		)
}

// shipmentDriver builds a request-scoped driver limited to one order. OrderID
// comes from the ancestor route value.
func shipmentDriver(orderID string) driver.IDriver[database.Shipment] {
	id, _ := strconv.ParseUint(orderID, 10, 32)
	return &orderShipmentDriver{GormDriver: gormdriver.NewWithDB[database.Shipment](database.DB).
		WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
			return q.Where("order_id = ?", orderID)
		}), orderID: uint(id)}
}

// The parent route owns OrderID, including when a draft is submitted again.
type orderShipmentDriver struct {
	*gormdriver.GormDriver[database.Shipment]
	orderID uint
}

func (d *orderShipmentDriver) Create(ctx context.Context, models ...*database.Shipment) ([]*database.Shipment, error) {
	if d.orderID == 0 {
		return nil, fmt.Errorf("invalid order")
	}
	for _, model := range models {
		model.OrderID = d.orderID
	}
	return d.GormDriver.Create(ctx, models...)
}

// OrderIDFromRoute parses the ancestor order route value.
func OrderIDFromRoute(ctx interface{ Param(string) string }) (uint, error) {
	raw := ctx.Param("order")
	id, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid order")
	}
	return uint(id), nil
}

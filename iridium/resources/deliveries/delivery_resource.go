//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Delivery -source=./database/database.go

package deliveries

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
	badgeConfig "github.com/iridiumgo/iridium/core/table/column/components/config"
	"gorm.io/gorm"
)

// Deliveries are created by the Receive stock page; this resource lists and
// shows them. Each belongs to a supplier.
func GetDeliveryResource() DeliveryResource {
	r := Resource("Deliveries").
		NavigationIcon(icons.Boxes).
		NavigationGroup("Inventory").
		NavigationOrder(3)
	r.Pages(
		NewListPage(),
		NewViewPage(),
	)
	return r
}

func NewListPage() panelPage.IPanelPage {
	return PanelTablePage("", GetDeliveryTable(gormdriver.Get[database.Delivery]().
		WithFilter("supplier_id", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if filter.Get() == "" {
				return query
			}
			return query.Where("supplier_id = ?", filter.Get())
		})).
		// The full history scrolls instead of paging.
		InfiniteScroll().InfiniteScrollingBottomBar().
		Filters(
			SelectFilter("supplier_id").Label("Supplier").Searchable().
				OptionsFn(func(ctx *ctxDriver.Column) []collections.Pair[string, string] {
					return database.SupplierPairs(ctx.Request.Context())
				}),
		)).
		Title("Deliveries").
		Description("Stock received from suppliers. Receive a new delivery by uploading its CSV.").
		HeaderActions(
			Action("receive").Label("Receive stock").Icon(icons.PackagePlus).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/receive")
					return nil
				}),
		).
		ContentSize(enum.PageSize12Xl)
}

func NewViewPage() panelPage.IPanelPage {
	return PanelFormRecordPage("view", GetDeliveryForm().Disabled()).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Delivery]) string {
			return "Delivery " + ctx.Model.Reference
		}).
		DescriptionFn(func(ctx *ctxPanel.PanelPageRecord[database.Delivery]) string {
			return fmt.Sprintf("%d units · $%.2f CAD · received %s by %s", ctx.Model.Units, ctx.Model.Value, ctx.Model.CreatedAt.Format("Jan 2, 15:04"), ctx.Model.ReceivedBy)
		}).
		ContentSize(enum.PageSize10Xl)
}

// GetDeliveryTable lists deliveries from any driver. Supplier.Name is a dotted
// relationship column: the GORM driver preloads Supplier for it.
func GetDeliveryTable(d ...driver.IDriver[database.Delivery]) *DeliveryTable {
	return Table(d...).PerPage([]uint{5, 10, 25}).
		ClickURLFn(func(ctx *ctxDriver.TableRow[database.Delivery]) string {
			return fmt.Sprintf("/admin/deliveries/%d/view", ctx.Model.ID)
		}).
		EmptyMessage("No deliveries yet.").
		Columns(
			TextColumn("Reference").Searchable().Sortable(),
			TextColumn("Supplier.Name").Label("Supplier"),
			TextColumn("Units").Sortable(),
			TextColumn("Value").Label("Value (CAD)").Sortable().
				StateFn(func(_ string, ctx *ctxDriver.TableCell[database.Delivery]) string {
					return fmt.Sprintf("$%.2f", ctx.Model.Value)
				}),
			BadgeColumn("Skipped").Label("Lines skipped").
				StateFn(func(_ string, ctx *ctxDriver.TableCell[database.Delivery]) string {
					if ctx.Model.Skipped == 0 {
						return "None"
					}
					return fmt.Sprint(ctx.Model.Skipped)
				}).
				VariantFn(func(ctx *ctxDriver.TableCell[database.Delivery]) badgeConfig.BadgeVariant {
					if ctx.Model.Skipped > 0 {
						return badgeConfig.BadgeDestructive
					}
					return badgeConfig.BadgeSecondary
				}),
			TextColumn("ReceivedBy").Label("Received by"),
			TextColumn("CreatedAt").Label("Received").Sortable().
				StateFn(func(_ string, ctx *ctxDriver.TableCell[database.Delivery]) string {
					return ctx.Model.CreatedAt.Format("Jan 2, 15:04")
				}),
		)
}

// RecentDeliveriesTable is the newest-first history under the receiving form.
func RecentDeliveriesTable() *DeliveryTable {
	return GetDeliveryTable(gormdriver.NewGormDriver[database.Delivery](database.DB).
		WithGlobalQuery(func(q *gorm.DB) *gorm.DB { return q.Order("created_at DESC, id DESC") }))
}

// SupplierDeliveriesTable is the has-many side of a supplier: its deliveries,
// scoped by the supplier in the route.
func SupplierDeliveriesTable() *DeliveryTable {
	return GetDeliveryTable().
		DriverFn(func(ctx *ctxDriver.TableResolve) (driver.IDriver[database.Delivery], error) {
			supplierID := ctx.Param("supplier")
			return gormdriver.NewGormDriver[database.Delivery](database.DB).
				WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
					return q.Where("supplier_id = ?", supplierID).Order("created_at DESC")
				}), nil
		})
}

func GetDeliveryForm() *DeliveryForm {
	return Form(gormdriver.Get[database.Delivery]()).
		Schema(
			FormCard("delivery").Label("Delivery").SchemaColumns(map[string]int{"xs": 1, "md": 3}).
				Schema(
					FormInput("Reference").ColumnSpanFixed(1),
					FormSelect("SupplierID").Label("Supplier").ColumnSpanFixed(1).
						OptionsFn(func(ctx *ctxForm.Field[database.Delivery]) []collections.Pair[string, string] {
							return database.SupplierPairs(ctx.Request.Context())
						}),
					FormInput("FileName").Label("Uploaded file").ColumnSpanFixed(1),
					FormTextArea("Notes").ColumnSpanFull(),
				),
			FormCard("lines").Label("Received lines").
				Schema(
					FormRepeater("Lines").Label("").SchemaColumns(map[string]int{"xs": 1, "sm": 2, "lg": 4}).
						Schema(
							FormInput("SKU").ColumnSpanFixed(1),
							FormInput("Name").Label("Product").ColumnSpanFixed(1),
							FormInput("Quantity").Label("Qty").Number().ColumnSpanFixed(1),
							FormInput("UnitCost").Label("Unit cost (CAD)").Float().ModeDecimal().ColumnSpanFixed(1),
						),
				),
		)
}

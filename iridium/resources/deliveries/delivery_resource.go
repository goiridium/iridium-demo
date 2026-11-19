//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Delivery -source=./database/database.go

package deliveries

import (
	"fmt"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/page/pages"
	badgeConfig "github.com/goiridium/iridium/core/table/column/columns/config"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"gorm.io/gorm"
)

// Deliveries are created by the Receive stock page; this resource lists and
// shows them. Each belongs to a supplier.
func GetDeliveryResource() DeliveryResource {
	r := Resource("Deliveries").
		NavIcon(icons.Boxes).
		NavGroup("Inventory").
		NavOrder(3)
	r.Pages(
		NewListPage(),
		NewViewPage(),
	)
	return r
}

func NewListPage() pages.IPanelPage {
	return PanelTablePage("", GetDeliveryTable(gormdriver.New[database.Delivery]().
		WithFilter("supplier_id", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if filter.Get() == "" {
				return query
			}
			return query.Where("supplier_id = ?", filter.Get())
		})).
		// The full history scrolls instead of paging.
		InfiniteScroll().
		InfiniteScrollingBottomBar().
		Filters(
			SelectFilter("supplier_id").
				Label("Supplier").
				Searchable().
				OptionsFn(func(ctx *ctxDriver.Column) []collections.Pair[string, string] {
					return database.SupplierPairs(ctx.Request.Context())
				}),
		)).
		Title("Deliveries").
		Description("Stock received from suppliers. Receive a new delivery by uploading its CSV.").
		HeaderActions(
			Action("receive").
				Label("Receive stock").
				Icon(icons.PackagePlus).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.Redirect("/receive")
					return nil
				}),
		).
		ContentSize(enum.PageSize12Xl)
}

func NewViewPage() pages.IPanelPage {
	return PanelFormRecordPage("view", DeliveryDetails()).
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
	return Table(d...).
		PerPage(5, 10, 25).
		ClickURLFn(func(ctx *ctxDriver.TableRow[database.Delivery]) string {
			return fmt.Sprintf("/admin/deliveries/%d/view", ctx.Model.ID)
		}).
		EmptyMessage("No deliveries yet.").
		Columns(
			TextColumn("Reference").
				Searchable().
				Sortable(),
			TextColumn("Supplier.Name").
				Label("Supplier"),
			TextColumn("Units").
				Sortable(),
			TextColumn("Value").
				Label("Value (CAD)").
				Sortable().
				StateFn(func(_ string, ctx *ctxDriver.TableCell[database.Delivery]) string {
					return fmt.Sprintf("$%.2f", ctx.Model.Value)
				}),
			BadgeColumn("Skipped").
				Label("Lines skipped").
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
			TextColumn("ReceivedBy").
				Label("Received by"),
			TextColumn("CreatedAt").
				Label("Received").
				Sortable().
				StateFn(func(_ string, ctx *ctxDriver.TableCell[database.Delivery]) string {
					return ctx.Model.CreatedAt.Format("Jan 2, 15:04")
				}),
		)
}

// RecentDeliveriesTable is the newest-first history under the receiving form.
func RecentDeliveriesTable() *DeliveryTable {
	return GetDeliveryTable(gormdriver.NewWithDB[database.Delivery](database.DB).
		WithGlobalQuery(func(q *gorm.DB) *gorm.DB { return q.Order("created_at DESC, id DESC") }))
}

// SupplierDeliveriesTable is the has-many side of a supplier: its deliveries,
// scoped by the supplier in the route.
func SupplierDeliveriesTable() *DeliveryTable {
	return GetDeliveryTable().
		DriverFn(func(ctx *ctxDriver.TableResolve) (driver.IDriver[database.Delivery], error) {
			supplierID := ctx.Param("supplier")
			return gormdriver.NewWithDB[database.Delivery](database.DB).
				WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
					return q.Where("supplier_id = ?", supplierID).
						Order("created_at DESC")
				}), nil
		})
}

// DeliveryDetails is a delivery's read-only record: display fields, with the
// supplier through a dotted name and the received lines in a display
// repeater. A delivery is history, so it has no edit page.
func DeliveryDetails() *DeliveryForm {
	return Form(gormdriver.New[database.Delivery]()).
		Schema(
			FormCard("delivery").
				Label("Delivery").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2, "lg": 4}).
				Schema(
					DisplayText("Reference").
						Copyable(),
					DisplayText("Supplier.Name").
						Label("Supplier").
						URLFn(func(_ string, ctx *ctxForm.Field[database.Delivery]) string {
							d, err := ctx.Record()
							if err != nil || d == nil {
								return ""
							}
							return fmt.Sprintf("/admin/suppliers/%d/view", d.SupplierID)
						}),
					DisplayText("ReceivedBy").
						Label("Received by"),
					DisplayText("CreatedAt").
						Label("Received").
						DateTime("2 Jan 2006, 15:04"),
					DisplayText("Units").
						Label("Units received").
						Numeric(),
					DisplayText("Value").
						Money("CAD"),
					DisplayBadge("Skipped").
						Label("Lines skipped").
						FormatFn(func(value string, _ *ctxForm.Field[database.Delivery]) string {
							if value == "0" {
								return "None"
							}
							return value
						}).
						VariantFn(func(value string, _ *ctxForm.Field[database.Delivery]) display.BadgeVariant {
							if value != "0" {
								return display.BadgeDestructive
							}
							return display.BadgeSecondary
						}),
					DisplayText("FileName").
						Label("Delivery note").
						Placeholder("Entered by hand"),
					DisplayText("Notes").
						ColumnSpanFull().
						Placeholder("No notes."),
				),
			FormCard("lines").
				Label("Received lines").
				Schema(
					DisplayRepeater("Lines").
						Label("").
						SchemaColumns(map[string]int{"xs": 2, "lg": 4}).
						Schema(
							DisplayText("SKU").
								Copyable(),
							DisplayText("Name").
								Label("Product"),
							DisplayText("Quantity").
								Label("Qty").
								Numeric(),
							DisplayText("UnitCost").
								Label("Unit cost").
								Money("CAD"),
						),
				),
		)
}

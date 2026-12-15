//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Delivery -source=./database/database.go

package deliveries

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/page/pages"
	badgeConfig "github.com/goiridium/iridium/core/table/column/columns/config"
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
	return PanelTablePage("", GetDeliveryTable(gormdriver.New[database.Delivery](database.DB).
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
				OptionsFn(func(ctx *ctxdriver.Column) ([]collections.Pair[string, string], error) {
					return database.SupplierPairs(ctx.Request.Context()), nil
				}),
		)).
		Title("Deliveries").
		Description("Stock received from suppliers. Receive a new delivery by uploading its CSV.").
		HeaderActions(
			Action("receive").
				Label("Receive stock").
				Icon(icons.PackagePlus).
				Callback(func(ctx *ctxpanel.PanelPage) error {
					ctx.Redirect("/receive")
					return nil
				}),
		).
		ContentSize(enum.PageSize12Xl)
}

func NewViewPage() pages.IPanelPage {
	return PanelFormRecordPage("view", DeliveryDetails()).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.Delivery]) (string, error) {
			return "Delivery " + ctx.Model.Reference, nil
		}).
		DescriptionFn(func(ctx *ctxpanel.PanelPageRecord[database.Delivery]) (string, error) {
			return fmt.Sprintf("%d units · $%.2f CAD · received %s by %s", ctx.Model.Units, ctx.Model.Value, ctx.Model.CreatedAt.Format("Jan 2, 15:04"), ctx.Model.ReceivedBy), nil
		}).
		ContentSize(enum.PageSize10Xl)
}

// GetDeliveryTable lists deliveries from any driver. Supplier.Name is a dotted
// relationship column: the GORM driver preloads Supplier for it.
func GetDeliveryTable(d ...driver.IDriver[database.Delivery]) *DeliveryTable {
	return Table(d...).
		PerPage(5, 10, 25).
		ClickURLFn(func(ctx *ctxdriver.TableRow[database.Delivery]) (string, error) {
			return fmt.Sprintf("/admin/deliveries/%d/view", ctx.Model.ID), nil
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
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Delivery]) (string, error) {
					return fmt.Sprintf("$%.2f", ctx.Model.Value), nil
				}),
			BadgeColumn("Skipped").
				Label("Lines skipped").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Delivery]) (string, error) {
					if ctx.Model.Skipped == 0 {
						return "None", nil
					}
					return fmt.Sprint(ctx.Model.Skipped), nil
				}).
				VariantFn(func(ctx *ctxdriver.TableCell[database.Delivery]) (badgeConfig.BadgeVariant, error) {
					if ctx.Model.Skipped > 0 {
						return badgeConfig.BadgeDestructive, nil
					}
					return badgeConfig.BadgeSecondary, nil
				}),
			TextColumn("ReceivedBy").
				Label("Received by"),
			TextColumn("CreatedAt").
				Label("Received").
				Sortable().
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Delivery]) (string, error) {
					return ctx.Model.CreatedAt.Format("Jan 2, 15:04"), nil
				}),
		)
}

// RecentDeliveriesTable is the newest-first history under the receiving form.
func RecentDeliveriesTable() *DeliveryTable {
	return GetDeliveryTable(gormdriver.New[database.Delivery](database.DB).
		WithGlobalQuery(func(q *gorm.DB) *gorm.DB { return q.Order("created_at DESC, id DESC") }))
}

// SupplierDeliveriesTable is the has-many side of a supplier: its deliveries,
// scoped by the supplier in the route.
func SupplierDeliveriesTable() *DeliveryTable {
	return GetDeliveryTable().
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[database.Delivery], error) {
			supplierID := ctx.Param("supplier")
			return gormdriver.New[database.Delivery](database.DB).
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
	return Form(gormdriver.New[database.Delivery](database.DB)).
		Schema(
			FormCard("delivery").
				Label("Delivery").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2, "lg": 4}).
				Schema(
					DisplayText("Reference").
						Copyable(),
					DisplayText("Supplier.Name").
						Label("Supplier").
						URLFn(func(_ string, ctx *ctxform.Field[database.Delivery]) (string, error) {
							d, err := ctx.Record()
							if err != nil || d == nil {
								return "", nil
							}
							return fmt.Sprintf("/admin/suppliers/%d/view", d.SupplierID), nil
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
						FormatFn(func(value string, _ *ctxform.Field[database.Delivery]) (string, error) {
							if value == "0" {
								return "None", nil
							}
							return value, nil
						}).
						VariantFn(func(value string, _ *ctxform.Field[database.Delivery]) (display.BadgeVariant, error) {
							if value != "0" {
								return display.BadgeDestructive, nil
							}
							return display.BadgeSecondary, nil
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

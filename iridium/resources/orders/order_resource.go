//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Order -source=./database/database.go

package orders

import (
	"context"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/google/uuid"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/notify"
	"github.com/iridiumgo/iridium-demo/iridium/tablesettings"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
	"github.com/iridiumgo/iridium/core/notification"
	badgeConfig "github.com/iridiumgo/iridium/core/table/column/components/config"
	"gorm.io/gorm"
)

// AdvanceOrderStatus moves an order one step through its lifecycle.
func AdvanceOrderStatus(status string) string {
	switch status {
	case "pending":
		return "processing"
	case "processing":
		return "shipped"
	case "shipped":
		return "completed"
	default:
		return status
	}
}

func GetOrderResource() OrderResource {
	r := Resource("Orders").
		NavigationIcon(icons.ShoppingCart).
		NavigationGroup("Store").
		NavigationOrder(4)
	r.Pages(
		NewListPage(),
		NewViewPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func GetOrderTable() *OrderTable {
	tableDriver := gormdriver.Get[database.Order]().
		WithFilter("status", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			switch filter.Get() {
			case "pending", "processing", "shipped", "completed", "cancelled":
				return query.Where("status = ?", filter.Get())
			default:
				return query
			}
		}).
		WithFilter("customer_id", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if filter.Get() == "" {
				return query
			}
			return query.Where("customer_id = ?", filter.Get())
		}).
		WithFilter("priority", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if filter.Get() != "true" {
				return query
			}
			return query.Where("priority = ?", true)
		}).
		WithFilter("placed_after", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if filter.Get() == "" {
				return query
			}
			return query.Where("created_at >= ?", filter.Get())
		})
	// Live by default: the fulfilment floor and other users change orders, and
	// every change pushes a refresh to tables whose FEID starts with "orders".
	// Each user's table settings choose live updates, scrolling and the rest.
	t := Table(tableDriver).FEID(notify.OrdersFEID+"-list").
		PerPage([]uint{10, 25, 50}).
		ClickURLFn(func(ctx *ctxDriver.TableRow[database.Order]) string {
			return fmt.Sprintf("/admin/orders/%d/view", ctx.Model.ID)
		}).
		Columns(
			TextColumn("OrderNumber").Label("Order").Searchable().Sortable(),
			TextColumn("CustomerID").Label("Customer").Sortable().
				ExcludeFn(OrderTableSettings.Hidden("CustomerID")).
				StateFn(func(value string, ctx *ctxDriver.TableCell[database.Order]) string {
					return database.CustomerName(ctx.Request.Context(), ctx.Model.CustomerID)
				}),
			BadgeColumn("Status").
				VariantFn(func(ctx *ctxDriver.TableCell[database.Order]) badgeConfig.BadgeVariant {
					switch ctx.Value {
					case "completed":
						return badgeConfig.BadgePrimary
					case "cancelled":
						return badgeConfig.BadgeDestructive
					case "shipped":
						return badgeConfig.BadgeSecondary
					default:
						return badgeConfig.BadgeDefault
					}
				}),
			TextColumn("Total").Label("Total (CAD)").Sortable().
				ExcludeFn(OrderTableSettings.Hidden("Total")).
				StateFn(func(value string, ctx *ctxDriver.TableCell[database.Order]) string {
					return fmt.Sprintf("$%.2f", ctx.Model.Total)
				}),
			IconColumn("Priority").Label("").
				ExcludeFn(OrderTableSettings.Hidden("Priority")).
				IconFn(func(ctx *ctxDriver.TableCell[database.Order]) *icon.Icon {
					if ctx.Model.Priority {
						return icons.CircleAlert
					}
					return nil
				}).
				CellTooltipFn(func(ctx *ctxDriver.TableCell[database.Order]) string {
					if ctx.Model.Priority {
						return "Priority order"
					}
					return ""
				}),
			TextColumn("CreatedAt").Label("Placed").Sortable().
				ExcludeFn(OrderTableSettings.Hidden("CreatedAt")).
				StateFn(func(value string, ctx *ctxDriver.TableCell[database.Order]) string {
					return ctx.Model.CreatedAt.Format("2006-01-02")
				}),
		).
		Filters(
			TabFilter("status").AboveTable().Tabs([]collections.Pair[string, string]{
				{Key: "pending", Value: "Pending"},
				{Key: "processing", Value: "Processing"},
				{Key: "shipped", Value: "Shipped"},
				{Key: "completed", Value: "Completed"},
				{Key: "cancelled", Value: "Cancelled"},
			}),
			SelectFilter("customer_id").Label("Customer").Searchable().
				OptionsFn(func(ctx *ctxDriver.Column) []collections.Pair[string, string] {
					return database.CustomerPairs(ctx.Request.Context())
				}),
			SwitchFilter("priority").Label("Priority only"),
			TimeFilter("placed_after").Label("Placed after"),
		).
		RowActions(
			RowAction("advance").Label("").Tooltip("Advance status").Ghost().Attributes(templ.Attributes{"aria-label": "Advance status"}).Icon(icons.ArrowRight).
				HiddenFn(func(ctx *ctxTable.TableRowAction[database.Order]) bool {
					return ctx.Model.Status == "completed" || ctx.Model.Status == "cancelled"
				}).
				Callback(func(ctx *ctxTable.TableRowAction[database.Order]) error {
					next := AdvanceOrderStatus(ctx.Model.Status)
					ctx.Model.Status = next
					if _, err := gormdriver.Get[database.Order]().Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.AppendHXTrigger("refresh-table", nil)
					notification.New(ctx.Model.OrderNumber + " is now " + next).
						Type(notification.Success).
						Actions(notification.Invoke(notify.ViewOrder, ctx.Model.ID)).
						Send(ctx)
					orderChanged(ctx, next)
					return nil
				}),
			RowAction("mark-processing").Label("").Tooltip("Mark processing").Ghost().Attributes(templ.Attributes{"aria-label": "Mark processing"}).Icon(icons.RefreshCw).
				HiddenFn(func(ctx *ctxTable.TableRowAction[database.Order]) bool {
					return ctx.Model.Status != "pending"
				}).
				Callback(func(ctx *ctxTable.TableRowAction[database.Order]) error {
					ctx.Model.Status = "processing"
					if _, err := gormdriver.Get[database.Order]().Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.AppendHXTrigger("refresh-table", nil)
					notification.New(ctx.Model.OrderNumber + " moved to processing").
						Description("A bench on the fulfilment floor will pick it up. You'll be notified when it ships.").
						Type(notification.Info).
						Actions(notification.Invoke(notify.ViewOrder, ctx.Model.ID)).
						Send(ctx)
					orderChanged(ctx, "processing")
					return nil
				}),
			RowAction("edit").Label("").Tooltip("Edit").Ghost().Attributes(templ.Attributes{"aria-label": "Edit"}).Icon(icons.Pencil).
				Callback(func(ctx *ctxTable.TableRowAction[database.Order]) error {
					ctx.HXRedirect(fmt.Sprintf("/orders/%d/edit", ctx.Model.ID))
					return nil
				}),
		).
		BulkActions(
			BulkAction("advance-selected").Label("Advance selected").Icon(icons.ArrowRight).
				Callback(func(ctx *ctxTable.TableBulkAction[database.Order]) error {
					var count int
					for _, model := range ctx.Models {
						next := AdvanceOrderStatus(model.Status)
						if next != model.Status {
							model.Status = next
							if _, err := gormdriver.Get[database.Order]().Update(ctx.Request.Context(), &model); err != nil {
								return err
							}
							count++
						}
					}
					notification.New(fmt.Sprintf("Advanced %d orders", count)).Type(notification.Success).Send(ctx)
					ctx.AppendHXTrigger("refresh-table", nil)
					notify.OrdersChanged()
					return nil
				}),
			BulkAction("cancel-selected").Label("Cancel selected").Icon(icons.X).
				Can(func(ctx *ctxTable.TableBulkAction[database.Order]) bool { return database.IsAdminContext(ctx) }).
				RequiresConfirmation().ConfirmationTitle("Cancel selected orders?").
				ConfirmationMessage("Completed orders are kept. Other selected orders will be cancelled.").
				HiddenFn(func(ctx *ctxTable.Table[database.Order]) bool {
					return !database.IsAdminContext(ctx)
				}).
				Callback(func(ctx *ctxTable.TableBulkAction[database.Order]) error {
					var count int
					for _, model := range ctx.Models {
						if model.Status != "completed" && model.Status != "cancelled" {
							model.Status = "cancelled"
							if _, err := gormdriver.Get[database.Order]().Update(ctx.Request.Context(), &model); err != nil {
								return err
							}
							count++
						}
					}
					notification.New(fmt.Sprintf("Cancelled %d orders", count)).Type(notification.Warning).Send(ctx)
					ctx.AppendHXTrigger("refresh-table", nil)
					notify.OrdersChanged()
					return nil
				}),
		).
		RowBackgroundColorFn(func(ctx *ctxTable.TableRowAction[database.Order]) string {
			if !OrderTableSettings.For(ctx).RowColours {
				return ""
			}
			return statusTints[ctx.Model.Status]
		}).
		GroupedActions(orderMenu())
	return tablesettings.Apply(OrderTableSettings, t)
}

// OrderTableSettings are the order table's per-user settings and defaults.
var OrderTableSettings = tablesettings.Table{
	Key:   "orders",
	Title: "Order table",
	Defaults: database.TablePreferences{
		Density: "comfortable", Pagination: "full", Live: true, RowColours: true,
		Reorderable: true, MultiSort: true, SortLabels: true, RightClick: true,
	},
	OptionalColumns: []collections.Pair[string, string]{
		{Key: "CustomerID", Value: "Customer"},
		{Key: "Total", Value: "Total"},
		{Key: "Priority", Value: "Priority flag"},
		{Key: "CreatedAt", Value: "Placed"},
	},
}

// statusTints colour a row by its order's status, mixed with transparency so
// every theme and both modes keep readable text.
var statusTints = map[string]string{
	"pending":    "color-mix(in oklab, #f59e0b 12%, transparent)",
	"processing": "color-mix(in oklab, #3b82f6 12%, transparent)",
	"shipped":    "color-mix(in oklab, #14b8a6 12%, transparent)",
	"completed":  "color-mix(in oklab, #22c55e 10%, transparent)",
	"cancelled":  "color-mix(in oklab, #64748b 14%, transparent)",
}

// orderMenu is each row's grouped actions: a menu the table settings can move
// beside the checkboxes or open with a right click.
func orderMenu() *TableGroupedActions {
	return GroupedActions().MenuTitle("Order").ShowGroupNames().MenuActions(
		MenuAction("open").Label("Open order").Icon(icons.Eye).GroupName("Go to").
			Callback(func(ctx *ctxTable.TableRowAction[database.Order]) error {
				ctx.HXRedirect(fmt.Sprintf("/orders/%d/view", ctx.Model.ID))
				return nil
			}),
		MenuAction("open-customer").Label("Open customer").Icon(icons.Contact).GroupName("Go to").
			Callback(func(ctx *ctxTable.TableRowAction[database.Order]) error {
				ctx.HXRedirect(fmt.Sprintf("/customers/%d/view", ctx.Model.CustomerID))
				return nil
			}),
		MenuAction("release").Label("Release to the floor").Icon(icons.PackageOpen).GroupName("Fulfilment").
			HiddenFn(func(ctx *ctxTable.TableRowAction[database.Order]) bool { return ctx.Model.Status != "pending" }).
			Callback(func(ctx *ctxTable.TableRowAction[database.Order]) error {
				ctx.Model.Status = "processing"
				if _, err := gormdriver.Get[database.Order]().Update(ctx.Request.Context(), ctx.Model); err != nil {
					return err
				}
				ctx.RefreshTable()
				notification.New(ctx.Model.OrderNumber + " released to the floor").Description("You'll be notified when it ships.").Info().Send(ctx)
				orderChanged(ctx, "processing")
				return nil
			}),
		MenuAction("priority").Icon(icons.CircleAlert).GroupName("Fulfilment").
			LabelFn(func(ctx *ctxTable.TableRowAction[database.Order]) string {
				if ctx.Model.Priority {
					return "Remove priority"
				}
				return "Mark as priority"
			}).
			Callback(func(ctx *ctxTable.TableRowAction[database.Order]) error {
				ctx.Model.Priority = !ctx.Model.Priority
				if _, err := gormdriver.Get[database.Order]().Update(ctx.Request.Context(), ctx.Model); err != nil {
					return err
				}
				ctx.RefreshTable()
				notify.OrdersChanged()
				return nil
			}),
		MenuAction("cancel").Label("Cancel order").Icon(icons.X).GroupName("Fulfilment").Destructive().
			Can(func(ctx *ctxTable.TableRowAction[database.Order]) bool { return database.IsAdminContext(ctx) }).
			HiddenFn(func(ctx *ctxTable.TableRowAction[database.Order]) bool {
				return !database.IsAdminContext(ctx) || ctx.Model.Status == "completed" || ctx.Model.Status == "cancelled"
			}).
			RequiresConfirmation().ConfirmationTitle("Cancel this order?").
			ConfirmationMessage("The order stays in the history with a cancelled status.").
			Callback(func(ctx *ctxTable.TableRowAction[database.Order]) error {
				ctx.Model.Status = "cancelled"
				if _, err := gormdriver.Get[database.Order]().Update(ctx.Request.Context(), ctx.Model); err != nil {
					return err
				}
				ctx.RefreshTable()
				notification.New(ctx.Model.OrderNumber + " cancelled").Warning().Send(ctx)
				orderChanged(ctx, "cancelled")
				return nil
			}),
	)
}

// CustomerOrdersTable is the orders table widget on a customer page, scoped to
// that customer through the active route.
func CustomerOrdersTable() *OrderTable {
	return Table().
		DriverFn(func(ctx *ctxDriver.TableResolve) (driver.IDriver[database.Order], error) {
			customerID := ctx.Request.PathValue("customer")
			return gormdriver.NewGormDriver[database.Order](database.DB).
				WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
					return q.Where("customer_id = ?", customerID)
				}), nil
		}).
		PerPage([]uint{5, 10}).
		Columns(
			TextColumn("OrderNumber").Label("Order"),
			BadgeColumn("Status").
				VariantFn(func(ctx *ctxDriver.TableCell[database.Order]) badgeConfig.BadgeVariant {
					switch ctx.Value {
					case "completed":
						return badgeConfig.BadgePrimary
					case "cancelled":
						return badgeConfig.BadgeDestructive
					case "shipped":
						return badgeConfig.BadgeSecondary
					default:
						return badgeConfig.BadgeDefault
					}
				}),
			TextColumn("Total").Label("Total (CAD)").
				StateFn(func(value string, ctx *ctxDriver.TableCell[database.Order]) string {
					return fmt.Sprintf("$%.2f", ctx.Model.Total)
				}),
			TextColumn("CreatedAt").Label("Placed").
				StateFn(func(value string, ctx *ctxDriver.TableCell[database.Order]) string {
					return ctx.Model.CreatedAt.Format("2006-01-02")
				}),
		)
}

// RecentOrdersTable is the compact table widget on the dashboard.
func RecentOrdersTable() *OrderTable {
	return Table(gormdriver.NewGormDriver[database.Order](database.DB).WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Order("created_at DESC, id DESC")
	})).
		FEID(notify.OrdersFEID+"-recent").Live().
		ClickURLFn(func(ctx *ctxDriver.TableRow[database.Order]) string {
			return fmt.Sprintf("/admin/orders/%d/view", ctx.Model.ID)
		}).
		PerPage([]uint{5, 10}).
		Columns(
			TextColumn("OrderNumber").Label("Order"),
			TextColumn("CustomerID").Label("Customer").
				StateFn(func(value string, ctx *ctxDriver.TableCell[database.Order]) string {
					return database.CustomerName(ctx.Request.Context(), ctx.Model.CustomerID)
				}),
			BadgeColumn("Status").
				VariantFn(func(ctx *ctxDriver.TableCell[database.Order]) badgeConfig.BadgeVariant {
					switch ctx.Value {
					case "completed":
						return badgeConfig.BadgePrimary
					case "cancelled":
						return badgeConfig.BadgeDestructive
					case "shipped":
						return badgeConfig.BadgeSecondary
					default:
						return badgeConfig.BadgeDefault
					}
				}),
			TextColumn("Total").Label("Total (CAD)").
				StateFn(func(value string, ctx *ctxDriver.TableCell[database.Order]) string {
					return fmt.Sprintf("$%.2f", ctx.Model.Total)
				}),
		)
}

// GetOrderForm is the multi-step checkout wizard: customer, line items, then
// fulfilment. The wizard package is used directly because the alias generator
// does not expose a FormWizard helper yet.
func GetOrderForm() *OrderForm {
	driver := gormdriver.Get[database.Order]()
	return Form(driver).
		// The floor ships orders on its own; an open edit form hears about it.
		FEID("order-form").WarnOnRecordChange().
		HideFooter().
		SchemaColumnsFixed(1).
		Schema(
			wizard.NewWizardResolvable[database.Order]("checkout").
				SubmitLabelFn(func(ctx *ctxForm.Field[database.Order]) string {
					if ctx.GetRecordID() != "" {
						return "Save order"
					}
					return "Place order"
				}).
				Schema(
					wizard.NewWizardStepResolvable[database.Order]("customer").
						Label("Customer").
						Icon(icons.Contact).
						Description("Who is placing the order?").
						SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
						Schema(
							FormSelect("CustomerID").
								ColumnSpanFixed(1).
								Label("Customer").
								Required().
								Searchable().
								Live().
								PrefixIcon(icons.Contact).
								OptionLabelFromValue(customerLabelFromValue).
								SearchResultsUsing(searchCustomers),
							FormInput("OrderNumber").
								ColumnSpanFixed(1).
								Label("Order number").
								DefaultValueFn(func(ctx *ctxForm.Field[database.Order]) string {
									return "NW-" + time.Now().Format("060102") + "-" + strings.ToUpper(uuid.NewString()[:8])
								}).
								Required().MaxLength(32).
								Live().DebounceMs(150).
								PrefixIcon(icons.Hash),
							FormRadio("Status").
								ColumnSpanFull().
								Label("Status").
								DefaultValue("pending").
								Options([]collections.Pair[string, string]{
									{Key: "pending", Value: "Pending"},
									{Key: "processing", Value: "Processing"},
									{Key: "shipped", Value: "Shipped"},
									{Key: "completed", Value: "Completed"},
									{Key: "cancelled", Value: "Cancelled"},
								}),
						),
					wizard.NewWizardStepResolvable[database.Order]("items").
						Label("Line items").
						Icon(icons.ShoppingCart).
						Description("Add the products and quantities. The total is derived from these lines.").
						Schema(
							FormRepeater("Items").
								Label("Line items").
								Deletable().Duplicable().Reorderable().Collapsible().
								MinCount(1).
								SchemaColumns(map[string]int{"xs": 1, "sm": 2, "lg": 4}).
								Schema(
									FormSelect("ProductID").
										ColumnSpanFixed(2).
										Label("Product").
										Required().
										Searchable().
										OptionLabelFromValue(productLabelFromValue).
										SearchResultsUsing(searchProducts).
										Live().AfterStateUpdated(func(state string, ctx *ctxForm.Field[database.Order]) (string, error) {
										if state == "" {
											return state, nil
										}
										var product database.Product
										if err := database.DB.WithContext(ctx.Request.Context()).First(&product, parseID(state)).Error; err != nil {
											return state, err
										}
										return state, ctx.Set("UnitPrice", fmt.Sprintf("%.2f", product.Price*(1-product.DiscountPct/100)))
									}),
									FormInput("Quantity").
										ColumnSpanFixed(1).
										Label("Qty").
										DefaultValue("1").
										Number().ModeNumeric().
										Live().DebounceMs(150).
										Required().MinValue(1).MaxValue(10000),
									FormInput("UnitPrice").
										ColumnSpanFixed(1).
										Label("Unit price (CAD)").
										Float().ModeDecimal().
										Live().DebounceMs(150).
										Required().MinValue(0),
								),
						),
					wizard.NewWizardStepResolvable[database.Order]("fulfilment").
						Label("Fulfilment").
						Icon(icons.Truck).
						Description("Priority and notes for the warehouse.").
						SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
						Schema(
							components.NewCustomResolvable[database.Order]("order-review").
								ReadOnly().ColumnSpanFull().ComponentFn(orderReview),
							FormSwitch("Priority").
								ColumnSpanFixed(1).
								Label("Priority order").
								Description("Rush the order through the queue."),
							FormColorPicker("TagColor").
								ColumnSpanFixed(1).
								Label("Tag colour"),
							FormTextArea("Notes").
								ColumnSpanFull().
								Label("Notes").
								Resizable(),
						),
				),
		)
}

// The review reads the current draft, including duplicated or reordered lines.
func orderReview(field *ctxForm.Field[database.Order]) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		state := field.State()
		value := func(path string) string {
			v, _ := state.Get(path)
			if values := v.Values(); len(values) > 0 {
				return values[0]
			}
			return ""
		}
		items, _ := state.Collection("Items")
		order := database.Order{OrderNumber: value("OrderNumber"), CustomerID: parseID(value("CustomerID"))}
		for i := 0; i < items.Len(); i++ {
			path := fmt.Sprintf("Items[%d].", i)
			quantity, quantityErr := strconv.Atoi(value(path + "Quantity"))
			price, priceErr := strconv.ParseFloat(value(path+"UnitPrice"), 64)
			if value(path+"ProductID") == "" || quantityErr != nil || quantity < 1 || quantity > 10000 || priceErr != nil || price < 0 || math.IsNaN(price) || math.IsInf(price, 0) {
				_, err := io.WriteString(w, `<div class="demo-order-review" aria-label="Order review"><p>Complete the line items to review the order total.</p></div>`)
				return err
			}
			order.Items = append(order.Items, database.OrderLineItem{Quantity: quantity, UnitPrice: price})
		}
		order.RecalculateTotal()
		lineLabel := "line item"
		if len(order.Items) != 1 {
			lineLabel += "s"
		}
		_, err := fmt.Fprintf(w, `<div class="demo-order-review" aria-label="Order review"><div><p class="demo-eyebrow">ORDER REVIEW</p><strong>%s</strong><p>%s · %d %s</p></div><div class="demo-order-review-total"><span>Order total</span><strong>$%.2f <small>CAD</small></strong></div></div>`,
			templ.EscapeString(order.OrderNumber), templ.EscapeString(database.CustomerName(ctx, order.CustomerID)), len(order.Items), lineLabel, order.Total)
		return err
	})
}

// GetOrderViewForm is the read-only summary used by the order view page: the
// same fields as the wizard, laid out flat and disabled.
func GetOrderViewForm() *OrderForm {
	driver := gormdriver.Get[database.Order]()
	return Form(driver).
		SchemaColumnsFixed(1).
		Schema(
			FormCard("summary").
				Label("Order").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					FormInput("OrderNumber").
						ColumnSpanFixed(1).
						Label("Order number"),
					FormSelect("CustomerID").
						ColumnSpanFixed(1).
						Label("Customer").
						OptionsFn(func(ctx *ctxForm.Field[database.Order]) []collections.Pair[string, string] {
							return database.CustomerPairs(ctx.Request.Context())
						}),
					FormRadio("Status").
						ColumnSpanFull().
						Label("Status").Options(orderStatuses()),
					FormSwitch("Priority").
						ColumnSpanFixed(1).
						Label("Priority order"),
					FormColorPicker("TagColor").
						ColumnSpanFixed(1).
						Label("Tag colour"),
					FormTextArea("Notes").
						ColumnSpanFull().
						Label("Notes"),
				),
			FormCard("items").
				Label("Line items").
				Schema(
					FormRepeater("Items").
						Label("Line items").
						SchemaColumns(map[string]int{"xs": 1, "sm": 2, "lg": 4}).
						Schema(
							FormSelect("ProductID").
								ColumnSpanFixed(2).
								Label("Product").
								OptionsFn(func(ctx *ctxForm.Field[database.Order]) []collections.Pair[string, string] {
									return database.ProductPairs(ctx.Request.Context())
								}),
							FormInput("Quantity").
								ColumnSpanFixed(1).
								Label("Qty").
								Number().ModeNumeric(),
							FormInput("UnitPrice").
								ColumnSpanFixed(1).
								Label("Unit price (CAD)").
								Float().ModeDecimal(),
						),
				),
		)
}

func customerLabelFromValue(ctx *ctxForm.Field[database.Order], value string) (string, error) {
	if value == "" {
		return "", nil
	}
	return database.CustomerName(ctx.Request.Context(), parseID(value)), nil
}

func productLabelFromValue(ctx *ctxForm.Field[database.Order], value string) (string, error) {
	if value == "" {
		return "", nil
	}
	var product database.Product
	if err := database.DB.WithContext(ctx.Request.Context()).First(&product, parseID(value)).Error; err != nil {
		return "", err
	}
	return product.Name, nil
}

func searchCustomers(ctx *ctxForm.SelectSearch) ([]collections.Pair[string, string], error) {
	query := database.DB.WithContext(ctx.Request.Context()).Limit(50).Order("name asc")
	if strings.TrimSpace(ctx.Search) != "" {
		query = query.Where("name LIKE ?", "%"+ctx.Search+"%")
	}
	var customers []database.Customer
	if err := query.Find(&customers).Error; err != nil {
		return nil, err
	}
	pairs := make([]collections.Pair[string, string], 0, len(customers))
	for _, c := range customers {
		pairs = append(pairs, collections.Pair[string, string]{Key: fmt.Sprint(c.ID), Value: c.Name})
	}
	return pairs, nil
}

func searchProducts(ctx *ctxForm.SelectSearch) ([]collections.Pair[string, string], error) {
	query := database.DB.WithContext(ctx.Request.Context()).Where("status = ?", "active").Limit(50).Order("name asc")
	if strings.TrimSpace(ctx.Search) != "" {
		query = query.Where("name LIKE ?", "%"+ctx.Search+"%")
	}
	var products []database.Product
	if err := query.Find(&products).Error; err != nil {
		return nil, err
	}
	pairs := make([]collections.Pair[string, string], 0, len(products))
	for _, p := range products {
		pairs = append(pairs, collections.Pair[string, string]{Key: fmt.Sprint(p.ID), Value: p.Name})
	}
	return pairs, nil
}

func orderStatuses() []collections.Pair[string, string] {
	return []collections.Pair[string, string]{{Key: "pending", Value: "Pending"}, {Key: "processing", Value: "Processing"}, {Key: "shipped", Value: "Shipped"}, {Key: "completed", Value: "Completed"}, {Key: "cancelled", Value: "Cancelled"}}
}

func parseID(value string) uint {
	id, _ := strconv.ParseUint(value, 10, 32)
	return uint(id)
}

// orderChanged records a status change made from the order table. Releasing
// an order to processing asks the floor to report back when it ships.
func orderChanged(ctx *ctxTable.TableRowAction[database.Order], status string) {
	if status == "processing" {
		if iu, ok := ctx.User(); ok {
			notify.Watch(ctx.Model.ID, iu.GetID())
		}
	}
	database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "order", fmt.Sprintf("Moved %s to %s", ctx.Model.OrderNumber, status), fmt.Sprintf("/admin/orders/%d/view", ctx.Model.ID))
	notify.OrdersChanged()
}

// FloorQueueTable lists orders in processing, live, with the bench working on
// each. benchFor names the bench holding an order, or "" while it waits.
func FloorQueueTable(benchFor func(orderID uint) string) *OrderTable {
	return Table(gormdriver.NewGormDriver[database.Order](database.DB).WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Where("status = ?", "processing").Order("priority DESC, created_at ASC")
	})).
		FEID(notify.OrdersFEID+"-queue").Live().
		PerPage([]uint{5, 10}).
		EmptyMessage("Nothing in processing. Release an order, or mark one processing from the order queue.").
		ClickURLFn(func(ctx *ctxDriver.TableRow[database.Order]) string {
			return fmt.Sprintf("/admin/orders/%d/view", ctx.Model.ID)
		}).
		Columns(
			TextColumn("OrderNumber").Label("Order"),
			BadgeColumn("Status").Label("Bench").
				StateFn(func(_ string, ctx *ctxDriver.TableCell[database.Order]) string {
					if bench := benchFor(ctx.Model.ID); bench != "" {
						return bench
					}
					return "Waiting"
				}).
				VariantFn(func(ctx *ctxDriver.TableCell[database.Order]) badgeConfig.BadgeVariant {
					if benchFor(ctx.Model.ID) != "" {
						return badgeConfig.BadgePrimary
					}
					return badgeConfig.BadgeSecondary
				}),
			TextColumn("CustomerID").Label("Customer").
				StateFn(func(_ string, ctx *ctxDriver.TableCell[database.Order]) string {
					return database.CustomerName(ctx.Request.Context(), ctx.Model.CustomerID)
				}),
			IconColumn("Priority").Label("").
				IconFn(func(ctx *ctxDriver.TableCell[database.Order]) *icon.Icon {
					if ctx.Model.Priority {
						return icons.CircleAlert
					}
					return nil
				}),
			TextColumn("Total").Label("Total (CAD)").
				StateFn(func(_ string, ctx *ctxDriver.TableCell[database.Order]) string {
					return fmt.Sprintf("$%.2f", ctx.Model.Total)
				}),
			TextColumn("CreatedAt").Label("Placed").
				StateFn(func(_ string, ctx *ctxDriver.TableCell[database.Order]) string {
					return ctx.Model.CreatedAt.Format("Jan 2, 15:04")
				}),
		)
}

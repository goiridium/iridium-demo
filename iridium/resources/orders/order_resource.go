//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Order -source=./database/database.go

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
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/notify"
	"github.com/goiridium/iridium-demo/iridium/tablesettings"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/core/notification"
	badgeConfig "github.com/goiridium/iridium/core/table/column/columns/config"
	"github.com/google/uuid"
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
		NavIcon(icons.ShoppingCart).
		NavGroup("Store").
		NavOrder(4)
	r.Pages(
		NewListPage(),
		NewViewPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func GetOrderTable() *OrderTable {
	tableDriver := gormdriver.New[database.Order](database.DB).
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
	t := Table(tableDriver).
		ID(notify.OrdersFEID+"-list").
		PerPage(10, 25, 50).
		ClickURLFn(func(ctx *ctxdriver.TableRow[database.Order]) (string, error) {
			return fmt.Sprintf("/admin/orders/%d/view", ctx.Model.ID), nil
		}).
		Columns(
			TextColumn("OrderNumber").
				Label("Order").
				Searchable().
				Sortable(),
			TextColumn("CustomerID").
				Label("Customer").
				Sortable().
				ExcludeFn(OrderTableSettings.Hidden("CustomerID")).
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					return database.CustomerName(ctx.Request.Context(), ctx.Model.CustomerID), nil
				}),
			BadgeColumn("Status").
				CustomColorFn(statusBadgeColour),
			TextColumn("Total").
				Label("Total (CAD)").
				Sortable().
				ExcludeFn(OrderTableSettings.Hidden("Total")).
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					return fmt.Sprintf("$%.2f", ctx.Model.Total), nil
				}),
			IconColumn("Priority").
				Label("").
				ExcludeFn(OrderTableSettings.Hidden("Priority")).
				IconFn(func(ctx *ctxdriver.TableCell[database.Order]) (*icon.Icon, error) {
					if ctx.Model.Priority {
						return icons.CircleAlert, nil
					}
					return nil, nil
				}).
				CellTooltipFn(func(ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					if ctx.Model.Priority {
						return "Priority order", nil
					}
					return "", nil
				}),
			TextColumn("CreatedAt").
				Label("Placed").
				Sortable().
				ExcludeFn(OrderTableSettings.Hidden("CreatedAt")).
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					return ctx.Model.CreatedAt.Format("2006-01-02"), nil
				}),
		).
		Filters(
			TabFilter("status").
				AboveTable().
				Tabs([]collections.Pair[string, string]{
					{Key: "pending", Value: "Pending"},
					{Key: "processing", Value: "Processing"},
					{Key: "shipped", Value: "Shipped"},
					{Key: "completed", Value: "Completed"},
					{Key: "cancelled", Value: "Cancelled"},
				}),
			SelectFilter("customer_id").
				Label("Customer").
				Searchable().
				OptionsFn(func(ctx *ctxdriver.Column) ([]collections.Pair[string, string], error) {
					return database.CustomerPairs(ctx.Request.Context()), nil
				}),
			SwitchFilter("priority").
				Label("Priority only"),
			TimeFilter("placed_after").
				Label("Placed after"),
		).
		RowActions(
			RowAction("advance").
				Label("").
				Tooltip("Advance status").
				Ghost().
				Attributes(templ.Attributes{"aria-label": "Advance status"}).
				Icon(icons.ArrowRight).
				HiddenFn(func(ctx *ctxtable.TableRowAction[database.Order]) (bool, error) {
					return ctx.Model.Status == "completed" || ctx.Model.Status == "cancelled", nil
				}).
				Callback(func(ctx *ctxtable.TableRowAction[database.Order]) error {
					next := AdvanceOrderStatus(ctx.Model.Status)
					ctx.Model.Status = next
					if _, err := gormdriver.New[database.Order](database.DB).
						Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.Trigger("refresh-table", nil)
					notification.New(ctx.Model.OrderNumber + " is now " + next).
						Type(notification.Success).
						Actions(notification.Invoke(notify.ViewOrder, ctx.Model.ID)).
						Send(ctx)
					orderChanged(ctx, next)
					return nil
				}),
			RowAction("mark-processing").
				Label("").
				Tooltip("Mark processing").
				Ghost().
				Attributes(templ.Attributes{"aria-label": "Mark processing"}).
				Icon(icons.RefreshCw).
				HiddenFn(func(ctx *ctxtable.TableRowAction[database.Order]) (bool, error) {
					return ctx.Model.Status != "pending", nil
				}).
				Callback(func(ctx *ctxtable.TableRowAction[database.Order]) error {
					ctx.Model.Status = "processing"
					if _, err := gormdriver.New[database.Order](database.DB).
						Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.Trigger("refresh-table", nil)
					notification.New(ctx.Model.OrderNumber + " moved to processing").
						Description("A bench on the fulfilment floor will pick it up. You'll be notified when it ships.").
						Type(notification.Info).
						Actions(notification.Invoke(notify.ViewOrder, ctx.Model.ID)).
						Send(ctx)
					orderChanged(ctx, "processing")
					return nil
				}),
			RowAction("edit").
				Label("").
				Tooltip("Edit").
				Ghost().
				Attributes(templ.Attributes{"aria-label": "Edit"}).
				Icon(icons.Pencil).
				Callback(func(ctx *ctxtable.TableRowAction[database.Order]) error {
					ctx.Redirect(fmt.Sprintf("/orders/%d/edit", ctx.Model.ID))
					return nil
				}),
		).
		BulkActions(
			BulkAction("advance-selected").
				Label("Advance selected").
				Icon(icons.ArrowRight).
				Callback(func(ctx *ctxtable.TableBulkAction[database.Order]) error {
					var count int
					for _, model := range ctx.Models {
						next := AdvanceOrderStatus(model.Status)
						if next != model.Status {
							model.Status = next
							if _, err := gormdriver.New[database.Order](database.DB).
								Update(ctx.Request.Context(), &model); err != nil {
								return err
							}
							count++
						}
					}
					notification.New(fmt.Sprintf("Advanced %d orders", count)).
						Type(notification.Success).
						Send(ctx)
					ctx.Trigger("refresh-table", nil)
					notify.OrdersChanged(ctx.Request.Context())
					return nil
				}),
			BulkAction("cancel-selected").
				Label("Cancel selected").
				Icon(icons.X).
				Authorize(auth.AllowWhen(func(ctx *ctxtable.TableBulkAction[database.Order]) bool { return database.IsAdminContext(ctx) })).
				RequiresConfirmation().
				ConfirmationTitle("Cancel selected orders?").
				ConfirmationMessage("Completed orders are kept. Other selected orders will be cancelled.").
				HiddenFn(func(ctx *ctxtable.Table[database.Order]) (bool, error) {
					return !database.IsAdminContext(ctx), nil
				}).
				Callback(func(ctx *ctxtable.TableBulkAction[database.Order]) error {
					var count int
					for _, model := range ctx.Models {
						if model.Status != "completed" && model.Status != "cancelled" {
							model.Status = "cancelled"
							if _, err := gormdriver.New[database.Order](database.DB).
								Update(ctx.Request.Context(), &model); err != nil {
								return err
							}
							count++
						}
					}
					notification.New(fmt.Sprintf("Cancelled %d orders", count)).
						Type(notification.Warning).
						Send(ctx)
					ctx.Trigger("refresh-table", nil)
					notify.OrdersChanged(ctx.Request.Context())
					return nil
				}),
		).
		RowBackgroundColorFn(func(ctx *ctxtable.TableRowAction[database.Order]) (string, error) {
			if !OrderTableSettings.For(ctx).RowColours {
				return "", nil
			}
			return statusTints[ctx.Model.Status], nil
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
	RowTints: true,
	RowMenu:  true,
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

// statusColours give each status badge the solid colour of its row tint.
// Iridium's badge variants have one accent, so Default and Primary look alike.
var statusColours = map[string]string{
	"pending":    "#d97706",
	"processing": "#2563eb",
	"shipped":    "#0d9488",
	"completed":  "#16a34a",
	"cancelled":  "#64748b",
}

func statusBadgeColour(ctx *ctxdriver.TableCell[database.Order]) (string, error) {
	return statusColours[ctx.Model.Status], nil
}

// orderMenu is each row's grouped actions: a menu the table settings can move
// beside the checkboxes or open with a right click.
func orderMenu() *TableGroupedActions {
	return GroupedActions().
		MenuTitle("Order").
		ShowGroupNames().
		MenuActions(
			MenuAction("open").
				Label("Open order").
				Icon(icons.Eye).
				GroupName("Go to").
				Callback(func(ctx *ctxtable.TableRowAction[database.Order]) error {
					ctx.Redirect(fmt.Sprintf("/orders/%d/view", ctx.Model.ID))
					return nil
				}),
			MenuAction("open-customer").
				Label("Open customer").
				Icon(icons.Contact).
				GroupName("Go to").
				Callback(func(ctx *ctxtable.TableRowAction[database.Order]) error {
					ctx.Redirect(fmt.Sprintf("/customers/%d/view", ctx.Model.CustomerID))
					return nil
				}),
			MenuAction("release").
				Label("Release to the floor").
				Icon(icons.PackageOpen).
				GroupName("Fulfilment").
				HiddenFn(func(ctx *ctxtable.TableRowAction[database.Order]) (bool, error) {
					return ctx.Model.Status != "pending", nil
				}).
				Callback(func(ctx *ctxtable.TableRowAction[database.Order]) error {
					ctx.Model.Status = "processing"
					if _, err := gormdriver.New[database.Order](database.DB).
						Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.RefreshTable()
					notification.New(ctx.Model.OrderNumber + " released to the floor").
						Description("You'll be notified when it ships.").
						Info().
						Send(ctx)
					orderChanged(ctx, "processing")
					return nil
				}),
			MenuAction("priority").
				Icon(icons.CircleAlert).
				GroupName("Fulfilment").
				LabelFn(func(ctx *ctxtable.TableRowAction[database.Order]) (string, error) {
					if ctx.Model.Priority {
						return "Remove priority", nil
					}
					return "Mark as priority", nil
				}).
				Callback(func(ctx *ctxtable.TableRowAction[database.Order]) error {
					ctx.Model.Priority = !ctx.Model.Priority
					if _, err := gormdriver.New[database.Order](database.DB).
						Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.RefreshTable()
					notify.OrdersChanged(ctx.Request.Context())
					return nil
				}),
			MenuAction("cancel").
				Label("Cancel order").
				Icon(icons.X).
				GroupName("Fulfilment").
				Destructive().
				Authorize(auth.AllowWhen(func(ctx *ctxtable.TableRowAction[database.Order]) bool { return database.IsAdminContext(ctx) })).
				HiddenFn(func(ctx *ctxtable.TableRowAction[database.Order]) (bool, error) {
					return !database.IsAdminContext(ctx) || ctx.Model.Status == "completed" || ctx.Model.Status == "cancelled", nil
				}).
				RequiresConfirmation().
				ConfirmationTitle("Cancel this order?").
				ConfirmationMessage("The order stays in the history with a cancelled status.").
				Callback(func(ctx *ctxtable.TableRowAction[database.Order]) error {
					ctx.Model.Status = "cancelled"
					if _, err := gormdriver.New[database.Order](database.DB).
						Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.RefreshTable()
					notification.New(ctx.Model.OrderNumber + " cancelled").
						Warning().
						Send(ctx)
					orderChanged(ctx, "cancelled")
					return nil
				}),
		)
}

// CustomerOrdersTable is the orders table widget on a customer page, scoped to
// that customer through the active route.
func CustomerOrdersTable() *OrderTable {
	return Table().
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[database.Order], error) {
			customerID := ctx.Request.PathValue("customer")
			return gormdriver.New[database.Order](database.DB).
				WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
					return q.Where("customer_id = ?", customerID)
				}), nil
		}).
		PerPage(5, 10).
		Columns(
			TextColumn("OrderNumber").
				Label("Order"),
			BadgeColumn("Status").
				CustomColorFn(statusBadgeColour),
			TextColumn("Total").
				Label("Total (CAD)").
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					return fmt.Sprintf("$%.2f", ctx.Model.Total), nil
				}),
			TextColumn("CreatedAt").
				Label("Placed").
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					return ctx.Model.CreatedAt.Format("2006-01-02"), nil
				}),
		)
}

// RecentOrdersTable is the compact table widget on the dashboard.
func RecentOrdersTable() *OrderTable {
	return Table(gormdriver.New[database.Order](database.DB).
		WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
			return q.Order("created_at DESC, id DESC")
		})).
		ID(notify.OrdersFEID+"-recent").
		Live().
		ClickURLFn(func(ctx *ctxdriver.TableRow[database.Order]) (string, error) {
			return fmt.Sprintf("/admin/orders/%d/view", ctx.Model.ID), nil
		}).
		PerPage(5, 10).
		Columns(
			TextColumn("OrderNumber").
				Label("Order"),
			TextColumn("CustomerID").
				Label("Customer").
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					return database.CustomerName(ctx.Request.Context(), ctx.Model.CustomerID), nil
				}),
			BadgeColumn("Status").
				CustomColorFn(statusBadgeColour),
			TextColumn("Total").
				Label("Total (CAD)").
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					return fmt.Sprintf("$%.2f", ctx.Model.Total), nil
				}),
		)
}

// GetOrderForm is the multi-step checkout wizard: customer, line items, then
// fulfilment. The wizard package is used directly because the alias generator
// does not expose a FormWizard helper yet.
func GetOrderForm() *OrderForm {
	driver := gormdriver.New[database.Order](database.DB)
	return Form(driver).
		// The floor ships orders on its own; an open edit form hears about it.
		ID("order-form").
		WarnOnRecordChange().
		HideFooter().
		SchemaColumnsFixed(1).
		Schema(
			wizard.NewWizard[database.Order]("checkout").
				SubmitLabelFn(func(ctx *ctxform.Field[database.Order]) (string, error) {
					if ctx.GetRecordID() != "" {
						return "Save order", nil
					}
					return "Place order", nil
				}).
				Schema(
					wizard.NewWizardStep[database.Order]("customer").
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
								DefaultValueFn(func(ctx *ctxform.Field[database.Order]) (string, error) {
									return "NW-" + time.Now().Format("060102") + "-" + strings.ToUpper(uuid.NewString()[:8]), nil
								}).
								Required().
								MaxLength(32).
								Live().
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
					wizard.NewWizardStep[database.Order]("items").
						Label("Line items").
						Icon(icons.ShoppingCart).
						Description("Add the products and quantities. The total is derived from these lines.").
						Schema(
							FormRepeater("Items").
								Label("Line items").
								Deletable().
								Duplicable().
								Reorderable().
								Collapsible().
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
										Live().
										AfterStateUpdated(func(state string, ctx *ctxform.Field[database.Order]) (string, error) {
											if state == "" {
												return state, nil
											}
											var product database.Product
											if err := database.DB.WithContext(ctx.Request.Context()).
												First(&product, parseID(state)).Error; err != nil {
												return state, err
											}
											return state, ctx.Set("UnitPrice", fmt.Sprintf("%.2f", product.Price*(1-product.DiscountPct/100)))
										}),
									FormInput("Quantity").
										ColumnSpanFixed(1).
										Label("Qty").
										DefaultValue("1").
										Number().
										ModeNumeric().
										Live().
										Required().
										MinValue(1).
										MaxValue(10000),
									FormInput("UnitPrice").
										ColumnSpanFixed(1).
										Label("Unit price (CAD)").
										Float().
										ModeDecimal().
										Live().
										Required().
										MinValue(0),
								),
						),
					wizard.NewWizardStep[database.Order]("fulfilment").
						Label("Fulfilment").
						Icon(icons.Truck).
						Description("Priority and notes for the warehouse.").
						SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
						Schema(
							fields.NewCustom[database.Order]("order-review").
								ReadOnly().
								ColumnSpanFull().
								ComponentFn(orderReview),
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
func orderReview(field *ctxform.Field[database.Order]) (templ.Component, error) {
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
	}), nil
}

func customerLabelFromValue(ctx *ctxform.Field[database.Order], value string) (string, error) {
	if value == "" {
		return "", nil
	}
	return database.CustomerName(ctx.Request.Context(), parseID(value)), nil
}

func productLabelFromValue(ctx *ctxform.Field[database.Order], value string) (string, error) {
	if value == "" {
		return "", nil
	}
	var product database.Product
	if err := database.DB.WithContext(ctx.Request.Context()).
		First(&product, parseID(value)).Error; err != nil {
		return "", err
	}
	return product.Name, nil
}

func searchCustomers(ctx *ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
	query := database.DB.WithContext(ctx.Request.Context()).
		Limit(50).
		Order("name asc")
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

func searchProducts(ctx *ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
	query := database.DB.WithContext(ctx.Request.Context()).
		Where("status = ?", "active").
		Limit(50).
		Order("name asc")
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
func orderChanged(ctx *ctxtable.TableRowAction[database.Order], status string) {
	if status == "processing" {
		if id, ok := database.UserID(ctx); ok {
			notify.Watch(ctx.Model.ID, id)
		}
	}
	database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "order", fmt.Sprintf("Moved %s to %s", ctx.Model.OrderNumber, status), fmt.Sprintf("/admin/orders/%d/view", ctx.Model.ID))
	notify.OrdersChanged(ctx.Request.Context())
}

// FloorQueueTable lists orders in processing, live, with the bench working on
// each. benchFor names the bench holding an order, or "" while it waits.
func FloorQueueTable(benchFor func(orderID uint) string) *OrderTable {
	return Table(gormdriver.New[database.Order](database.DB).
		WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
			return q.Where("status = ?", "processing").
				Order("priority DESC, created_at ASC")
		})).
		ID(notify.OrdersFEID+"-queue").
		Live().
		PerPage(5, 10).
		EmptyMessage("Nothing in processing. Release an order, or mark one processing from the order queue.").
		ClickURLFn(func(ctx *ctxdriver.TableRow[database.Order]) (string, error) {
			return fmt.Sprintf("/admin/orders/%d/view", ctx.Model.ID), nil
		}).
		Columns(
			TextColumn("OrderNumber").
				Label("Order"),
			BadgeColumn("Status").
				Label("Bench").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					if bench := benchFor(ctx.Model.ID); bench != "" {
						return bench, nil
					}
					return "Waiting", nil
				}).
				VariantFn(func(ctx *ctxdriver.TableCell[database.Order]) (badgeConfig.BadgeVariant, error) {
					if benchFor(ctx.Model.ID) != "" {
						return badgeConfig.BadgePrimary, nil
					}
					return badgeConfig.BadgeSecondary, nil
				}),
			TextColumn("CustomerID").
				Label("Customer").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					return database.CustomerName(ctx.Request.Context(), ctx.Model.CustomerID), nil
				}),
			IconColumn("Priority").
				Label("").
				IconFn(func(ctx *ctxdriver.TableCell[database.Order]) (*icon.Icon, error) {
					if ctx.Model.Priority {
						return icons.CircleAlert, nil
					}
					return nil, nil
				}),
			TextColumn("Total").
				Label("Total (CAD)").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					return fmt.Sprintf("$%.2f", ctx.Model.Total), nil
				}),
			TextColumn("CreatedAt").
				Label("Placed").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Order]) (string, error) {
					return ctx.Model.CreatedAt.Format("Jan 2, 15:04"), nil
				}),
		)
}

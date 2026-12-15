package orders

import (
	"fmt"
	"strconv"
	"time"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/floor"
	"github.com/goiridium/iridium-demo/iridium/notify"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	gallery "github.com/goiridium/iridium-widget-gallery"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/notification"
)

// OrderDetails is the order page: display fields in cards. The status is a
// coloured badge, the total is money, the customer's name and tier come from
// the related record through dotted names, and the line items are a display
// repeater, so the page reads as a document instead of a disabled form.
func OrderDetails() *OrderForm {
	return Form(gormdriver.New[database.Order](database.DB)).
		SchemaColumns(map[string]int{"xs": 1, "lg": 3}).
		Schema(
			FormCard("summary").
				Label("Order").
				ColumnSpan(map[string]int{"xs": 1, "lg": 2}).
				SchemaColumns(map[string]int{"xs": 1, "sm": 2, "xl": 3}).
				Schema(
					DisplayText("OrderNumber").
						Label("Order number").
						Copyable(),
					DisplayBadge("Status").
						FormatFn(func(value string, _ *ctxform.Field[database.Order]) (string, error) {
							return statusLabels[value], nil
						}).
						ColorFn(func(value string, _ *ctxform.Field[database.Order]) (string, error) {
							return statusColours[value], nil
						}).
						IconFn(func(value string, _ *ctxform.Field[database.Order]) (*icon.Icon, error) {
							return statusIcons[value], nil
						}),
					DisplayText("Total").
						Money("CAD"),
					DisplayText("CreatedAt").
						Label("Placed").
						DateTime("2 Jan 2006, 15:04"),
					DisplayIcon("Priority").
						Label("Priority").
						IconFn(func(_ string, ctx *ctxform.Field[database.Order]) (*icon.Icon, error) {
							if orderOf(ctx).Priority {
								return icons.Zap, nil
							}
							return icons.Minus, nil
						}).
						ToneFn(func(_ string, ctx *ctxform.Field[database.Order]) (display.Tone, error) {
							if orderOf(ctx).Priority {
								return display.ToneWarning, nil
							}
							return display.ToneMuted, nil
						}).
						Tooltip("Priority orders jump the queue on the fulfilment floor."),
					DisplayColor("TagColor").
						Label("Tag").
						Placeholder("No tag"),
					DisplayText("Notes").
						ColumnSpanFull().
						Placeholder("No notes."),
				),
			FormCard("customer").
				Label("Customer").
				Schema(
					// Dotted names show the related customer and load it.
					DisplayText("Customer.Name").
						Label("Name").
						URLFn(func(_ string, ctx *ctxform.Field[database.Order]) (string, error) {
							return fmt.Sprintf("/admin/customers/%d/view", orderOf(ctx).CustomerID), nil
						}),
					DisplayText("Customer.Company").
						Label("Company").
						Placeholder("—"),
					DisplayText("Customer.Email").
						Label("Email").
						Copyable(),
					DisplayBadge("Customer.Tier").
						Label("Loyalty tier").
						FormatFn(func(value string, _ *ctxform.Field[database.Order]) (string, error) {
							return tierLabels[value], nil
						}).
						ColorFn(func(value string, _ *ctxform.Field[database.Order]) (string, error) {
							return TierColours[value], nil
						}).
						Icon(icons.Award),
				),
			FormCard("items").
				Label("Line items").
				ColumnSpanFull().
				Schema(
					DisplayRepeater("Items").
						Label("").
						SchemaColumns(map[string]int{"xs": 2, "md": 4}).
						Schema(
							DisplayText("Name").
								Label("Product").
								ColumnSpanFixed(2),
							DisplayText("Quantity").
								Label("Qty").
								Numeric(),
							DisplayText("UnitPrice").
								Label("Unit price").
								Money("CAD"),
						).
						Placeholder("This order has no line items."),
				),
		)
}

func orderOf(ctx *ctxform.Field[database.Order]) database.Order {
	if o, err := ctx.Record(); err == nil && o != nil {
		return *o
	}
	return database.Order{}
}

var statusLabels = map[string]string{"pending": "Pending", "processing": "Processing", "shipped": "Shipped", "completed": "Completed", "cancelled": "Cancelled"}

var statusIcons = map[string]*icon.Icon{
	"pending": icons.Clock, "processing": icons.PackageOpen, "shipped": icons.Truck,
	"completed": icons.CircleCheck, "cancelled": icons.CircleX,
}

var tierLabels = map[string]string{"bronze": "Bronze", "silver": "Silver", "gold": "Gold"}

// TierColours give each loyalty tier its metal.
var TierColours = map[string]string{"bronze": "#b45309", "silver": "#64748b", "gold": "#ca8a04"}

// OrderJourney is a stepper from the widget gallery: the order's way from
// placed to delivered. It polls, so it moves on by itself while a bench packs
// the order, and a pending order's floor step has a button that releases it.
func OrderJourney() *gallery.Stepper {
	return gallery.NewStepper("journey").
		Title("Journey").
		Icon(icons.Route).
		StepsFn(func(ctx gallery.Ctx) []gallery.Step {
			order, ok := routeOrder(ctx)
			if !ok {
				return nil
			}
			return journeySteps(ctx, order)
		}).
		ItemActions(
			gallery.NewAction("release").
				Label("Release").
				Icon(icons.PackageOpen).
				Primary().
				VisibleFn(func(ctx *gallery.ActionCtx) (bool, error) {
					order, ok := routeOrder(ctx.Widget)
					return ok && ctx.Item() == "floor" && order.Status == "pending", nil
				}).
				Callback(func(ctx *gallery.ActionCtx) error {
					order, ok := routeOrder(ctx.Widget)
					if !ok || order.Status != "pending" {
						ctx.KeepWidget()
						return nil
					}
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&order).
						Update("status", "processing").Error; err != nil {
						return err
					}
					if id, ok := database.UserID(ctx); ok {
						notify.Watch(order.ID, id)
					}
					database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "order", "Released "+order.OrderNumber+" to the floor", fmt.Sprintf("/admin/orders/%d/view", order.ID))
					notify.OrdersChanged(ctx.Request.Context())
					notification.New(order.OrderNumber + " is on the floor").
						Description("A bench will pick it up shortly. You'll be told when it ships.").
						Success().
						Send(ctx)
					// The status badge above changes too, so render the page again.
					ctx.Reload()
					return nil
				}),
		).
		Poll(3 * time.Second).
		SpanFull()
}

// routeOrder loads the order named in the page's route.
func routeOrder(ctx gallery.Ctx) (database.Order, bool) {
	id, err := strconv.ParseUint(ctx.Request.PathValue("order"), 10, 64)
	if err != nil {
		return database.Order{}, false
	}
	var order database.Order
	if database.DB.WithContext(ctx.Request.Context()).
		First(&order, id).Error != nil {
		return database.Order{}, false
	}
	return order, true
}

func journeySteps(ctx gallery.Ctx, order database.Order) []gallery.Step {
	var shipment database.Shipment
	shipped := database.DB.WithContext(ctx.Request.Context()).
		Where("order_id = ?", order.ID).
		Order("shipped_at DESC").
		Limit(1).
		Find(&shipment).RowsAffected > 0

	// The step under way: the floor until the order ships, then delivery.
	reached := map[string]int{"pending": 1, "processing": 1, "shipped": 3, "completed": 4}[order.Status]
	state := func(i int) gallery.StepState {
		switch {
		case i < reached:
			return gallery.StepComplete
		case i == reached:
			return gallery.StepCurrent
		}
		return gallery.StepUpcoming
	}

	placed := gallery.NewStep("Placed", gallery.StepComplete).
		WithKey("placed").
		WithMeta(order.CreatedAt.Format("2 Jan, 15:04"))
	floorStep := gallery.NewStep("On the floor", state(1)).
		WithKey("floor").
		WithDescription("Waiting to be released to a bench.")
	if order.Status == "processing" {
		floorStep = floorStep.WithDescription("Waiting for a free bench.")
		for _, s := range floor.Default.Snapshot() {
			if s.OrderID == order.ID {
				floorStep = floorStep.WithDescription(fmt.Sprintf("%s at %s: %s, %d%%.", s.Picker, s.Bench, s.Stage, s.Progress))
			}
		}
	} else if order.Status != "pending" {
		floorStep = floorStep.WithDescription("Picked, packed and labelled.")
	}
	shippedStep := gallery.NewStep("Shipped", state(2)).
		WithKey("shipped")
	if shipped {
		shippedStep = shippedStep.WithDescription(shipment.Carrier + " · " + shipment.TrackingNumber).
			WithMeta(shipment.ShippedAt.Format("2 Jan, 15:04"))
	}
	delivered := gallery.NewStep("Delivered", state(3)).
		WithKey("delivered")
	if order.Status == "completed" && shipped {
		delivered = delivered.WithMeta(shipment.UpdatedAt.Format("2 Jan, 15:04"))
	}

	if order.Status == "cancelled" {
		return []gallery.Step{placed, gallery.NewStep("Cancelled", gallery.StepFailed).
			WithKey("cancelled").
			WithDescription("This order was cancelled and will not ship.").
			WithMeta(order.UpdatedAt.Format("2 Jan, 15:04"))}
	}
	return []gallery.Step{placed, floorStep, shippedStep, delivered}
}

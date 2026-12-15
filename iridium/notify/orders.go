// Package notify holds the notification buttons and order watchers shared by
// the order screens and the fulfilment floor.
package notify

import (
	"context"
	"fmt"
	"sync"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/network/sse"
)

// ViewOrder is a notification button: toasts and inbox entries for an order
// carry it to jump straight to the order.
var ViewOrder = notification.Register[uint](
	notification.NewAction[uint]("view-order",
		func(ctx *ctxnotification.Action[uint]) error {
			// Notification actions run inside the panel, so Redirect would add
			// the panel path a second time; this path is already absolute.
			ctx.RedirectRaw(fmt.Sprintf("/admin/orders/%d/view", ctx.Payload))
			ctx.CloseNotificationPanel()
			return nil
		}).
		Label("View order").
		Icon(icons.Eye).
		Small(),
)

// MarkProcessing releases a pending order to the fulfilment floor from its
// notification, a state-changing inbox action.
var MarkProcessing = notification.Register[uint](
	notification.NewAction[uint]("mark-order-processing",
		func(ctx *ctxnotification.Action[uint]) error {
			var order database.Order
			if err := database.DB.WithContext(ctx.Request.Context()).
				First(&order, ctx.Payload).Error; err != nil {
				return err
			}
			if order.Status == "pending" {
				if err := database.DB.WithContext(ctx.Request.Context()).
					Model(&order).
					Update("status", "processing").Error; err != nil {
					return err
				}
				if id, ok := database.UserID(ctx); ok {
					Watch(order.ID, id)
				}
				database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "order", "Released "+order.OrderNumber+" to the floor", fmt.Sprintf("/admin/orders/%d/view", order.ID))
				OrdersChanged(ctx.Request.Context())
			}
			ctx.Trigger("refresh-table", nil)
			notification.New(order.OrderNumber + " is on its way to the floor").
				Info().
				Send(ctx)
			return nil
		}).
		Label("Mark processing").
		Icon(icons.RefreshCw).
		Small(),
)

// OrdersFEID prefixes every live order table.
const OrdersFEID = "orders"

// OrdersChanged refreshes live order tables in every open browser, through
// the broker of the app ctx belongs to (a request's context, or the app's
// Context in the background).
func OrdersChanged(ctx context.Context) {
	sse.From(ctx).
		UpdateByFEIDPrefix(OrdersFEID)
}

// StockFEID prefixes every live table of stock levels.
const StockFEID = "stock"

// StockChanged refreshes live stock tables in every open browser, as
// OrdersChanged does.
func StockChanged(ctx context.Context) {
	sse.From(ctx).
		UpdateByFEIDPrefix(StockFEID)
}

// Watchers remember who released an order to the floor, so the floor can tell
// them when it ships.
var watchers sync.Map

// Watch asks to be told when the floor ships an order.
func Watch(orderID, userID uint) { watchers.Store(orderID, userID) }

// TakeWatcher returns and forgets the user watching an order.
func TakeWatcher(orderID uint) (uint, bool) {
	v, ok := watchers.LoadAndDelete(orderID)
	if !ok {
		return 0, false
	}
	return v.(uint), true
}

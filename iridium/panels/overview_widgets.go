package panels

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/floor"
	"github.com/goiridium/iridium-demo/iridium/notify"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	gallery "github.com/goiridium/iridium-widget-gallery"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/widget"
	"gorm.io/gorm"
)

// The overview's dashboard is built from the iridium-widget-gallery plugin:
// ordinary Iridium widgets that read the store on every request, poll to
// stay current, and run Go callbacks from their buttons. Each callback
// decides what happens next: render the widget again, refresh others, show
// a toast, or hide the widget it belongs to.

// The gallery's own words come from a catalogue an app can extend. The only
// status board here shows packing benches, so its statuses read as a
// bench's.
func init() {
	gallery.RegisterMessages("en", map[string]string{
		"status.operational": "Working",
		"status.unknown":     "Idle",
		"status.maintenance": "Paused",
	})
}

// overviewWidgets are the dashboard's widgets, in page order. Widgets that a
// button changes are built first, so the button can refresh them.
func overviewWidgets() []widget.IWidgetResolvable {
	timeline := latestActivity()
	pipeline := orderPipeline()
	meters := stockWatch()
	floorBoard := floorStatus()
	metrics := storeMetrics(timeline, pipeline, floorBoard)
	return []widget.IWidgetResolvable{
		lowStockCallout(meters),
		metrics,
		floorBoard,
		todayGauges(),
		pipeline,
		timeline,
		bestSellers(),
		meters,
		carrierTracker(),
		tourChecklist(),
		activityHeatmap(),
	}
}

var (
	spanOne = map[string]int{"xs": 1, "md": 1, "xl": 1}
	spanTwo = map[string]int{"xs": 1, "md": 2, "xl": 2}
)

// db is the store database for a widget's request.
func db(ctx gallery.Ctx) *gorm.DB { return database.DB.WithContext(ctx.Request.Context()) }

// Metrics //

// storeMetrics are KPI tiles with a change against the previous period and a
// sparkline of the last two weeks. Its button takes a web order, and the
// timeline, pipeline and floor render again to show it arrive.
func storeMetrics(refresh ...interface{ GetSlug() string }) *gallery.Metrics {
	return gallery.NewMetrics("kpis").
		Label("At a glance").
		MetricsFn(func(ctx gallery.Ctx) []gallery.Metric {
			now := time.Now()
			var recent, previous []database.Order
			db(ctx).
				Where("status <> ? AND created_at >= ?", "cancelled", now.AddDate(0, 0, -30)).
				Find(&recent)
			db(ctx).
				Where("status <> ? AND created_at >= ? AND created_at < ?", "cancelled", now.AddDate(0, 0, -60), now.AddDate(0, 0, -30)).
				Find(&previous)
			revenue, previousRevenue := sumTotals(recent), sumTotals(previous)

			// Daily revenue and order counts for the sparklines, oldest first.
			days := 14
			dailyRevenue, dailyOrders := make([]float64, days), make([]float64, days)
			start := midnight(now).AddDate(0, 0, -(days - 1))
			for _, o := range recent {
				if i := int(o.CreatedAt.Sub(start).Hours() / 24); i >= 0 && i < days {
					dailyRevenue[i] += o.Total
					dailyOrders[i]++
				}
			}

			var open int64
			db(ctx).
				Model(&database.Order{}).
				Where("status IN ?", []string{"pending", "processing"}).
				Count(&open)
			var inventory float64
			db(ctx).
				Model(&database.Product{}).
				Select("COALESCE(SUM(price * stock), 0)").
				Scan(&inventory)

			return []gallery.Metric{
				withChange(gallery.NewMetric("Revenue · 30 days", "$"+gallery.FormatNumber(revenue, 2)).
					WithIcon(icons.DollarSign).
					WithTrend(dailyRevenue...).
					WithLink("/admin/orders"), revenue, previousRevenue),
				withChange(gallery.NewMetric("Orders · 30 days", gallery.FormatNumber(float64(len(recent)), 0)).
					WithIcon(icons.ShoppingCart).
					WithTrend(dailyOrders...), float64(len(recent)), float64(len(previous))),
				gallery.NewMetric("Open orders", gallery.FormatNumber(float64(open), 0)).
					WithIcon(icons.Inbox).
					WithLink("/admin/orders?filter[status]=pending").
					Inverted(),
				gallery.NewMetric("Inventory value", "$"+gallery.FormatNumber(inventory, 2)).
					WithIcon(icons.Banknote).
					WithLink("/admin/products"),
			}
		}).
		Actions(
			gallery.NewAction("web-order").
				Label("Take a web order").
				Icon(icons.ShoppingBag).
				Callback(func(ctx *gallery.ActionCtx) error {
					if !floor.PlaceWebOrder(ctx.Request.Context()) {
						toast(ctx, "The web store is closed", "There are no customers or products in stock to order.", gallery.ToneWarning)
						ctx.KeepWidget()
						return nil
					}
					ctx.Refresh(refresh...)
					toast(ctx, "A customer just checked out", "The order joins the queue; the floor releases it when a bench is free.", gallery.ToneSuccess)
					return nil
				}),
		).
		SpanFull()
}

func sumTotals(orders []database.Order) float64 {
	var sum float64
	for _, o := range orders {
		sum += o.Total
	}
	return sum
}

// withChange adds the change against the previous period, when there was one.
func withChange(m gallery.Metric, current, previous float64) gallery.Metric {
	if previous <= 0 {
		return m
	}
	return m.WithChange((current-previous)/previous, "previous 30 days")
}

func midnight(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// The floor //

// floorStatus is a status board of the six packing benches. It polls, so
// each bench's order and progress move on by themselves; a working bench can
// be expedited, and the board's own button pauses the whole floor.
func floorStatus() *gallery.StatusBoard {
	return gallery.NewStatusBoard("benches").
		Title("Fulfilment floor").
		Description("Six benches pick, pack and ship. Refreshes every 2 seconds.").
		Icon(icons.Factory).
		WithoutSummary().
		ServicesFn(func(gallery.Ctx) []gallery.Service {
			paused := floor.Default.Paused()
			var services []gallery.Service
			for _, s := range floor.Default.Snapshot() {
				status, detail := gallery.StatusUnknown, s.Picker+" · waiting for an order"
				if s.OrderID != 0 {
					status = gallery.StatusOperational
					detail = fmt.Sprintf("%s · %s %d%%", s.Order, s.Stage, s.Progress)
					if s.Priority {
						detail += " · priority"
					}
				}
				if paused {
					status = gallery.StatusMaintenance
				}
				service := gallery.NewService(s.Bench, status).
					WithDetail(detail).
					WithKey(fmt.Sprint(s.ID))
				if s.OrderID != 0 {
					service = service.WithLink(fmt.Sprintf("/admin/orders/%d/view", s.OrderID))
				}
				services = append(services, service)
			}
			return services
		}).
		ItemActions(
			gallery.NewAction("expedite").
				Icon(icons.Zap).
				Tooltip("Expedite: the bench finishes its current stage on the next step.").
				Ghost().
				IconOnly().
				VisibleFn(func(ctx *gallery.ActionCtx) (bool, error) {
					s, ok := station(ctx.Item())
					return ok && s.OrderID != 0 && !floor.Default.Paused(), nil
				}).
				Callback(func(ctx *gallery.ActionCtx) error {
					s, ok := station(ctx.Item())
					if !ok || s.OrderID == 0 {
						ctx.KeepWidget()
						return nil
					}
					floor.Default.Expedite(s.ID)
					toast(ctx, s.Bench+" is rushing "+s.Order, s.Picker+" jumps ahead on the next step.", gallery.ToneInfo)
					return nil
				}),
		).
		Actions(
			gallery.NewAction("pause").
				Ghost().
				LabelFn(func(*gallery.ActionCtx) (string, error) {
					if floor.Default.Paused() {
						return "Resume floor", nil
					}
					return "Pause floor", nil
				}).
				Callback(func(ctx *gallery.ActionCtx) error {
					floor.Default.SetPaused(ctx.Request.Context(), !floor.Default.Paused())
					return nil
				}),
		).
		Links(gallery.NewLink("Open the floor", "/admin/floor").
			WithIcon(icons.ArrowUpRight)).
		Poll(2 * time.Second).
		Span(spanOne)
}

func station(key string) (floor.Station, bool) {
	for _, s := range floor.Default.Snapshot() {
		if fmt.Sprint(s.ID) == key {
			return s, true
		}
	}
	return floor.Station{}, false
}

// todayGauges are progress rings for the day: how busy the floor is, what
// has shipped against a target, and how full the pending queue is.
func todayGauges() *gallery.Gauges {
	return gallery.NewGauges("today").
		Title("Today").
		Description("Against the day's targets.").
		Icon(icons.Gauge).
		GaugesFn(func(ctx gallery.Ctx) []gallery.Gauge {
			busy := 0
			stations := floor.Default.Snapshot()
			for _, s := range stations {
				if s.OrderID != 0 {
					busy++
				}
			}
			var shipped, pending int64
			db(ctx).
				Model(&database.Shipment{}).
				Where("shipped_at >= ?", midnight(time.Now())).
				Count(&shipped)
			db(ctx).
				Model(&database.Order{}).
				Where("status = ?", "pending").
				Count(&pending)
			return []gallery.Gauge{
				gallery.NewGauge("Benches busy", float64(busy), float64(len(stations))).
					WithDisplay(fmt.Sprintf("%d/%d", busy, len(stations))).
					WithCaption("Fulfilment floor"),
				gallery.NewGauge("Shipped", float64(shipped), 40).
					WithDisplay(fmt.Sprint(shipped)).
					WithCaption("Target 40"),
				gallery.NewGauge("Queue", float64(pending), 8).
					WithDisplay(fmt.Sprint(pending)).
					WithCaption("Pending orders"),
			}
		}).
		Thresholds(gallery.Thresholds{Warn: 0.75, Danger: 0.95}).
		Poll(3 * time.Second).
		Span(spanOne)
}

// orderPipeline splits every order by status into one coloured bar.
func orderPipeline() *gallery.CategoryBar {
	statuses := []struct {
		key, label string
		tone       gallery.Tone
	}{
		{"pending", "Pending", gallery.ToneWarning},
		{"processing", "Processing", gallery.ToneInfo},
		{"shipped", "Shipped", gallery.TonePrimary},
		{"completed", "Completed", gallery.ToneSuccess},
		{"cancelled", "Cancelled", gallery.ToneNeutral},
	}
	return gallery.NewCategoryBar("pipeline").
		Title("Order pipeline").
		Description("Every order, by where it stands.").
		Icon(icons.Workflow).
		SegmentsFn(func(ctx gallery.Ctx) []gallery.Segment {
			segments := make([]gallery.Segment, 0, len(statuses))
			for _, s := range statuses {
				var count int64
				db(ctx).
					Model(&database.Order{}).
					Where("status = ?", s.key).
					Count(&count)
				segments = append(segments, gallery.NewSegment(s.label, float64(count)).
					WithTone(s.tone))
			}
			return segments
		}).
		TotalFn(func(ctx gallery.Ctx) string {
			var count int64
			db(ctx).
				Model(&database.Order{}).
				Count(&count)
			return fmt.Sprintf("%d orders", count)
		}).
		Format(func(v float64) string { return gallery.FormatNumber(v, 0) }).
		Poll(5 * time.Second).
		Span(spanOne)
}

// Activity //

var activityIcons = map[string]struct {
	icon *icon.Icon
	tone gallery.Tone
}{
	"order":     {icons.ShoppingCart, gallery.TonePrimary},
	"shipping":  {icons.Truck, gallery.ToneSuccess},
	"stock":     {icons.PackagePlus, gallery.ToneInfo},
	"catalogue": {icons.Tag, gallery.ToneWarning},
	"team":      {icons.Users, gallery.ToneNeutral},
}

// latestActivity is the store's activity log as a feed.
func latestActivity() *gallery.Timeline {
	return gallery.NewTimeline("latest-activity").
		Title("Latest activity").
		Icon(icons.Activity).
		EventsFn(func(ctx gallery.Ctx) []gallery.Event {
			var entries []database.Activity
			db(ctx).
				Order("at DESC, id DESC").
				Limit(6).
				Find(&entries)
			events := make([]gallery.Event, 0, len(entries))
			for _, a := range entries {
				style := activityIcons[a.Kind]
				e := gallery.NewEvent(a.Message, a.At).
					By(a.Actor).
					WithKey(fmt.Sprint(a.ID))
				if style.icon != nil {
					e = e.WithIcon(style.icon, style.tone)
				}
				if a.URL != "" {
					e = e.WithLink(a.URL)
				}
				events = append(events, e)
			}
			return events
		}).
		Links(gallery.NewLink("Open the activity log", "/admin/activity")).
		Poll(5 * time.Second).
		Span(spanOne)
}

// bestSellers ranks products by units ordered.
func bestSellers() *gallery.BarList {
	return gallery.NewBarList("best-sellers").
		Title("Best sellers").
		Description("Units ordered, all time").
		Icon(icons.Trophy).
		Headings("Product", "Units").
		ItemsFn(func(ctx gallery.Ctx) []gallery.BarItem {
			var orders []database.Order
			db(ctx).
				Where("status <> ?", "cancelled").
				Find(&orders)
			units := map[uint]int{}
			names := map[uint]string{}
			for _, o := range orders {
				for _, line := range o.Items {
					units[line.ProductID] += line.Quantity
					names[line.ProductID] = line.Name
				}
			}
			items := make([]gallery.BarItem, 0, len(units))
			for id, n := range units {
				items = append(items, gallery.NewBarItem(names[id], float64(n)).
					WithKey(fmt.Sprint(id)).
					WithLink(fmt.Sprintf("/admin/products/%d/view", id)))
			}
			return items
		}).
		Format(func(v float64) string { return gallery.FormatNumber(v, 0) }).
		Limit(6).
		Span(spanOne)
}

// Stock //

// restockTarget is the level a restock brings a low product up to.
const restockTarget = 60

func lowStock(ctx context.Context) []database.Product {
	var products []database.Product
	database.DB.WithContext(ctx).
		Where("status = ? AND stock < ?", "active", database.LowStockThreshold).
		Order("stock ASC").
		Find(&products)
	return products
}

// stockWatch shows the products closest to running out, each as a meter of
// its stock against the restock level. Low is bad, so the thresholds invert.
func stockWatch() *gallery.Meters {
	return gallery.NewMeters("stock").
		Title("Stock watch").
		Description(fmt.Sprintf("The lowest stock, against a restock level of %d.", restockTarget)).
		Icon(icons.Warehouse).
		MetersFn(func(ctx gallery.Ctx) []gallery.Meter {
			var products []database.Product
			db(ctx).
				Where("status = ?", "active").
				Order("stock ASC").
				Limit(5).
				Find(&products)
			meters := make([]gallery.Meter, 0, len(products))
			for _, p := range products {
				m := gallery.NewMeter(p.Name, float64(p.Stock), restockTarget).
					WithUnit("units")
				if p.Stock < database.LowStockThreshold {
					m = m.WithCaption(fmt.Sprintf("Below the reorder point of %d", database.LowStockThreshold))
				}
				meters = append(meters, m)
			}
			return meters
		}).
		Thresholds(gallery.Thresholds{Warn: 0.6, Danger: float64(database.LowStockThreshold) / restockTarget, Invert: true}).
		Links(gallery.NewLink("Receive stock", "/admin/receive").
			WithIcon(icons.PackagePlus)).
		Span(spanOne)
}

// lowStockCallout warns while products are below their reorder point. Its
// button restocks them, and the callout hides itself once nothing is low.
func lowStockCallout(refresh ...interface{ GetSlug() string }) *gallery.Callout {
	return gallery.NewCallout("low-stock").
		Tone(gallery.ToneWarning).
		TitleFn(func(ctx gallery.Ctx) (string, error) {
			low := lowStock(ctx.Request.Context())
			if len(low) == 1 {
				return low[0].Name + " is below its reorder point", nil
			}
			return fmt.Sprintf("%d products are below their reorder point", len(low)), nil
		}).
		BodyFn(func(ctx gallery.Ctx) string {
			low := lowStock(ctx.Request.Context())
			names := make([]string, 0, 3)
			for i, p := range low {
				if i == 3 {
					names = append(names, fmt.Sprintf("%d more", len(low)-3))
					break
				}
				names = append(names, fmt.Sprintf("%s (%d left)", p.Name, p.Stock))
			}
			return strings.Join(names, ", ") + ". Receive a delivery, or restock them here."
		}).
		HiddenFn(func(ctx gallery.Ctx) (bool, error) { return len(lowStock(ctx.Request.Context())) == 0, nil }).
		Links(gallery.NewLink("See them", "/admin/products?filter[low_stock]=true&filter[status]=active")).
		Actions(
			gallery.NewAction("restock").
				Label(fmt.Sprintf("Restock to %d", restockTarget)).
				Icon(icons.PackagePlus).
				Confirm("Restock every low product?", fmt.Sprintf("Each product below %d units is brought up to %d.", database.LowStockThreshold, restockTarget)).
				Callback(func(ctx *gallery.ActionCtx) error {
					low := lowStock(ctx.Request.Context())
					for _, p := range low {
						if err := database.DB.WithContext(ctx.Request.Context()).
							Model(&p).
							Update("stock", restockTarget).Error; err != nil {
							return err
						}
					}
					database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "stock", fmt.Sprintf("Restocked %d low products to %d units", len(low), restockTarget), "/admin/products")
					notify.StockChanged(ctx.Request.Context())
					ctx.Refresh(refresh...)
					toast(ctx, fmt.Sprintf("Restocked %d products", len(low)), "Nothing is below its reorder point now.", gallery.ToneSuccess)
					return nil // the callout's HiddenFn is now true, so it disappears
				}),
		).
		SpanFull()
}

// Shipping //

// carrierTracker shows each carrier's recent shipments as coloured blocks.
func carrierTracker() *gallery.Tracker {
	return gallery.NewTracker("carriers").
		Title("Carriers").
		Description("Each carrier's last 24 shipments, oldest at the left. Hover a block for the order.").
		Icon(icons.Truck).
		TracksFn(func(ctx gallery.Ctx) []gallery.Track {
			var carriers []string
			db(ctx).
				Model(&database.Shipment{}).
				Distinct().
				Order("carrier").
				Pluck("carrier", &carriers)
			tracks := make([]gallery.Track, 0, len(carriers))
			for _, carrier := range carriers {
				var shipments []database.Shipment
				db(ctx).
					Preload("Order").
					Where("carrier = ?", carrier).
					Order("shipped_at DESC, id DESC").
					Limit(24).
					Find(&shipments)
				sort.Slice(shipments, func(i, j int) bool { return shipments[i].ShippedAt.Before(shipments[j].ShippedAt) })
				blocks := make([]gallery.Block, 0, 24)
				for range 24 - len(shipments) {
					blocks = append(blocks, gallery.NewBlock(gallery.ToneNeutral, "No shipment"))
				}
				delivered := 0
				for _, s := range shipments {
					tone, state := gallery.ToneInfo, "in transit"
					switch s.Status {
					case "delivered":
						tone, state = gallery.ToneSuccess, "delivered"
						delivered++
					case "pending":
						tone, state = gallery.ToneWarning, "waiting for pickup"
					}
					blocks = append(blocks, gallery.NewBlock(tone, fmt.Sprintf("%s · %s · %s", s.Order.OrderNumber, s.ShippedAt.Format("2 Jan 15:04"), state)))
				}
				tracks = append(tracks, gallery.NewTrack(carrier, blocks...).
					WithSummary(fmt.Sprintf("%d of %d delivered", delivered, len(shipments))))
			}
			return tracks
		}).
		Range("Older", "Latest").
		Poll(10 * time.Second).
		Span(spanTwo)
}

// The tour //

// tourChecklist ticks off things to try as the signed-in user does them,
// read from the activity log and the deliveries they received.
func tourChecklist() *gallery.Checklist {
	return gallery.NewChecklist("tour").
		Title("Try the store").
		Description("Ticks itself off as you go.").
		Icon(icons.ListChecks).
		TasksFn(func(ctx gallery.Ctx) []gallery.Task {
			me := database.ActorName(ctx)
			did := func(kind, pattern string) bool {
				var n int64
				db(ctx).
					Model(&database.Activity{}).
					Where("actor = ? AND kind = ? AND message LIKE ?", me, kind, pattern).
					Count(&n)
				return n > 0
			}
			var received int64
			db(ctx).
				Model(&database.Delivery{}).
				Where("received_by = ?", me).
				Count(&received)
			return []gallery.Task{
				gallery.NewTask("Release an order to the floor", did("order", "Released %") || did("order", "Moved % to processing")).
					WithDescription("Open a pending order and press Release on its journey.").
					WithAction("Open the queue", "/admin/orders?filter[status]=pending"),
				gallery.NewTask("Edit a product", did("catalogue", "Product %")).
					WithDescription("Add a specification with the key-value field.").
					WithAction("Edit Laptop Pro", "/admin/products/1/edit"),
				gallery.NewTask("Receive a delivery", received > 0).
					WithDescription("Upload a sample delivery note and check its preview.").
					WithAction("Receive stock", "/admin/receive"),
				gallery.NewTask("Link a product to a supplier", did("stock", "Linked %")).
					WithDescription("Many-to-many, from the supplier's page.").
					WithAction("Open a supplier", "/admin/suppliers/1/view"),
				gallery.NewTask("Create an order", did("order", "Created order %")).
					WithDescription("Three steps, with live line totals.").
					WithAction("Create one", "/admin/orders/create"),
			}
		}).
		Span(spanOne)
}

// activityHeatmap shades each day by how much happened in the store.
func activityHeatmap() *gallery.Heatmap {
	return gallery.NewHeatmap("busy-days").
		Title("Busy days").
		Description("Store activity per day, over the last six months.").
		Icon(icons.CalendarDays).
		Unit("events").
		Weeks(26).
		DaysFn(func(ctx gallery.Ctx) []gallery.DayValue {
			var entries []database.Activity
			db(ctx).
				Select("at").
				Where("at >= ?", time.Now().AddDate(0, 0, -7*26)).
				Find(&entries)
			counts := map[time.Time]float64{}
			for _, a := range entries {
				counts[midnight(a.At.Local())]++
			}
			days := make([]gallery.DayValue, 0, len(counts))
			for day, n := range counts {
				days = append(days, gallery.DayValue{Date: day, Value: n})
			}
			return days
		}).
		Span(spanTwo)
}

// storeShortcuts are tiles to the next places to go, with live badges.
func storeShortcuts() *gallery.QuickLinks {
	return gallery.NewQuickLinks("shortcuts").
		Label("Jump in").
		ShortcutsFn(func(ctx gallery.Ctx) []gallery.Shortcut {
			var pending, shipped int64
			db(ctx).
				Model(&database.Order{}).
				Where("status = ?", "pending").
				Count(&pending)
			db(ctx).
				Model(&database.Order{}).
				Where("status = ?", "shipped").
				Count(&shipped)
			queue := gallery.NewShortcut("Order queue", "/admin/orders?filter[status]=pending").
				WithIcon(icons.Inbox, gallery.TonePrimary).
				WithDescription("Release orders to the floor")
			if pending > 0 {
				queue = queue.WithBadge(gallery.NewBadge(fmt.Sprintf("%d pending", pending), gallery.ToneWarning))
			}
			transit := gallery.NewShortcut("On their way", "/admin/orders?filter[status]=shipped").
				WithIcon(icons.Truck, gallery.ToneSuccess).
				WithDescription("Shipments and tracking")
			if shipped > 0 {
				transit = transit.WithBadge(gallery.NewBadge(fmt.Sprintf("%d in transit", shipped), gallery.ToneSuccess))
			}
			return []gallery.Shortcut{
				queue,
				transit,
				gallery.NewShortcut("Receive stock", "/admin/receive").
					WithIcon(icons.PackagePlus, gallery.ToneInfo).
					WithDescription("Upload and check a delivery note"),
				gallery.NewShortcut("Control room", "/admin/control-room").
					WithIcon(icons.LayoutGrid, gallery.ToneWarning).
					WithDescription("Arrange your own dashboard"),
			}
		}).
		SpanFull()
}

// toast shows a notification to the user who pressed a widget's button.
func toast(ctx *gallery.ActionCtx, title, description string, tone gallery.Tone) {
	n := notification.New(title).
		Description(description)
	switch tone {
	case gallery.ToneSuccess:
		n.Success()
	case gallery.ToneWarning:
		n.Warning()
	default:
		n.Info()
	}
	n.Send(ctx)
}

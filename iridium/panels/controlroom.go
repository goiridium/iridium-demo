package panels

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/activity"
	"github.com/goiridium/iridium-demo/iridium/pages/fulfilment"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/resources/orders"
	"github.com/goiridium/iridium-demo/iridium/resources/products"
	"github.com/goiridium/iridium-demo/iridium/widgets"
	"github.com/goiridium/iridium-icons/icon/icons"
	layoutmgr "github.com/goiridium/iridium-layout-manager"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/widget/tablewidget"
)

// NewControlRoom is a multiview built with the iridium_layout_manager
// plugin: each user picks which widgets to show, drags them into order,
// resizes them and spreads them over several pages. The live tables keep
// updating inside it. A new session starts from the arrangement in
// defaultControlRoom; changes are kept in the user's session.
func NewControlRoom() *layoutmgr.LayoutManagerPage {
	return layoutmgr.NewLayoutManagerPage("Control room", "control-room").
		NavGroup("Operations").
		NavIcon(icons.LayoutGrid).
		NavOrder(1).
		Description("Your own arrangement of live widgets. Unlock it to add, drag, resize or remove them.").
		HeaderComponents(preview.Button("control-room")).
		ContentSize(enum.PageSize12Xl).
		// Three columns, and one on phones.
		GridColumns(map[string]int{"xs": 1, "sm": 3}).
		LayoutCount(3).
		Blocks(
			layoutmgr.WidgetBlock("stats", "Store statistics", widgets.NewStatWidget()),
			layoutmgr.DynamicBlock("attention", "Needs attention", func(_ http.ResponseWriter, r *http.Request) templ.Component {
				return attention(r.Context())
			}),
			layoutmgr.WidgetBlock("floor", "Fulfilment floor (live)", tablewidget.New("floor-benches", fulfilment.BenchTable()).
				Label("Fulfilment floor")),
			layoutmgr.WidgetBlock("activity", "Latest activity (live)", activity.TableWidget("activity-feed", activity.LatestTable()).
				Label("Latest activity")),
			layoutmgr.WidgetBlock("recent-orders", "Recent orders (live)", orders.TableWidget("recent-orders", orders.RecentOrdersTable()).
				Label("Recent orders")),
			layoutmgr.WidgetBlock("low-stock", "Low stock (live)", products.TableWidget("low-stock", products.LowStockTable()).
				Label("Low stock")),
			layoutmgr.WidgetBlock("pipeline", "Order pipeline chart", NewOrderStatusChart()),
			layoutmgr.WidgetBlock("categories", "Products by category chart", NewCategoryChart()),
			layoutmgr.WidgetBlock("trend", "Orders placed chart", NewOrdersTrendChart()),
		).
		LoadHook(func(*http.Request) (layoutmgr.LayoutState, error) {
			return defaultControlRoom(), nil
		})
}

// defaultControlRoom is the arrangement a new session starts from: live
// operations on the first page, trends on the second.
func defaultControlRoom() layoutmgr.LayoutState {
	block := func(kind string, cols int) layoutmgr.Block {
		return layoutmgr.Block{ID: "default-" + kind, Type: kind, Cols: cols}
	}
	return layoutmgr.LayoutState{Layouts: []layoutmgr.Layout{
		{Blocks: []layoutmgr.Block{
			block("stats", 3), block("floor", 2), block("attention", 1),
			block("activity", 2), block("low-stock", 1),
		}},
		{Blocks: []layoutmgr.Block{
			block("pipeline", 1), block("trend", 2), block("recent-orders", 3),
		}},
	}}
}

// attention is a block that reads the database each time it renders. Its
// heading matches the table widgets' so the cards in a row line up.
func attention(ctx context.Context) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		var pending, processing, low int64
		database.DB.WithContext(ctx).
			Model(&database.Order{}).
			Where("status = ?", "pending").
			Count(&pending)
		database.DB.WithContext(ctx).
			Model(&database.Order{}).
			Where("status = ?", "processing").
			Count(&processing)
		database.DB.WithContext(ctx).
			Model(&database.Product{}).
			Where("status = ? AND stock < ?", "active", database.LowStockThreshold).
			Count(&low)
		_, err := fmt.Fprintf(w, `<div><h2 class="ir-widget-heading">Needs attention</h2><div class="demo-callout"><dl><div><dt>Pending</dt><dd>%d</dd></div><div><dt>On the floor</dt><dd>%d</dd></div><div><dt>Low stock</dt><dd>%d</dd></div></dl><p><a class="demo-inline-link" href="/admin/orders?filter[status]=pending">Open the order queue</a> · <a class="demo-inline-link" href="/admin/receive">Receive stock</a></p></div></div>`, pending, processing, low)
		return err
	})
}

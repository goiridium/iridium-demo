package panels

import (
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/resources/orders"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewDashboard() pages.IPanelPage {
	createAction := page.NewHeaderAction[any]("create-order").
		Label("Create Order").
		Callback(func(ctx *ctxpanel.PanelPage) error {
			ctx.Redirect("/orders/create")
			return nil
		}).
		Icon(icons.Plus)

	return pages.NewCustomPanelPage("Overview", "/{$}").
		Title("Overview").
		NavOrder(0).
		Description("Orders, inventory, and the people who keep it all moving.").
		NavGroup("Store").
		NavIcon(icons.LayoutDashboard).
		HeaderActions(createAction).
		HeaderComponents(preview.Button("dashboard")).
		Content(storeOverview()).
		ContentSize(enum.PageSize12Xl).
		// The dashboard below the welcome: widgets from the widget gallery
		// plugin, with Iridium's own charts and a live table.
		FooterColumns(map[string]int{"xs": 1, "md": 2, "xl": 3}).
		FooterWidgets(append(overviewWidgets(),
			NewCategoryChart(),
			NewOrdersTrendChart().
				SpanFull(),
			storeShortcuts(),
			orders.TableWidget("recent-orders", orders.RecentOrdersTable()).
				Label("Recent orders · live").
				SpanFull(),
		)...)
}

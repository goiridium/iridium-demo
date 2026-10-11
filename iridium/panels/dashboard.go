package panels

import (
	"github.com/iridiumgo/iridium-demo/iridium/pages/activity"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-demo/iridium/resources/orders"
	"github.com/iridiumgo/iridium-demo/iridium/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewDashboard() panelPage.IPanelPage {
	createAction := page.NewHeaderActionResolvable[any]("create-order").
		Label("Create Order").
		Callback(func(ctx *ctxPanel.PanelPage) error {
			ctx.HXRedirect("/orders/create")
			return nil
		}).
		Icon(icons.Plus)

	return panel.NewCustomPanelPage("Overview", "/{$}").
		Title("Overview").
		NavigationOrder(0).
		Description("Orders, inventory, and the people who keep it all moving.").
		NavigationGroup("Store").
		NavigationIcon(icons.LayoutDashboard).
		HeaderActions(createAction).
		HeaderComponents(preview.Button("dashboard")).
		Content(storeOverview()).ContentSize(enum.PageSize12Xl).
		HeaderWidgets(
			widgets.NewStatWidget(),
		).
		FooterColumns(map[string]int{"xs": 1, "lg": 2}).
		FooterWidgets(
			NewOrderStatusChart(),
			NewCategoryChart(),
			NewOrdersTrendChart().SpanFull(),
			orders.TableWidget("recent-orders", orders.RecentOrdersTable()).
				Label("Recent orders · live").
				SpanFull(),
			activity.TableWidget("latest-activity", activity.LatestTable()).
				Label("Latest activity · live").
				SpanFull(),
		)
}

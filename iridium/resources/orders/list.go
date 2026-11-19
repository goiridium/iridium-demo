package orders

import (
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-demo/iridium/resources/orders/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
)

func NewListPage() pages.IPanelPage {
	t := GetOrderTable()
	return PanelTablePage("", t).
		HeaderComponents(preview.Button("orders-list")).
		Title("Orders").
		Description("The order queue. Advance a status, filter by customer and watch toasts carry action buttons.").
		HeaderWidgets(widgets.NewOrderStats()).
		HeaderActions(
			Action("create").
				Label("Create Order").
				Icon(icons.Plus).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.Redirect("/orders/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).
		ContentSize(enum.PageSize12Xl)
}

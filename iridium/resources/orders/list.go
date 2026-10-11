package orders

import (
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-demo/iridium/resources/orders/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewListPage() panelPage.IPanelPage {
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
					ctx.HXRedirect("/orders/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).ContentSize(enum.PageSize12Xl)
}

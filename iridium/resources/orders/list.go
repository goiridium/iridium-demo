package orders

import (
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/resources/orders/widgets"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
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
				Callback(func(ctx *ctxpanel.PanelPage) error {
					ctx.Redirect("/orders/create")
					return nil
				}),
		).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPage) bool {
			return true
		})).
		ContentSize(enum.PageSize12Xl)
}

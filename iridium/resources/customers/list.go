package customers

import (
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-demo/iridium/resources/customers/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewListPage() panelPage.IPanelPage {
	t := GetCustomerTable()
	return PanelTablePage("", t).
		HeaderComponents(preview.Button("customers-list")).
		Title("Customers").
		Description("Search the customer base, filter by tier and open a customer to see their orders.").
		HeaderWidgets(widgets.NewCustomerStats()).
		HeaderActions(
			Action("create").
				Label("Create Customer").
				Icon(icons.Plus).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/customers/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).ContentSize(enum.PageSize10Xl)
}

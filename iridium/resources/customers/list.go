package customers

import (
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/resources/customers/widgets"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewListPage() pages.IPanelPage {
	t := GetCustomerTable()
	return PanelTablePage("", t).
		HeaderComponents(preview.Button("customers-list")).
		Title("Customers").
		Description("Search the customer base, filter by tier and open a customer to see their orders.").
		HeaderWidgets(widgets.NewCustomerStats()).
		HeaderActions(
			// Create in a modal over the table; the icon beside it opens the full page.
			Action("create").
				Label("New Customer").
				Icon(icons.Plus).
				ModalTitle("New customer").
				ModalDescription("Saved customers appear in the table straight away.").
				ModalLG().
				ModalForm(customerModalForm("created")),
			Action("create-page").
				Label("").
				Tooltip("Open the full-page form").
				Outline().
				Attributes(map[string]any{"aria-label": "Open the full-page form"}).
				Icon(icons.Maximize2).
				Callback(func(ctx *ctxpanel.PanelPage) error {
					ctx.Redirect("/customers/create")
					return nil
				}),
		).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPage) bool {
			return true
		})).
		ContentSize(enum.PageSize10Xl)
}

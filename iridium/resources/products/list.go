package products

import (
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-demo/iridium/resources/products/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewListPage() panelPage.IPanelPage {
	t := GetProductTable()
	return PanelTablePage("", t).
		HeaderComponents(preview.Button("products-list")).
		Title("Products").
		Description("Catalogue, stock and pricing. Inline-edit a status, filter by category, restock and archive.").
		HeaderWidgets(widgets.NewProductStats()).
		HeaderActions(
			// Create in a modal over the table; the icon beside it opens the full page.
			Action("create").
				Label("New Product").
				Icon(icons.Plus).
				ModalTitle("New product").
				ModalDescription("The margin panel and SKU check work here just as on the full page.").
				ModalXL().
				ModalForm(productModalForm("created")),
			Action("create-page").
				Label("").Tooltip("Open the full-page form").Outline().
				Attributes(map[string]any{"aria-label": "Open the full-page form"}).
				Icon(icons.Maximize2).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/products/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).ContentSize(enum.PageSize12Xl)
}

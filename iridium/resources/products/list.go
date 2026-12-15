package products

import (
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/resources/products/widgets"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewListPage() pages.IPanelPage {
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
				ModalDescription("The margin panel and SKU check work as on the full edit page.").
				ModalXL().
				ModalForm(productModalForm("created")),
			Action("create-page").
				Label("").
				Tooltip("Open the full-page form").
				Outline().
				Attributes(map[string]any{"aria-label": "Open the full-page form"}).
				Icon(icons.Maximize2).
				Callback(func(ctx *ctxpanel.PanelPage) error {
					ctx.Redirect("/products/create")
					return nil
				}),
		).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPage) bool {
			return true
		})).
		ContentSize(enum.PageSize12Xl)
}

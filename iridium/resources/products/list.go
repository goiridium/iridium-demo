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
			Action("create").
				Label("Create Product").
				Icon(icons.Plus).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/products/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).ContentSize(enum.PageSize12Xl)
}

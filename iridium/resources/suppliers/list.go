package suppliers

import (
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewListPage() panelPage.IPanelPage {
	return PanelTablePage("", GetSupplierTable()).
		HeaderComponents(preview.Button("suppliers-list")).
		Title("Suppliers").
		Description("Who we buy from. Each supplier links to many products, and each product can have many suppliers.").
		HeaderActions(
			Action("create").
				Label("Add Supplier").
				Icon(icons.Plus).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/suppliers/create")
					return nil
				}),
		).
		ContentSize(enum.PageSize12Xl)
}

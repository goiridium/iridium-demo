package suppliers

import (
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewListPage() pages.IPanelPage {
	return PanelTablePage("", GetSupplierTable()).
		HeaderComponents(preview.Button("suppliers-list")).
		Title("Suppliers").
		Description("Who we buy from. Each supplier links to many products, and each product can have many suppliers.").
		HeaderActions(
			Action("create").
				Label("Add Supplier").
				Icon(icons.Plus).
				Callback(func(ctx *ctxpanel.PanelPage) error {
					ctx.Redirect("/suppliers/create")
					return nil
				}),
		).
		ContentSize(enum.PageSize12Xl)
}

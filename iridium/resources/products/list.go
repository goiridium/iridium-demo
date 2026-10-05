package products

import (
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewListPage() panelPage.IPanelPage {
	t := GetProductTable()
	return PanelTablePage("", t).
		Title("Products Overview").
		Description("A list of your products.").
		HeaderActions(
			Action("create").
				Label("Create Product").
				Icon(icons.Hammer).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/products/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).ContentSize(enum.PageSize12Xl)
}

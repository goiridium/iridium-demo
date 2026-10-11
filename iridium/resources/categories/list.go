package categories

import (
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewListPage() panelPage.IPanelPage {
	t := GetCategoryTable()
	return PanelTablePage("", t).
		HeaderComponents(preview.Button("categories-list")).
		Title("Categories").
		Description("A self-referential tree: categories can nest under a parent. Filter by root or parent.").
		HeaderActions(
			Action("create").
				Label("Create Category").
				Icon(icons.Plus).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					ctx.HXRedirect("/categories/create")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return true
		}).ContentSize(enum.PageSize8Xl)
}

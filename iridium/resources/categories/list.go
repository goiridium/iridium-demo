package categories

import (
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewListPage() pages.IPanelPage {
	t := GetCategoryTable()
	return PanelTablePage("", t).
		HeaderComponents(preview.Button("categories-list")).
		Title("Categories").
		Description("A self-referential tree: categories can nest under a parent. Filter by root or parent.").
		HeaderActions(
			Action("create").
				Label("Create Category").
				Icon(icons.Plus).
				Callback(func(ctx *ctxpanel.PanelPage) error {
					ctx.Redirect("/categories/create")
					return nil
				}),
		).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPage) bool {
			return true
		})).
		ContentSize(enum.PageSize8Xl)
}

package categories

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewCreatePage() panelPage.IPanelPage {
	f := GetCategoryForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Category]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Category created").Type(notification.Success).Send(ctx)
		return nil
	})
	return PanelFormPage("create", f).
		// Reached from the list page's header action, so it stays out of the sidebar.
		NavigationHidden().
		HeaderComponents(preview.Button("categories-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Create Category").
		ContentSize(enum.PageSize6Xl)
}

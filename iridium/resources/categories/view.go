package categories

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewViewPage() panelPage.IPanelPage {
	driver := gormdriver.Get[database.Category]()
	f := GetCategoryForm()
	return PanelFormRecordPage("view", f.Disabled()).
		HeaderComponents(preview.Button("categories-view")).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Category]) string {
			return ctx.Model.Name
		}).
		HeaderActions(
			RecordAction("edit", driver).
				Label("Edit").
				Icon(icons.Pencil).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Category]) error {
					ctx.HXRedirect(fmt.Sprintf("/categories/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("delete-category", driver).
				Can(func(ctx *ctxPanel.PanelPageRecord[database.Category]) bool { return database.IsAdminContext(ctx) }).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				Label("Delete Category").
				RequiresConfirmation().ConfirmationTitle("Delete Category").
				HiddenFn(func(ctx *ctxPanel.PanelPageRecord[database.Category]) bool {
					return !database.IsAdminContext(ctx)
				}).
				Callback(func(ctx *ctxPanel.PanelPageRecord[database.Category]) error {
					var products, children int64
					if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Product{}).Where("category_id = ?", ctx.Model.ID).Count(&products).Error; err != nil {
						return err
					}
					if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Category{}).Where("parent_id = ?", ctx.Model.ID).Count(&children).Error; err != nil {
						return err
					}
					if products+children > 0 {
						notification.New("This category is still in use").Description("Move its products and child categories before deleting it.").Type(notification.Warning).Send(ctx)
						return nil
					}
					if err := driver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Deleted " + ctx.Model.Name).Type(notification.Success).Send(ctx)
					ctx.HXRedirect("/categories")
					return nil
				}),
		).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.Category]) bool {
			return true
		}).
		ContentSize(enum.PageSize6Xl)
}

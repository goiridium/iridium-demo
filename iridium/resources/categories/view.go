package categories

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewViewPage() pages.IPanelPage {
	driver := gormdriver.New[database.Category](database.DB)
	return PanelFormRecordPage("view", CategoryDetails()).
		HeaderComponents(preview.Button("categories-view")).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.Category]) (string, error) {
			return ctx.Model.Name, nil
		}).
		HeaderActions(
			RecordAction("edit", driver).
				Label("Edit").
				Icon(icons.Pencil).
				Callback(func(ctx *ctxpanel.PanelPageRecord[database.Category]) error {
					ctx.Redirect(fmt.Sprintf("/categories/%d/edit", ctx.Model.ID))
					return nil
				}),
			RecordAction("delete-category", driver).
				Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.Category]) bool { return database.IsAdminContext(ctx) })).
				Icon(icons.Trash).
				Style(config.ButtonStyleDestructive).
				Label("Delete Category").
				RequiresConfirmation().
				ConfirmationTitle("Delete Category").
				HiddenFn(func(ctx *ctxpanel.PanelPageRecord[database.Category]) (bool, error) {
					return !database.IsAdminContext(ctx), nil
				}).
				Callback(func(ctx *ctxpanel.PanelPageRecord[database.Category]) error {
					var products, children int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Product{}).
						Where("category_id = ?", ctx.Model.ID).
						Count(&products).Error; err != nil {
						return err
					}
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Category{}).
						Where("parent_id = ?", ctx.Model.ID).
						Count(&children).Error; err != nil {
						return err
					}
					if products+children > 0 {
						notification.New("This category is still in use").
							Description("Move its products and child categories before deleting it.").
							Type(notification.Warning).
							Send(ctx)
						return nil
					}
					if err := driver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Deleted " + ctx.Model.Name).
						Type(notification.Success).
						Send(ctx)
					ctx.Redirect("/categories")
					return nil
				}),
		).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.Category]) bool {
			return true
		})).
		ContentSize(enum.PageSize6Xl)
}

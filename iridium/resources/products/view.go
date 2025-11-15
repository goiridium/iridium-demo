package products

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewViewPage() page.IPanelPage {

	d := drivers.NewGormDriver[database.Product](database.DB)
	return panel.NewPanelFormRecordPage[database.Product]("view", "/{id}/view", GetProductForm(), d).
		TitleFn(func(ctx *context.PanelPageRecordContext[database.Product]) string {
			return "View Appointment #" + ctx.Model.Name
		}).
		DataCallback(func(ctx *context.FormSubmitContext[database.Product]) (url.Values, error) {
			if ctx.Model == nil {
				return url.Values{}, errors.New("model is nil")
			}
			data, err := form.ParseTypeToValues[database.Product](*ctx.Model)
			if err != nil {
				return url.Values{}, err
			}
			return data, nil
		}).
		HeaderActions(
			actions.NewRecordActionResolvable[database.Product]("edit").
				Icon(icons.Pencil).
				LabelFn(func(ctx *context.PanelPageRecordContext[database.Product]) string {
					return "Edit " + ctx.Model.Name
				}).
				Callback(func(ctx *context.PanelPageRecordContext[database.Product]) {
					ctx.HXRedirect(fmt.Sprintf("/products/%d/edit", ctx.Model.ID))
				}),
		).
		CanAccess(func(ctx *context.PanelPageRecordContext[database.Product]) bool {
			//return gate.Can(ctx, "view", ctx.Model)
			return true
		}).
		ContentSize(enum.PageSize12Xl)

}

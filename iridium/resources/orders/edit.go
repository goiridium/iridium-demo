package orders

import (
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/notify"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewEditPage() pages.IPanelPage {
	f := GetOrderForm()
	f.Action(func(ctx *ctxform.FormSubmit[database.Order]) error {
		draft, err := ctx.FormModel()
		if err != nil {
			return err
		}
		if draft.Status == "cancelled" && !database.IsAdminContext(ctx) {
			notification.New("Only administrators can cancel orders").
				Type(notification.Warning).
				Send(ctx)
			return nil
		}
		model, err := ctx.Save()
		if err != nil {
			return err
		}
		notification.New("Order " + model.OrderNumber + " updated").
			Type(notification.Success).
			Actions(notification.Invoke(notify.ViewOrder, model.ID)).
			Send(ctx)
		return nil
	})
	return PanelFormRecordPage("edit", f).
		HeaderComponents(preview.Button("orders-edit")).
		Operation(enum.FormOperationEdit.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.Order]) (string, error) {
			return "Edit " + ctx.Model.OrderNumber, nil
		}).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.Order]) bool {
			return true
		})).
		ContentSize(enum.PageSize8Xl)
}

package orders

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/notify"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewEditPage() panelPage.IPanelPage {
	f := GetOrderForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Order]) error {
		draft, err := ctx.FormModel()
		if err != nil {
			return err
		}
		if draft.Status == "cancelled" && !database.IsAdminContext(ctx) {
			notification.New("Only administrators can cancel orders").Type(notification.Warning).Send(ctx)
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
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Order]) string {
			return "Edit " + ctx.Model.OrderNumber
		}).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.Order]) bool {
			return true
		}).
		ContentSize(enum.PageSize8Xl)
}

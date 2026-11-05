package orders

import (
	"fmt"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/notify"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewCreatePage() panelPage.IPanelPage {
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
		notification.New("Order " + model.OrderNumber + " placed").
			Description("The order total was derived from its line items.").
			Type(notification.Success).
			Actions(notification.Invoke(notify.ViewOrder, model.ID)).
			Send(ctx)
		if iu, ok := ctx.User(); ok {
			notification.New("New order "+model.OrderNumber).Description("Ready for the order queue.").Type(notification.Info).
				Actions(notification.Invoke(notify.ViewOrder, model.ID), notification.Invoke(notify.MarkProcessing, model.ID)).Persist(iu)
		}
		database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "order", fmt.Sprintf("Created order %s ($%.2f)", model.OrderNumber, model.Total), fmt.Sprintf("/admin/orders/%d/view", model.ID))
		notify.OrdersChanged()
		ctx.HXRedirect(fmt.Sprintf("/orders/%d/view", model.ID))
		return nil
	})
	return PanelFormPage("create", f).
		// Reached from the list page's header action, so it stays out of the sidebar.
		NavigationHidden().
		HeaderComponents(preview.Button("orders-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Create Order").
		Description("A three-step wizard: customer, line items and fulfilment.").
		ContentSize(enum.PageSize8Xl)
}

package shipments

import (
	"fmt"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewShipmentCreatePage() *panel.PanelFormPage[database.Shipment] {
	f := ShipmentFormForOrder()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Shipment]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Shipment added").Type(notification.Success).Send(ctx)
		ctx.HXRedirect(fmt.Sprintf("/orders/%s/view", ctx.Param("order")))
		return nil
	})
	return PanelFormPage("create", f).
		// Reached from the list page's header action, so it stays out of the sidebar.
		NavigationHidden().
		HeaderComponents(preview.Button("shipments-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Add Shipment").
		Description("Tracking and delivery details for this order.").
		ContentSize(enum.PageSize6Xl)
}

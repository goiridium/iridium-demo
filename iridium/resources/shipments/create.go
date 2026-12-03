package shipments

import (
	"fmt"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewShipmentCreatePage() *pages.PanelFormPage[database.Shipment] {
	f := ShipmentFormForOrder()
	f.Action(func(ctx *ctxform.FormSubmit[database.Shipment]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Shipment added").
			Type(notification.Success).
			Send(ctx)
		ctx.Redirect(fmt.Sprintf("/orders/%s/view", ctx.Param("order")))
		return nil
	})
	return PanelFormPage("create", f).
		// Reached from the list page's header action, so it stays out of the sidebar.
		NavHidden().
		HeaderComponents(preview.Button("shipments-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Add Shipment").
		Description("Tracking and delivery details for this order.").
		ContentSize(enum.PageSize6Xl)
}

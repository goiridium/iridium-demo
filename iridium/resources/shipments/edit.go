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

func NewShipmentEditPage() *panel.PanelFormRecordPage[database.Shipment] {
	f := ShipmentFormForOrder()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Shipment]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Shipment updated").Type(notification.Success).Send(ctx)
		ctx.HXRedirect(fmt.Sprintf("/orders/%s/view", ctx.Param("order")))
		return nil
	})
	return PanelFormRecordPage("edit", f).
		HeaderComponents(preview.Button("shipments-edit")).
		RecordParam("shipment").
		Operation(enum.FormOperationEdit.String()).
		Title("Edit Shipment").
		ContentSize(enum.PageSize6Xl)
}

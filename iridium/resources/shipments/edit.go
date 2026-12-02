package shipments

import (
	"fmt"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewShipmentEditPage() *pages.PanelFormRecordPage[database.Shipment] {
	f := ShipmentFormForOrder()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Shipment]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Shipment updated").
			Type(notification.Success).
			Send(ctx)
		ctx.Redirect(fmt.Sprintf("/orders/%s/view", ctx.Param("order")))
		return nil
	})
	return PanelFormRecordPage("edit", f).
		HeaderComponents(preview.Button("shipments-edit")).
		RecordParam("shipment").
		Operation(enum.FormOperationEdit.String()).
		Title("Edit Shipment").
		ContentSize(enum.PageSize6Xl)
}

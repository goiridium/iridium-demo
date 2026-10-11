package suppliers

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewEditPage() panelPage.IPanelPage {
	f := GetSupplierForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Supplier]) error {
		supplier, err := ctx.Save()
		if err != nil {
			return err
		}
		notification.New("Supplier updated").Success().Send(ctx)
		database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "stock", "Updated supplier "+supplier.Name, fmt.Sprintf("/admin/suppliers/%d/view", supplier.ID))
		return nil
	})
	return PanelFormRecordPage("edit", f).
		HeaderComponents(preview.Button("suppliers-edit")).
		RecordParam("supplier").
		Operation(enum.FormOperationEdit.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Supplier]) string {
			return "Edit " + ctx.Model.Name
		}).
		ContentSize(enum.PageSize8Xl)
}

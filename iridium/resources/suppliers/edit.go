package suppliers

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewEditPage() pages.IPanelPage {
	f := GetSupplierForm()
	f.Action(func(ctx *ctxform.FormSubmit[database.Supplier]) error {
		supplier, err := ctx.Save()
		if err != nil {
			return err
		}
		notification.New("Supplier updated").
			Success().
			Send(ctx)
		database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "stock", "Updated supplier "+supplier.Name, fmt.Sprintf("/admin/suppliers/%d/view", supplier.ID))
		return nil
	})
	return PanelFormRecordPage("edit", f).
		HeaderComponents(preview.Button("suppliers-edit")).
		RecordParam("supplier").
		Operation(enum.FormOperationEdit.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.Supplier]) (string, error) {
			return "Edit " + ctx.Model.Name, nil
		}).
		ContentSize(enum.PageSize8Xl)
}

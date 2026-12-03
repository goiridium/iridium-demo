package suppliers

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewCreatePage() pages.IPanelPage {
	f := GetSupplierForm()
	f.Action(func(ctx *ctxform.FormSubmit[database.Supplier]) error {
		supplier, err := ctx.Save()
		if err != nil {
			return err
		}
		notification.New("Supplier added").
			Description("Link the products " + supplier.Name + " provides from its page.").
			Success().
			Send(ctx)
		database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "stock", "Added supplier "+supplier.Name, fmt.Sprintf("/admin/suppliers/%d/view", supplier.ID))
		ctx.Redirect(fmt.Sprintf("/suppliers/%d/view", supplier.ID))
		return nil
	})
	return PanelFormPage("create", f).
		// Reached from the list page's header action, so it stays out of the sidebar.
		NavHidden().
		HeaderComponents(preview.Button("suppliers-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Add Supplier").
		Description("Fields validate as you type: try a lead time over 21 days, or a low rating with Preferred switched on.").
		ContentSize(enum.PageSize8Xl)
}

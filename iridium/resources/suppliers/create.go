package suppliers

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewCreatePage() panelPage.IPanelPage {
	f := GetSupplierForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Supplier]) error {
		supplier, err := ctx.Save()
		if err != nil {
			return err
		}
		notification.New("Supplier added").Description("Link the products " + supplier.Name + " provides from its page.").Success().Send(ctx)
		database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "stock", "Added supplier "+supplier.Name, fmt.Sprintf("/admin/suppliers/%d/view", supplier.ID))
		ctx.HXRedirect(fmt.Sprintf("/suppliers/%d/view", supplier.ID))
		return nil
	})
	return PanelFormPage("create", f).
		// Reached from the list page's header action, so it stays out of the sidebar.
		NavigationHidden().
		HeaderComponents(preview.Button("suppliers-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Add Supplier").
		Description("Fields validate as you type: try a lead time over 21 days, or a low rating with Preferred switched on.").
		ContentSize(enum.PageSize8Xl)
}

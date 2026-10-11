package customers

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewEditPage() panelPage.IPanelPage {
	f := GetCustomerForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Customer]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Customer updated").Type(notification.Success).Send(ctx)
		return nil
	})
	return PanelFormRecordPage("edit", f).
		HeaderComponents(preview.Button("customers-edit")).
		Operation(enum.FormOperationEdit.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Customer]) string {
			return "Edit " + ctx.Model.Name
		}).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.Customer]) bool {
			return true
		}).
		ContentSize(enum.PageSize8Xl)
}

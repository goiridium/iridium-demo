package customers

import (
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewEditPage() pages.IPanelPage {
	f := GetCustomerForm()
	f.Action(func(ctx *ctxform.FormSubmit[database.Customer]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Customer updated").
			Type(notification.Success).
			Send(ctx)
		return nil
	})
	return PanelFormRecordPage("edit", f).
		HeaderComponents(preview.Button("customers-edit")).
		Operation(enum.FormOperationEdit.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[database.Customer]) (string, error) {
			return "Edit " + ctx.Model.Name, nil
		}).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPageRecord[database.Customer]) bool {
			return true
		})).
		ContentSize(enum.PageSize8Xl)
}

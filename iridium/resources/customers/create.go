package customers

import (
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
)

func NewCreatePage() pages.IPanelPage {
	f := GetCustomerForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Customer]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Customer created").
			Type(notification.Success).
			Send(ctx)
		return nil
	})
	return PanelFormPage("create", f).
		// Reached from the list page's header action, so it stays out of the sidebar.
		NavHidden().
		HeaderComponents(preview.Button("customers-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Create Customer").
		ContentSize(enum.PageSize8Xl)
}

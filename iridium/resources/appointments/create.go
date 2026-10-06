package appointments

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewCreatePage() panelPage.IPanelPage {
	f := GetAppointmentForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Appointment]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Created appointment!").
			Send(ctx)
		return nil
	})
	return PanelFormPage("create", f).
		HeaderComponents(preview.Button("appointments-create")).
		Operation(enum.FormOperationCreate.String()).
		Title("Create Appointment").
		ContentSize(enum.PageSize6Xl)
}

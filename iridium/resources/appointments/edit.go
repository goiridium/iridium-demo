package appointments

import (
	"fmt"
	"github.com/iridiumgo/iridium-demo/iridium/preview"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/notification"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewEditPage() panelPage.IPanelPage {
	f := GetAppointmentForm()
	f.Action(func(ctx *ctxForm.FormSubmit[database.Appointment]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		notification.New("Updated appointment!").
			Send(ctx)
		return nil
	})
	return PanelFormRecordPage("edit", f).
		HeaderComponents(preview.Button("appointments-edit")).
		Operation(enum.FormOperationEdit.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[database.Appointment]) string {
			return "Edit Appointment #" + fmt.Sprint(ctx.Model.ID)
		}).
		CanAccess(func(ctx *ctxPanel.PanelPageRecord[database.Appointment]) bool {
			return true
		}).
		ContentSize(enum.PageSize6Xl)
}

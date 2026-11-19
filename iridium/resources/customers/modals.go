package customers

import (
	"fmt"

	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/notification"
	"github.com/iridiumgo/iridium-demo/database"
)

// customerModalForm is the customer form for a modal over the table: saving
// refreshes the table instead of leaving the page. Each modal needs its own
// form definition. The dedicated create and edit pages stay for direct links.
func customerModalForm(verb string) *CustomerForm {
	return GetCustomerForm().
		Action(func(ctx *ctxForm.FormSubmit[database.Customer]) error {
			customer, err := ctx.Save()
			if err != nil {
				return err
			}
			ctx.Trigger("refresh-table", nil)
			notification.New("Customer " + verb).
				Description(customer.Name).
				Success().
				Send(ctx)
			database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "team", fmt.Sprintf("Customer %s %s", customer.Name, verb), fmt.Sprintf("/admin/customers/%d/view", customer.ID))
			return nil
		})
}

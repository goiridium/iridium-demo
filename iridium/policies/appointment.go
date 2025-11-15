package policies

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
)

type AppointmentPolicy struct{}

func (p *AppointmentPolicy) View(ctx *context.Context, appointment *database.Appointment) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func (p *AppointmentPolicy) ViewAll(ctx *context.Context) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func (p *AppointmentPolicy) Edit(ctx *context.Context, appointment *database.Appointment) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func (p *AppointmentPolicy) Delete(ctx *context.Context, appointment *database.Appointment) bool {
	_, ok := ctx.User()
	if !ok {
		return false
	}
	return true
}

func init() {
	policy.RegisterTypedPolicy[database.Appointment](&AppointmentPolicy{})
}

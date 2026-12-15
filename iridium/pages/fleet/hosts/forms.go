package hosts

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
)

func formDriver(*ctxdriver.Resolve) (driver.IDriver[telemetry.Host], error) {
	return Driver(), nil
}

// CoolingForm edits a host's fan curve and power cap. Every field is Live:
// each change goes to the server, which predicts where the host settles at
// its current load and sends the prediction back. The form is used in the
// hosts table's modal and on the host's page.
//
// The sampler owns the readings, so saving writes only these settings
// through telemetry.Configure instead of saving the whole record.
func CoolingForm() *HostForm {
	return Form().
		DriverFn(formDriver).
		IDPrefix(telemetry.HostFormID).
		WarnOnRecordChange().
		SubmitLabel("Apply").
		Schema(
			// The prediction sits above the fields, full width, so it stays
			// as tall as its content.
			FormCustom("prediction").
				ReadOnly().
				ComponentFn(prediction),
			FormGrid("settings").
				SchemaColumns(map[string]int{"xs": 1, "md": 2}).
				Schema(
					FormRadio("FanProfile").
						Label("Fan curve").
						Required().
						Live().
						Options(pairs(telemetry.ProfileOptions())).
						Description("Quiet lets the package run warmer. Performance spins the fans up early."),
					FormGrid("limits").
						SchemaColumns(map[string]int{"xs": 1}).
						Schema(
							FormRange("FanFloor").
								Label("Minimum fan duty (%)").
								Min(0).
								Max(100).
								Step(5).
								Live(),
							FormRange("PowerCap").
								Label("Power cap (W)").
								MinFn(func(ctx FieldContext) (float64, error) { return capRange(ctx)[0], nil }).
								MaxFn(func(ctx FieldContext) (float64, error) { return capRange(ctx)[1], nil }).
								Step(10).
								Live().
								DescriptionFn(func(ctx FieldContext) (string, error) {
									watts, _ := ctx.GetAs[float64]("PowerCap")
									return fmt.Sprintf("%.0f W. Above the cap, the CPU is throttled.", watts), nil
								}),
						),
					FormTextArea("Notes").
						ColumnSpanFull().
						Placeholder("Why the settings changed, for the next person on call."),
				),
		).
		Action(func(ctx *ctxform.FormSubmit[telemetry.Host]) error {
			m, err := ctx.FormModel()
			if err != nil {
				return err
			}
			h, ok := telemetry.Default.Configure(ctx.Request.Context(), m.ID, telemetry.Cooling{
				FanProfile: m.FanProfile,
				FanFloor:   m.FanFloor,
				PowerCap:   m.PowerCap,
				Notes:      m.Notes,
			}, database.ActorName(ctx))
			if !ok {
				return ctx.Halt("That host no longer exists.")
			}
			notification.New(h.Name + " updated").
				Description(fmt.Sprintf("%s fans, %d%% floor, %d W cap.", telemetry.ProfileLabel(h.FanProfile), h.FanFloor, h.PowerCap)).
				Success().
				Send(ctx)
			return nil
		})
}

// formHost reads the latest sample of the host the form loaded. The record
// in the form is the snapshot it opened with; the sampler has moved on since.
func formHost(ctx FieldContext) (telemetry.Host, bool) {
	if ctx.Model == nil {
		return telemetry.Host{}, false
	}
	return telemetry.Default.Host(ctx.Model.ID)
}

// capRange is the power cap slider's range: the host's idle draw up to its
// nameplate maximum.
func capRange(ctx FieldContext) [2]float64 {
	if h, ok := formHost(ctx); ok {
		lo, hi := telemetry.PowerRange(h.Role)
		return [2]float64{lo, hi}
	}
	return [2]float64{50, 1500}
}

// prediction reads the form's draft and shows where the host would settle.
func prediction(ctx FieldContext) (templ.Component, error) {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		h, ok := formHost(ctx)
		if !ok {
			return nil
		}
		// The inputs sit in the "settings" grid below this panel, so their
		// paths start there.
		profile, _ := ctx.Get("settings/FanProfile")
		floor, _ := ctx.GetAs[float64]("settings/limits/FanFloor")
		watts, _ := ctx.GetAs[float64]("settings/limits/PowerCap")
		temp, duty, power, throttled := telemetry.Predict(h, telemetry.Cooling{FanProfile: profile, FanFloor: int(floor), PowerCap: int(watts)})

		tone, verdict := "demo-callout-ok", "Comfortable. No rule would fire on temperature."
		switch {
		case temp >= 88:
			tone, verdict = "demo-callout-bad", "Too hot: the CPU package critical rule would fire."
		case temp >= 76:
			tone, verdict = "demo-callout-warn", "Warm: the CPU running warm rule would fire."
		}
		if throttled {
			verdict += " The cap is below what the current load needs, so the CPU would be throttled."
		}
		if h.Fault != "" {
			verdict += " Active fault: " + h.Fault + "."
		}
		_, err := fmt.Fprintf(w, `<div class="demo-callout %s" role="status" aria-live="polite"><p class="demo-eyebrow">PREDICTION AT %.0f%% CPU</p><dl><div><dt>Package</dt><dd>%.1f °C</dd></div><div><dt>Fans</dt><dd>%.0f%%</dd></div><div><dt>Power</dt><dd>%d W</dd></div></dl><p>Now: %.1f °C, %d RPM, %d W.</p><p>%s</p></div>`,
			tone, h.CPU, temp, duty, power, h.Temp, h.FanRPM, h.Power, templ.EscapeString(verdict))
		return err
	}), nil
}

// FaultForm injects a fault. Its model is telemetry.FaultOrder, a struct with
// no package of its own, so it uses Iridium's generic builders instead of
// generated aliases. On a host's page, FillModel picks that host.
func FaultForm() *form.FormDefinitionResolvable[telemetry.FaultOrder] {
	type field = *ctxform.Field[telemetry.FaultOrder]
	return form.New[telemetry.FaultOrder](nil).
		FillModel(func(ctx *ctxform.FormSubmit[telemetry.FaultOrder]) (*telemetry.FaultOrder, error) {
			order := &telemetry.FaultOrder{Kind: "fan", Minutes: 2, HostID: "1"}
			if id := ctx.Param("host"); id != "" {
				order.HostID = id
			}
			return order, nil
		}).
		Schema(
			fields.NewSelect[telemetry.FaultOrder]("HostID").
				Label("Host").
				Required().
				Searchable().
				OptionsFn(func(field) ([]collections.Pair[string, string], error) {
					var out []collections.Pair[string, string]
					for _, h := range telemetry.Default.Snapshot() {
						out = append(out, collections.Option(strconv.Itoa(int(h.ID)), fmt.Sprintf("%s · %s", h.Name, h.Rack)))
					}
					return out, nil
				}),
			fields.NewSelect[telemetry.FaultOrder]("Kind").
				Label("Fault").
				Required().
				Live().
				Options(pairs(telemetry.FaultOptions())).
				DescriptionFn(func(ctx field) (string, error) {
					kind, _ := ctx.Get("Kind")
					return telemetry.FaultDescription(kind), nil
				}),
			fields.NewRange[telemetry.FaultOrder]("Minutes").
				Label("Duration (minutes)").
				Min(1).
				Max(10).
				Step(1),
		).
		Action(func(ctx *ctxform.FormSubmit[telemetry.FaultOrder]) error {
			order, err := ctx.FormModel()
			if err != nil {
				return err
			}
			id, err := strconv.Atoi(order.HostID)
			if err != nil {
				return ctx.Halt("Choose a host.")
			}
			watcher, _ := database.UserID(ctx)
			h, err := telemetry.Default.InjectFault(ctx.Request.Context(), uint(id), order.Kind, int(order.Minutes), database.ActorName(ctx), watcher)
			if err != nil {
				return ctx.Halt("The fault was not injected: " + err.Error() + ".")
			}
			notification.New("Fault injected on " + h.Name).
				Description("You'll get a notification when it trips an alert.").
				Warning().
				Send(ctx)
			return nil
		})
}

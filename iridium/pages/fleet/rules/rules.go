//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Rule -source=./iridium/telemetry/alerts.go

package rules

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/fleetui"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/tablesettings"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

// NewRulesPage lists the alert rules. Creating or editing one opens a live
// form that shows which hosts it would fire on as you change it.
func NewRulesPage() pages.IPanelPage {
	return PanelTablePage("rules", GetRulesTable()).
		Title("Alert rules").
		NavLabel("Alert rules").
		Description("Each rule watches one reading on every host in its scope. The sampler checks the rules every two seconds; changes apply on the next check.").
		NavGroup("Configure").
		NavIcon(icons.ListChecks).
		NavOrder(1).
		HeaderComponents(preview.Button("fleet-rules")).
		ContentSize(enum.PageSize12Xl)
}

// Driver edits the fleet's rules in place. It locks the fleet's own mutex, so
// a save and the sampler never touch the rules at the same time.
func Driver() *slicedriver.SliceDriver[telemetry.Rule] {
	return slicedriver.New(&telemetry.Default.Rules, &telemetry.Default.Mu)
}

func resolveTable(*ctxdriver.TableResolve) (driver.IDriver[telemetry.Rule], error) {
	return Driver(), nil
}

func resolveForm(*ctxdriver.Resolve) (driver.IDriver[telemetry.Rule], error) {
	return Driver(), nil
}

// GetRulesTable lists the rules with how many alerts each has open.
// RuleTableSettings are the rules table's per-user settings and defaults.
var RuleTableSettings = tablesettings.Table{
	Key:   "fleet-rules",
	Title: "Rules table",
	Defaults: database.TablePreferences{
		Density: "comfortable", Pagination: "full", Live: true, RowColours: true,
	},
	OptionalColumns: []collections.Pair[string, string]{
		{Key: "Scope", Value: "Scope"},
		{Key: "ID", Value: "Open alerts"},
	},
	RowTints: true,
}

func GetRulesTable() *RuleTable {
	t := Table().
		ID(telemetry.FEID+"-rules").
		DriverFn(resolveTable).
		PerPage(25).
		TitleIcon(icons.ListChecks).
		Title("Rules").
		TitleDescription("Click a rule to edit it.").
		EmptyMessage("No rules match these filters.").
		ClickModalForm(ruleForm(false)).
		ClickModalTitleFn(func(ctx *ctxtable.TableRowAction[telemetry.Rule]) (string, error) {
			return "Edit " + ctx.Model.Name, nil
		}).
		ClickModalSubmitLabel("Save rule").
		ClickModalLG().
		RowBackgroundColorFn(func(ctx *ctxtable.TableRowAction[telemetry.Rule]) (string, error) {
			if !RuleTableSettings.For(ctx).RowColours {
				return "", nil
			}
			if !ctx.Model.Enabled {
				return fleetui.RowTint(telemetry.Maintenance), nil
			}
			return "", nil
		}).
		Columns(
			IconColumn("Enabled").
				Label("On"),
			TextColumn("Name").
				Sortable().
				Searchable(),
			TextColumn("Metric").
				Label("Condition").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[telemetry.Rule]) (string, error) {
					return ctx.Model.Describe(), nil
				}),
			BadgeColumn("Severity").
				Sortable().
				CustomColorFn(func(ctx *ctxdriver.TableCell[telemetry.Rule]) (string, error) {
					return fleetui.SeverityColors[ctx.Model.Severity], nil
				}),
			TextColumn("Scope").
				ExcludeFn(RuleTableSettings.Hidden("Scope")).
				Placeholder("All racks"),
			TextColumn("ID").
				ExcludeFn(RuleTableSettings.Hidden("ID")).
				Label("Open alerts").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[telemetry.Rule]) (string, error) {
					n := 0
					for _, a := range telemetry.Default.AlertsSnapshot() {
						if a.RuleID == ctx.Model.ID && a.Open() {
							n++
						}
					}
					if n == 0 {
						return "—", nil
					}
					return fmt.Sprint(n), nil
				}),
			TextColumn("CreatedBy").
				Label("Owner").
				Toggleable(),
		).
		Filters(
			SelectFilter("Severity").
				Options(severityOptions()),
			SelectFilter("Metric").
				Options(metricOptions()),
			SwitchFilter("Enabled").
				Label("Enabled only"),
		).
		HeaderActions(
			HeaderAction("create").
				Label("New rule").
				Icon(icons.Plus).
				ModalTitle("New alert rule").
				ModalSubmitLabel("Create rule").
				ModalLG().
				ModalForm(ruleForm(true)),
		).
		RowActions(
			RowAction("toggle").
				Label("").
				Ghost().
				Icon(icons.Power).
				TooltipFn(func(ctx *ctxtable.TableRowAction[telemetry.Rule]) (string, error) {
					if ctx.Model.Enabled {
						return "Disable: the sampler stops checking this rule.", nil
					}
					return "Enable: the sampler checks this rule on every sample.", nil
				}).
				Attributes(templ.Attributes{"aria-label": "Enable or disable"}).
				Callback(func(ctx *ctxtable.TableRowAction[telemetry.Rule]) error {
					rule := *ctx.Model
					rule.Enabled = !rule.Enabled
					if _, err := Driver().
						Update(ctx.Request.Context(), &rule); err != nil {
						return err
					}
					state := map[bool]string{true: "enabled", false: "disabled"}[rule.Enabled]
					telemetry.Default.RuleLogged(fmt.Sprintf("Rule %q %s", rule.Name, state), database.ActorName(ctx))
					notification.New(rule.Name + " " + state).
						Info().
						Send(ctx)
					ctx.Trigger("refresh-table", nil)
					return nil
				}),
			RowAction("delete").
				Label("").
				Tooltip("Delete this rule. Its open alerts resolve.").
				Ghost().
				Icon(icons.Trash2).
				Attributes(templ.Attributes{"aria-label": "Delete"}).
				RequiresConfirmation().
				ConfirmationTitleFn(func(ctx *ctxtable.TableRowAction[telemetry.Rule]) (string, error) {
					return "Delete " + ctx.Model.Name + "?", nil
				}).
				ConfirmationMessage("Its open alerts resolve on the next check.").
				Callback(func(ctx *ctxtable.TableRowAction[telemetry.Rule]) error {
					if err := Driver().
						Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					telemetry.Default.RuleLogged(fmt.Sprintf("Rule %q deleted", ctx.Model.Name), database.ActorName(ctx))
					notification.New(ctx.Model.Name + " deleted").
						Success().
						Send(ctx)
					ctx.Trigger("refresh-table", nil)
					return nil
				}),
		)
	return tablesettings.Apply(RuleTableSettings, t)
}

func severityOptions() []collections.Pair[string, string] {
	return []collections.Pair[string, string]{
		{Key: "critical", Value: "Critical"},
		{Key: "warning", Value: "Warning"},
		{Key: "info", Value: "Info"},
	}
}

func metricOptions() []collections.Pair[string, string] {
	out := make([]collections.Pair[string, string], 0, len(telemetry.Metrics))
	for _, m := range telemetry.Metrics {
		out = append(out, collections.Option(m.Key, m.Label))
	}
	return out
}

func metric(ctx FieldContext) telemetry.Metric {
	key, _ := ctx.Get("Metric")
	return telemetry.MetricFor(key)
}

// ruleForm creates or edits a rule. Metric, comparison, threshold and scope
// are Live: each change goes to the server, which re-resolves the form. The
// threshold slider takes the chosen metric's range and unit, and the preview
// lists the hosts the rule would fire on with the readings they have now.
func ruleForm(create bool) *RuleForm {
	f := Form().
		DriverFn(resolveForm).
		Schema(
			// The preview sits above the fields, full width, so it stays as
			// tall as its content.
			FormCustom("preview").
				ReadOnly().
				ComponentFn(rulePreview),
			// Three fieldsets, stacked: what the rule is, when it fires and
			// what on-call should do. Each field gets the modal's full width.
			FormFieldSet("rule").
				Label("Rule").
				Schema(
					FormInput("Name").
						Required().
						MaxLength(60).
						Placeholder("Package over 85 °C"),
					FormSelect("Severity").
						Required().
						Native().
						Options(severityOptions()),
					FormSwitch("Enabled").
						Description("The sampler checks enabled rules on every sample."),
				),
			FormFieldSet("condition").
				Label("Condition").
				Schema(
					FormSelect("Metric").
						Label("Reading").
						Required().
						Native().
						Live().
						Options(metricOptions()).
						// A new metric brings its usual comparison and threshold.
						AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
							m := telemetry.MetricFor(state)
							if err := ctx.Set("Comparator", m.Comparator); err != nil {
								return state, err
							}
							return state, ctx.Set("Threshold", m.Default)
						}),
					FormRadio("Comparator").
						Label("Fires when the reading is").
						Required().
						Live().
						Options([]collections.Pair[string, string]{
							{Key: ">", Value: "Above"},
							{Key: "<", Value: "Below"},
						}),
					FormRange("Threshold").
						Required().
						Live().
						MinFn(func(ctx FieldContext) (float64, error) { return metric(ctx).Min, nil }).
						MaxFn(func(ctx FieldContext) (float64, error) { return metric(ctx).Max, nil }).
						StepFn(func(ctx FieldContext) (float64, error) { return metric(ctx).Step, nil }).
						DescriptionFn(func(ctx FieldContext) (string, error) {
							v, _ := ctx.GetAs[float64]("Threshold")
							m := metric(ctx)
							return fmt.Sprintf("%s, between %s and %s.", telemetry.FormatValue(v, m.Unit), telemetry.FormatValue(m.Min, m.Unit), telemetry.FormatValue(m.Max, m.Unit)), nil
						}),
					FormInput("For").
						Label("For at least (seconds)").
						Number().
						ModeNumeric().
						Required().
						MinValue(0).
						MaxValue(600).
						Live().
						Description("0 fires on the first reading past the threshold."),
					FormSelect("Scope").
						Label("Watch").
						Native().
						Live().
						Options(scopeOptions()),
				),
			FormFieldSet("response").
				Label("Response").
				Schema(
					FormTextArea("Runbook").
						Placeholder("What on-call should do first.").
						MaxLength(400),
				),
		).
		Action(func(ctx *ctxform.FormSubmit[telemetry.Rule]) error {
			rule, err := ctx.Save()
			if err != nil {
				return err
			}
			verb := "updated"
			if create {
				verb = "created"
			}
			telemetry.Default.RuleLogged(fmt.Sprintf("Rule %q %s", rule.Name, verb), database.ActorName(ctx))
			notification.New("Rule " + verb).
				Description(rule.Describe()).
				Success().
				Send(ctx)
			ctx.Trigger("refresh-table", nil)
			return nil
		})
	if create {
		f.FillModel(func(ctx *ctxform.FormSubmit[telemetry.Rule]) (*telemetry.Rule, error) {
			m := telemetry.MetricFor("temp")
			return &telemetry.Rule{
				Metric:     m.Key,
				Comparator: m.Comparator,
				Threshold:  m.Default,
				For:        6,
				Severity:   "warning",
				Enabled:    true,
				CreatedBy:  database.ActorName(ctx),
			}, nil
		})
	}
	return f
}

func scopeOptions() []collections.Pair[string, string] {
	out := []collections.Pair[string, string]{{Key: "", Value: "Every rack"}}
	for _, r := range telemetry.Racks {
		out = append(out, collections.Option(r, r))
	}
	return out
}

// rulePreview reads the draft rule and checks it against the latest sample.
func rulePreview(ctx FieldContext) (templ.Component, error) {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		// The inputs sit in the "condition" fieldset below this panel, so
		// their paths start there.
		comparator, _ := ctx.Get("condition/Comparator")
		threshold, _ := ctx.GetAs[float64]("condition/Threshold")
		scope, _ := ctx.Get("condition/Scope")
		forSeconds, _ := ctx.GetAs[int]("condition/For")
		key, _ := ctx.Get("condition/Metric")
		m := telemetry.MetricFor(key)
		rule := telemetry.Rule{Metric: m.Key, Comparator: comparator, Threshold: threshold, Scope: scope, For: forSeconds}
		matches, watched := telemetry.Default.Matches(rule)
		slices.SortFunc(matches, func(a, b telemetry.Match) int {
			if rule.Comparator == "<" {
				return int(a.Value - b.Value)
			}
			return int(b.Value - a.Value)
		})

		tone, headline := "demo-callout-ok", fmt.Sprintf("Quiet: none of %d hosts are past it right now.", watched)
		switch {
		case len(matches) > watched/2:
			tone, headline = "demo-callout-bad", fmt.Sprintf("Noisy: %d of %d hosts are past it right now.", len(matches), watched)
		case len(matches) > 0:
			tone, headline = "demo-callout-warn", fmt.Sprintf("Would fire on %d of %d hosts right now.", len(matches), watched)
		}
		var list strings.Builder
		for i, match := range matches {
			if i == 6 {
				fmt.Fprintf(&list, "<li>and %d more</li>", len(matches)-6)
				break
			}
			fmt.Fprintf(&list, "<li>%s at %s</li>", templ.EscapeString(match.Host), templ.EscapeString(telemetry.FormatValue(match.Value, m.Unit)))
		}
		wait := "on the first reading past it"
		if forSeconds > 0 {
			wait = fmt.Sprintf("once a host stays past it for %d s", forSeconds)
		}
		_, err := fmt.Fprintf(w, `<div class="demo-callout %s" role="status" aria-live="polite"><p class="demo-eyebrow">PREVIEW · LATEST SAMPLE</p><strong>%s</strong><p>%s. It fires %s.</p><ul class="demo-callout-chips">%s</ul></div>`,
			tone, templ.EscapeString(headline), templ.EscapeString(rule.Describe()), templ.EscapeString(wait), list.String())
		return err
	}), nil
}

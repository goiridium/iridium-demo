//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Alert -source=./iridium/telemetry/alerts.go

package alerts

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/fleetui"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/tablesettings"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium-icons/icon/icons"
	gallery "github.com/goiridium/iridium-widget-gallery"
	buttonConfig "github.com/goiridium/iridium/core/blocks/config"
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

// NewAlertsPage lists the alerts the rule engine raises and resolves.
func NewAlertsPage() pages.IPanelPage {
	return PanelTablePage("alerts", GetAlertsTable()).
		Title("Alerts").
		NavLabel("Alerts").
		Description("Alerts open when a rule's condition holds and resolve when it clears. Acknowledge one to say you're on it, or silence it for a while.").
		NavGroup("Monitor").
		NavIcon(icons.Siren).
		NavOrder(3).
		HeaderComponents(preview.Button("fleet-alerts")).
		HeaderWidgets(AlertCounts("alert-counts")).
		ContentSize(enum.PageSize12Xl)
}

// Driver serves a copy of the alerts, newest first. The "Status" filter's
// "open" tab keeps every alert that is not resolved.
func Driver() *slicedriver.SliceDriver[telemetry.Alert] {
	rows := telemetry.Default.AlertsSnapshot()
	return slicedriver.New(&rows, &sync.RWMutex{}).
		WithFilter("Status", func(a *telemetry.Alert, f driver.Filter) bool {
			switch f.Get() {
			case "":
				return true
			case "open":
				return a.Open()
			}
			return a.Status == f.Get()
		}).
		WithFilter("HostID", func(a *telemetry.Alert, f driver.Filter) bool {
			for _, v := range f.GetAll() {
				if v == strconv.Itoa(int(a.HostID)) {
					return true
				}
			}
			return len(f.GetAll()) == 0
		})
}

func resolveTable(*ctxdriver.TableResolve) (driver.IDriver[telemetry.Alert], error) {
	return Driver(), nil
}

func resolveForm(*ctxdriver.Resolve) (driver.IDriver[telemetry.Alert], error) {
	return Driver(), nil
}

// GetAlertsTable is the live alert list.
// AlertTableSettings are the alerts table's per-user settings and defaults.
var AlertTableSettings = tablesettings.Table{
	Key:   "fleet-alerts",
	Title: "Alerts table",
	Defaults: database.TablePreferences{
		Density: "comfortable", Pagination: "full", Infinite: true, Live: true, RowColours: true,
	},
	OptionalColumns: []collections.Pair[string, string]{
		{Key: "Rack", Value: "Rack"},
		{Key: "Condition", Value: "Condition"},
		{Key: "RaisedAt", Value: "Raised"},
	},
	Tabs: []collections.Pair[string, string]{
		{Key: "open", Value: "Open"},
		{Key: telemetry.Firing, Value: "Firing"},
		{Key: telemetry.Acknowledged, Value: "Acknowledged"},
		{Key: telemetry.Silenced, Value: "Silenced"},
		{Key: telemetry.Resolved, Value: "Resolved"},
	},
	RowTints: true,
}

func GetAlertsTable() *AlertTable {
	t := Table().
		ID(telemetry.FEID+"-alerts").
		PerPage(25, 50, 100).
		DriverFn(resolveTable).
		TitleIcon(icons.Siren).
		Title("Alerts").
		EmptyMessage("No alerts match these filters. Inject a fault on the hosts page to raise one.").
		RowBackgroundColorFn(func(ctx *ctxtable.TableRowAction[telemetry.Alert]) (string, error) {
			if !AlertTableSettings.For(ctx).RowColours {
				return "", nil
			}
			if ctx.Model.Status != telemetry.Firing {
				return "", nil
			}
			if ctx.Model.Severity == "critical" {
				return fleetui.RowTint(telemetry.Critical), nil
			}
			return fleetui.RowTint(telemetry.Warning), nil
		}).
		ClickURLFn(func(ctx *ctxdriver.TableRow[telemetry.Alert]) (string, error) {
			return fleetui.HostURL(ctx.Model.HostID), nil
		}).
		Columns(
			BadgeColumn("Severity").
				Sortable().
				CustomColorFn(func(ctx *ctxdriver.TableCell[telemetry.Alert]) (string, error) {
					return fleetui.SeverityColors[ctx.Model.Severity], nil
				}),
			TextColumn("Rule").
				Sortable().
				Searchable(),
			TextColumn("Host").
				Sortable().
				Searchable(),
			TextColumn("Rack").
				ExcludeFn(AlertTableSettings.Hidden("Rack")).
				Sortable().
				Toggleable(),
			TextColumn("Condition").
				ExcludeFn(AlertTableSettings.Hidden("Condition")),
			CustomColumn("Current").
				Label("Reading").
				ComponentFn(func(ctx *ctxdriver.TableCell[telemetry.Alert]) (templ.Component, error) {
					a := ctx.Model
					tone := "ok"
					if a.Open() {
						tone = map[string]string{"critical": "crit", "warning": "warn"}[a.Severity]
					}
					label := telemetry.FormatValue(a.Current, a.Unit)
					if a.Current != a.Value {
						label += " · fired at " + telemetry.FormatValue(a.Value, a.Unit)
					}
					return fleetui.Chip(label, tone), nil
				}),
			BadgeColumn("Status").
				Sortable().
				StateFn(func(v string, ctx *ctxdriver.TableCell[telemetry.Alert]) (string, error) {
					if v == telemetry.Silenced {
						return "silenced until " + ctx.Model.SilencedUntil.Local().Format("15:04"), nil
					}
					return v, nil
				}).
				CustomColorFn(func(ctx *ctxdriver.TableCell[telemetry.Alert]) (string, error) {
					return fleetui.AlertStatusColors[ctx.Model.Status], nil
				}),
			TextColumn("RaisedAt").
				ExcludeFn(AlertTableSettings.Hidden("RaisedAt")).
				Label("Raised").
				Sortable().
				StateFn(func(_ string, ctx *ctxdriver.TableCell[telemetry.Alert]) (string, error) {
					return ago(ctx.Model.RaisedAt), nil
				}),
			TextColumn("ResolvedAt").
				Label("Lasted").
				Toggleable().
				StateFn(func(_ string, ctx *ctxdriver.TableCell[telemetry.Alert]) (string, error) {
					end := ctx.Model.ResolvedAt
					if end.IsZero() {
						end = telemetry.Default.Now()
					}
					return end.Sub(ctx.Model.RaisedAt).Round(time.Second).String(), nil
				}),
			TextColumn("AckedBy").
				Label("Owner").
				Placeholder("—").
				Toggleable(),
			TextColumn("Note").
				Placeholder("—").
				Limit(40).
				Toggleable(),
		).
		Filters(
			TabFilter("Status").
				AboveTable().
				TabsFn(AlertTableSettings.VisibleTabs).
				HiddenFn(AlertTableSettings.NoTabs),
			SelectFilter("Severity").
				Multiple().
				Options([]collections.Pair[string, string]{
					{Key: "critical", Value: "Critical"},
					{Key: "warning", Value: "Warning"},
					{Key: "info", Value: "Info"},
				}),
			SelectFilter("Rack").
				Options(func() []collections.Pair[string, string] {
					var out []collections.Pair[string, string]
					for _, r := range telemetry.Racks {
						out = append(out, collections.Option(r, r))
					}
					return out
				}()),
			SelectFilter("HostID").
				Label("Host").
				Multiple().
				Searchable().
				OptionsFn(func(*ctxdriver.Column) ([]collections.Pair[string, string], error) {
					var out []collections.Pair[string, string]
					for _, h := range telemetry.Default.Snapshot() {
						out = append(out, collections.Option(strconv.Itoa(int(h.ID)), h.Name))
					}
					return out, nil
				}),
		).
		RowActions(
			RowAction("acknowledge").
				Label("").
				Tooltip("Acknowledge: record that you are on it, with a note. The alert stays open until the reading recovers.").
				Ghost().
				Icon(icons.Check).
				Attributes(templ.Attributes{"aria-label": "Acknowledge"}).
				HiddenFn(func(ctx *ctxtable.TableRowAction[telemetry.Alert]) (bool, error) {
					return ctx.Model.Status != telemetry.Firing && ctx.Model.Status != telemetry.Silenced, nil
				}).
				ModalTitle("Acknowledge alert").
				ModalSubmitLabel("Acknowledge").
				ModalMD().
				ModalForm(acknowledgeForm()),
			RowAction("silence").
				Label("").
				Tooltip("Silence: hide the alert for 1 to 60 minutes. It fires again afterwards if the reading is still past the threshold.").
				Ghost().
				Icon(icons.BellOff).
				Attributes(templ.Attributes{"aria-label": "Silence"}).
				HiddenFn(func(ctx *ctxtable.TableRowAction[telemetry.Alert]) (bool, error) { return !ctx.Model.Open(), nil }).
				ModalTitle("Silence alert").
				ModalDescription("A silenced alert stays open. If its condition still holds when the silence ends, it fires again.").
				ModalSubmitLabel("Silence").
				ModalMD().
				ModalForm(silenceForm()),
			RowAction("resolve").
				Label("").
				Tooltip("Resolve: close the alert now. The rule raises a new one if the reading stays past the threshold.").
				Ghost().
				Icon(icons.CircleCheck).
				Attributes(templ.Attributes{"aria-label": "Resolve"}).
				HiddenFn(func(ctx *ctxtable.TableRowAction[telemetry.Alert]) (bool, error) { return !ctx.Model.Open(), nil }).
				RequiresConfirmation().
				ConfirmationTitle("Resolve this alert?").
				ConfirmationMessage("If the condition still holds, the rule raises a new alert on its next check.").
				Callback(func(ctx *ctxtable.TableRowAction[telemetry.Alert]) error {
					telemetry.Default.Resolve(ctx.Request.Context(), []uint{ctx.Model.ID}, database.ActorName(ctx))
					notification.New("Alert resolved").
						Success().
						Send(ctx)
					return nil
				}),
		).
		BulkActions(
			BulkAction("acknowledge").
				Label("Acknowledge").
				Icon(icons.CheckCheck).
				Style(buttonConfig.ButtonStyleOutline).
				Callback(func(ctx *ctxtable.TableBulkAction[telemetry.Alert]) error {
					n := telemetry.Default.Acknowledge(ctx.Request.Context(), ids(ctx.Models), "", database.ActorName(ctx))
					notification.New(fmt.Sprintf("Acknowledged %d alerts", n)).
						Success().
						Send(ctx)
					return nil
				}),
			BulkAction("resolve").
				Label("Resolve").
				Icon(icons.CircleCheck).
				Style(buttonConfig.ButtonStyleOutline).
				RequiresConfirmation().
				ConfirmationTitle("Resolve the selected alerts?").
				ConfirmationMessage("Rules raise new alerts for conditions that still hold.").
				Callback(func(ctx *ctxtable.TableBulkAction[telemetry.Alert]) error {
					n := telemetry.Default.Resolve(ctx.Request.Context(), ids(ctx.Models), database.ActorName(ctx))
					notification.New(fmt.Sprintf("Resolved %d alerts", n)).
						Success().
						Send(ctx)
					return nil
				}),
		)
	return tablesettings.Apply(AlertTableSettings, t)
}

func ids(models []telemetry.Alert) []uint {
	out := make([]uint, 0, len(models))
	for _, m := range models {
		out = append(out, m.ID)
	}
	return out
}

// summary shows the clicked alert at the top of its modal.
func summary() *AlertForm {
	return Form().
		DriverFn(resolveForm)
}

func acknowledgeForm() *AlertForm {
	return summary().
		Schema(
			FormGrid("summary").
				SchemaColumnsFixed(2).
				Schema(
					DisplayText("Rule"),
					DisplayText("Host"),
					DisplayText("Condition"),
					DisplayText("Current").
						Label("Reading").
						StateFn(func(ctx FieldContext) (string, error) {
							m := ctx.Model
							if m == nil {
								return "", nil
							}
							return telemetry.FormatValue(m.Current, m.Unit), nil
						}),
				),
			FormTextArea("Note").
				Label("Note for the team").
				Placeholder("What you're doing about it").
				MaxLength(280),
		).
		Action(func(ctx *ctxform.FormSubmit[telemetry.Alert]) error {
			m, err := ctx.FormModel()
			if err != nil {
				return err
			}
			if telemetry.Default.Acknowledge(ctx.Request.Context(), []uint{m.ID}, m.Note, database.ActorName(ctx)) == 0 {
				return ctx.Halt("This alert was resolved or acknowledged in the meantime.")
			}
			notification.New("Alert acknowledged").
				Description(m.Rule + " on " + m.Host).
				Success().
				Send(ctx)
			return nil
		})
}

func silenceForm() *AlertForm {
	return summary().
		Schema(
			DisplayText("Rule").
				StateFn(func(ctx FieldContext) (string, error) {
					if m := ctx.Model; m != nil {
						return m.Rule + " on " + m.Host, nil
					}
					return "", nil
				}),
			FormRadio("SilenceMinutes").
				Label("Silence for").
				Required().
				Options([]collections.Pair[string, string]{
					{Key: "1", Value: "1 minute"},
					{Key: "5", Value: "5 minutes"},
					{Key: "15", Value: "15 minutes"},
					{Key: "60", Value: "1 hour"},
				}),
			FormTextArea("Note").
				Placeholder("Why it's safe to ignore for now").
				MaxLength(280),
		).
		Action(func(ctx *ctxform.FormSubmit[telemetry.Alert]) error {
			m, err := ctx.FormModel()
			if err != nil {
				return err
			}
			if telemetry.Default.Silence(ctx.Request.Context(), []uint{m.ID}, m.SilenceMinutes, m.Note, database.ActorName(ctx)) == 0 {
				return ctx.Halt("This alert was resolved in the meantime.")
			}
			notification.New(fmt.Sprintf("Silenced for %d min", m.SilenceMinutes)).
				Description(m.Rule + " on " + m.Host).
				Info().
				Send(ctx)
			return nil
		})
}

// AlertCounts is a row of tiles, one per alert state, each linking to its
// tab. It polls with the sampler.
func AlertCounts(slug string) *gallery.Metrics {
	return gallery.NewMetrics(slug).
		Poll(telemetry.Interval).
		SpanFull().
		MetricsFn(func(gallery.Ctx) []gallery.Metric {
			counts := map[string]int{}
			critical, resolved := 0, 0
			hourAgo := telemetry.Default.Now().Add(-time.Hour)
			for _, a := range telemetry.Default.AlertsSnapshot() {
				counts[a.Status]++
				if a.Open() && a.Severity == "critical" {
					critical++
				}
				if a.Status == telemetry.Resolved && a.ResolvedAt.After(hourAgo) {
					resolved++
				}
			}
			tab := func(status string) string { return "/ops/alerts?filter[Status]=" + status }
			return []gallery.Metric{
				gallery.NewMetric(fmt.Sprintf("Firing · %d critical", critical), strconv.Itoa(counts[telemetry.Firing])).
					WithIcon(icons.Siren).
					WithLink(tab(telemetry.Firing)),
				gallery.NewMetric("Acknowledged", strconv.Itoa(counts[telemetry.Acknowledged])).
					WithIcon(icons.UserCheck).
					WithLink(tab(telemetry.Acknowledged)),
				gallery.NewMetric("Silenced", strconv.Itoa(counts[telemetry.Silenced])).
					WithIcon(icons.BellOff).
					WithLink(tab(telemetry.Silenced)),
				gallery.NewMetric("Resolved · last hour", strconv.Itoa(resolved)).
					WithIcon(icons.CircleCheck).
					WithLink(tab(telemetry.Resolved)),
			}
		})
}

func ago(t time.Time) string {
	d := telemetry.Default.Now().Sub(t).Round(time.Second)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	}
	return t.Local().Format("15:04")
}

// OpenAlertsTable is a compact live list of open alerts, for the overview.
func OpenAlertsTable() *AlertTable {
	return Table().
		ID(telemetry.FEID+"-open-alerts").
		Live().
		PerPage(8).
		DriverFn(func(*ctxdriver.TableResolve) (driver.IDriver[telemetry.Alert], error) {
			return Driver().
				WithGlobalQuery(func(get func(int) *telemetry.Alert, n int) []int {
					var keep []int
					for i := range n {
						if get(i).
							Open() {
							keep = append(keep, i)
						}
					}
					return keep
				}), nil
		}).
		EmptyMessage("No open alerts. Inject a fault on the hosts page to raise one.").
		ClickURLFn(func(ctx *ctxdriver.TableRow[telemetry.Alert]) (string, error) {
			return fleetui.HostURL(ctx.Model.HostID), nil
		}).
		Columns(
			BadgeColumn("Severity").
				CustomColorFn(func(ctx *ctxdriver.TableCell[telemetry.Alert]) (string, error) {
					return fleetui.SeverityColors[ctx.Model.Severity], nil
				}),
			TextColumn("Rule"),
			TextColumn("Host"),
			TextColumn("Current").
				Label("Reading").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[telemetry.Alert]) (string, error) {
					return telemetry.FormatValue(ctx.Model.Current, ctx.Model.Unit), nil
				}),
			TextColumn("RaisedAt").
				Label("Raised").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[telemetry.Alert]) (string, error) {
					return ago(ctx.Model.RaisedAt), nil
				}),
		).
		RowActions(
			RowAction("acknowledge").
				Label("").
				Tooltip("Acknowledge: record that you are on it, with a note. The alert stays open until the reading recovers.").
				Ghost().
				Icon(icons.Check).
				Attributes(templ.Attributes{"aria-label": "Acknowledge"}).
				HiddenFn(func(ctx *ctxtable.TableRowAction[telemetry.Alert]) (bool, error) {
					return ctx.Model.Status != telemetry.Firing && ctx.Model.Status != telemetry.Silenced, nil
				}).
				ModalTitle("Acknowledge alert").
				ModalSubmitLabel("Acknowledge").
				ModalMD().
				ModalForm(acknowledgeForm()),
		)
}

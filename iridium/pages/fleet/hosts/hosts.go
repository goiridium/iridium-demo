//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Host -source=./iridium/telemetry/telemetry.go

package hosts

import (
	"fmt"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/fleetui"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/tablesettings"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	gallery "github.com/goiridium/iridium-widget-gallery"
	buttonConfig "github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

// TableID is the hosts table's live ID. Every fleet table shares the
// telemetry.FEID prefix, so one SSE event from the sampler refreshes them all.
const TableID = telemetry.HostsTableID

// NewHostsPage lists every host with its latest readings. The table is Live:
// the sampler pushes a refresh over SSE every half second.
func NewHostsPage() pages.IPanelPage {
	return PanelTablePage("hosts", GetHostsTable()).
		Title("Hosts").
		NavLabel("Hosts").
		Description("Every server in the room, refreshed twice a second. Filter by rack, role or status, or open a host for its sensors.").
		NavGroup("Monitor").
		NavIcon(icons.Server).
		NavOrder(1).
		HeaderComponents(preview.Button("fleet-hosts")).
		HeaderActions(
			Action("inject").
				Label("Inject fault").
				Icon(icons.Zap).
				ModalTitle("Inject a fault").
				ModalDescription("Break a host on purpose and watch the readings, alerts and tables react.").
				ModalSubmitLabel("Inject").
				ModalMD().
				ModalForm(FaultForm()),
			Action("clear").
				Label("Clear faults").
				Icon(icons.Eraser).
				Outline().
				HiddenFn(func(*ctxpanel.PanelPage) (bool, error) { return telemetry.Default.ActiveFaults() == 0, nil }).
				Callback(func(ctx *ctxpanel.PanelPage) error {
					n := telemetry.Default.ClearFaults(ctx.Request.Context(), database.ActorName(ctx))
					notification.New(fmt.Sprintf("Cleared %d fault(s)", n)).
						Description("Readings return to normal over the next few samples.").
						Success().
						Send(ctx)
					ctx.Reload()
					return nil
				}),
			Action("pause").
				Outline().
				IconFn(func(*ctxpanel.PanelPage) (*icon.Icon, error) {
					if telemetry.Default.Paused() {
						return icons.Play, nil
					}
					return icons.Pause, nil
				}).
				LabelFn(func(*ctxpanel.PanelPage) (string, error) {
					if telemetry.Default.Paused() {
						return "Resume sampling", nil
					}
					return "Pause sampling", nil
				}).
				Callback(func(ctx *ctxpanel.PanelPage) error {
					paused := !telemetry.Default.Paused()
					telemetry.Default.SetPaused(ctx.Request.Context(), paused, database.ActorName(ctx))
					state := "resumed"
					if paused {
						state = "paused"
					}
					notification.New("Sampling " + state).
						Info().
						Send(ctx)
					ctx.Reload()
					return nil
				}),
		).
		HeaderWidgets(FleetMetrics("hosts-kpis", telemetry.LiveInterval)).
		ContentSize(enum.PageSize12Xl)
}

// Driver serves a copy of the latest readings. Each request reads its own
// snapshot, so a page never sees a half-written sample.
func Driver() *slicedriver.SliceDriver[telemetry.Host] {
	hosts := telemetry.Default.Snapshot()
	return slicedriver.New(&hosts, &sync.RWMutex{}).
		WithFilter("hot", func(h *telemetry.Host, f driver.Filter) bool {
			return f.Get() != "true" || h.Temp >= 75
		}).
		WithFilter("faulty", func(h *telemetry.Host, f driver.Filter) bool {
			return f.Get() != "true" || h.Fault != ""
		})
}

func resolveDriver(*ctxdriver.TableResolve) (driver.IDriver[telemetry.Host], error) {
	return Driver(), nil
}

// GetHostsTable is the live hosts table.
// HostTableSettings are the hosts table's per-user settings and defaults.
var HostTableSettings = tablesettings.Table{
	Key:   "fleet-hosts",
	Title: "Hosts table",
	Defaults: database.TablePreferences{
		Density: "comfortable", Pagination: "full", Live: true, RowColours: true,
	},
	OptionalColumns: []collections.Pair[string, string]{
		{Key: "Rack", Value: "Rack"},
		{Key: "Role", Value: "Role"},
		{Key: "Memory", Value: "Memory"},
		{Key: "FanRPM", Value: "Fan"},
		{Key: "Power", Value: "Power"},
	},
	Tabs: []collections.Pair[string, string]{
		{Key: telemetry.Critical, Value: "Critical"},
		{Key: telemetry.Warning, Value: "Warning"},
		{Key: telemetry.Healthy, Value: "Healthy"},
		{Key: telemetry.Maintenance, Value: "Maintenance"},
	},
	RowTints: true,
}

func GetHostsTable() *HostTable {
	t := Table().
		ID(TableID).
		// Readings arrive twice a second, so the live dot would never stop
		// flashing; it stays, still and pausable.
		LivePulse(false).
		DriverFn(resolveDriver).
		PerPage(25, 50).
		TitleIcon(icons.Server).
		Title("Live readings").
		TitleDescription("Critical rows are red, warnings amber. Hosts in maintenance or rebooting are grey.").
		EmptyMessage("No hosts match these filters.").
		RowBackgroundColorFn(func(ctx *ctxtable.TableRowAction[telemetry.Host]) (string, error) {
			if !HostTableSettings.For(ctx).RowColours {
				return "", nil
			}
			return fleetui.RowTint(ctx.Model.Status), nil
		}).
		ClickURLFn(func(ctx *ctxdriver.TableRow[telemetry.Host]) (string, error) {
			return fleetui.HostURL(ctx.Model.ID), nil
		}).
		Columns(
			TextColumn("Name").
				Label("Host").
				Sortable().
				Searchable(),
			TextColumn("Rack").
				ExcludeFn(HostTableSettings.Hidden("Rack")).
				Sortable(),
			TextColumn("Role").
				ExcludeFn(HostTableSettings.Hidden("Role")).
				Sortable().
				StateFn(func(v string, _ *ctxdriver.TableCell[telemetry.Host]) (string, error) {
					return telemetry.RoleLabel(v), nil
				}),
			BadgeColumn("Status").
				Sortable().
				CustomColorFn(func(ctx *ctxdriver.TableCell[telemetry.Host]) (string, error) {
					return fleetui.StatusColors[ctx.Model.Status], nil
				}),
			CustomColumn("CPU").
				Sortable().
				ComponentFn(func(ctx *ctxdriver.TableCell[telemetry.Host]) (templ.Component, error) {
					h := ctx.Model
					label := fmt.Sprintf("%.0f%%", h.CPU)
					if h.Throttled {
						label += " · capped"
					}
					return fleetui.Bar(h.CPU, 100, label, fleetui.Tone(h.CPU, 85, 95)), nil
				}),
			CustomColumn("Memory").
				ExcludeFn(HostTableSettings.Hidden("Memory")).
				Sortable().
				ComponentFn(func(ctx *ctxdriver.TableCell[telemetry.Host]) (templ.Component, error) {
					return fleetui.Bar(ctx.Model.Memory, 100, fmt.Sprintf("%.0f%%", ctx.Model.Memory), fleetui.Tone(ctx.Model.Memory, 85, 93)), nil
				}),
			CustomColumn("Temp").
				Label("Package").
				Sortable().
				ComponentFn(func(ctx *ctxdriver.TableCell[telemetry.Host]) (templ.Component, error) {
					return fleetui.Chip(fmt.Sprintf("%.1f °C", ctx.Model.Temp), fleetui.Tone(ctx.Model.Temp, 76, 88)), nil
				}),
			TextColumn("FanRPM").
				ExcludeFn(HostTableSettings.Hidden("FanRPM")).
				Label("Fan").
				Sortable().
				Numeric().
				Suffix(" RPM"),
			TextColumn("Power").
				ExcludeFn(HostTableSettings.Hidden("Power")).
				Sortable().
				Numeric().
				Suffix(" W"),
			TextColumn("Fault").
				Placeholder("—").
				Toggleable(),
			TextColumn("BootedAt").
				Label("Uptime").
				Toggleable().
				StateFn(func(_ string, ctx *ctxdriver.TableCell[telemetry.Host]) (string, error) {
					return ctx.Model.Uptime(telemetry.Default.Now()), nil
				}),
		).
		Filters(
			TabFilter("Status").
				AboveTable().
				TabsFn(HostTableSettings.VisibleTabs).
				HiddenFn(HostTableSettings.NoTabs),
			SelectFilter("Rack").
				Options(pairs(rackOptions())),
			SelectFilter("Role").
				Multiple().
				Options(pairs(telemetry.RoleOptions())),
			SwitchFilter("hot").
				Label("Running hot (75 °C+)").
				Pinned().
				Inline(),
			SwitchFilter("faulty").
				Label("Has a fault"),
		).
		RowActions(
			RowAction("cooling").
				Label("").
				Tooltip("Power and cooling: set the fan curve, minimum fan duty and power cap, with a live prediction.").
				Ghost().
				Icon(icons.Fan).
				Attributes(templ.Attributes{"aria-label": "Power and cooling"}).
				ModalTitleFn(func(ctx *ctxtable.TableRowAction[telemetry.Host]) (string, error) {
					return ctx.Model.Name + " · power & cooling", nil
				}).
				ModalDescription("The prediction updates as you drag.").
				ModalSubmitLabel("Apply").
				ModalLG().
				ModalForm(CoolingForm()),
			RowAction("maintenance").
				Label("").
				Ghost().
				TooltipFn(func(ctx *ctxtable.TableRowAction[telemetry.Host]) (string, error) {
					if ctx.Model.Maintenance {
						return "End maintenance: the alert rules watch this host again.", nil
					}
					return "Start maintenance: the alert rules skip this host until you end it.", nil
				}).
				Icon(icons.Wrench).
				Attributes(templ.Attributes{"aria-label": "Toggle maintenance"}).
				Callback(func(ctx *ctxtable.TableRowAction[telemetry.Host]) error {
					h, ok := telemetry.Default.SetMaintenance(ctx.Request.Context(), ctx.Model.ID, !ctx.Model.Maintenance, database.ActorName(ctx))
					if !ok {
						return nil
					}
					if h.Maintenance {
						notification.New(h.Name + " is in maintenance").
							Description("Its alerts are resolved and suppressed.").
							Info().
							Send(ctx)
					} else {
						notification.New(h.Name + " is back in service").
							Success().
							Send(ctx)
					}
					return nil
				}),
			RowAction("reboot").
				Label("").
				Tooltip("Reboot: the host is down for about 12 seconds and its faults clear.").
				Ghost().
				Icon(icons.RotateCw).
				Attributes(templ.Attributes{"aria-label": "Reboot"}).
				DisabledFn(func(ctx *ctxtable.TableRowAction[telemetry.Host]) (bool, error) {
					return ctx.Model.Status == telemetry.Rebooting, nil
				}).
				RequiresConfirmation().
				ConfirmationTitleFn(func(ctx *ctxtable.TableRowAction[telemetry.Host]) (string, error) {
					return "Reboot " + ctx.Model.Name + "?", nil
				}).
				ConfirmationMessage("The host is down for about 12 seconds. A reboot clears its faults.").
				Callback(func(ctx *ctxtable.TableRowAction[telemetry.Host]) error {
					if h, ok := telemetry.Default.Reboot(ctx.Request.Context(), ctx.Model.ID, database.ActorName(ctx)); ok {
						notification.New(h.Name + " is rebooting").
							Info().
							Send(ctx)
					}
					return nil
				}),
		).
		BulkActions(
			BulkAction("maintenance").
				Label("Start maintenance").
				Icon(icons.Wrench).
				Style(buttonConfig.ButtonStyleOutline).
				Callback(func(ctx *ctxtable.TableBulkAction[telemetry.Host]) error {
					for _, h := range ctx.Models {
						telemetry.Default.SetMaintenance(ctx.Request.Context(), h.ID, true, database.ActorName(ctx))
					}
					notification.New(fmt.Sprintf("%d hosts in maintenance", len(ctx.Models))).
						Info().
						Send(ctx)
					return nil
				}),
			BulkAction("service").
				Label("End maintenance").
				Icon(icons.CircleCheck).
				Style(buttonConfig.ButtonStyleOutline).
				Callback(func(ctx *ctxtable.TableBulkAction[telemetry.Host]) error {
					for _, h := range ctx.Models {
						telemetry.Default.SetMaintenance(ctx.Request.Context(), h.ID, false, database.ActorName(ctx))
					}
					notification.New(fmt.Sprintf("%d hosts back in service", len(ctx.Models))).
						Success().
						Send(ctx)
					return nil
				}),
			BulkAction("reboot").
				Label("Reboot").
				Icon(icons.RotateCw).
				Style(buttonConfig.ButtonStyleOutline).
				RequiresConfirmation().
				ConfirmationTitle("Reboot the selected hosts?").
				ConfirmationMessage("Each host is down for about 12 seconds.").
				Callback(func(ctx *ctxtable.TableBulkAction[telemetry.Host]) error {
					n := 0
					for _, h := range ctx.Models {
						if _, ok := telemetry.Default.Reboot(ctx.Request.Context(), h.ID, database.ActorName(ctx)); ok {
							n++
						}
					}
					notification.New(fmt.Sprintf("Rebooting %d hosts", n)).
						Info().
						Send(ctx)
					return nil
				}),
		)
	return tablesettings.Apply(HostTableSettings, t)
}

func rackOptions() [][2]string {
	out := make([][2]string, 0, len(telemetry.Racks))
	for _, r := range telemetry.Racks {
		out = append(out, [2]string{r, r})
	}
	return out
}

func pairs(options [][2]string) []collections.Pair[string, string] {
	out := make([]collections.Pair[string, string], 0, len(options))
	for _, o := range options {
		out = append(out, collections.Pair[string, string]{Key: o[0], Value: o[1]})
	}
	return out
}

// FleetMetrics are KPI tiles from the widget gallery. They poll every
// `every`; both pages use telemetry.LiveInterval, so the tiles move with
// the readings.
func FleetMetrics(slug string, every time.Duration) *gallery.Metrics {
	return gallery.NewMetrics(slug).
		Poll(every).
		SpanFull().
		MetricsFn(func(gallery.Ctx) []gallery.Metric {
			hosts := telemetry.Default.Snapshot()
			history := telemetry.Default.FleetHistory()
			up, hottest, hottestName := 0, 0.0, ""
			for _, h := range hosts {
				if h.Status != telemetry.Rebooting {
					up++
				}
				if h.Temp > hottest {
					hottest, hottestName = h.Temp, h.Name
				}
			}
			cpu, temp, power, alerts := trend(history)
			critical, warning, _ := telemetry.Default.OpenAlerts()
			last := func(v []float64) float64 {
				if len(v) == 0 {
					return 0
				}
				return v[len(v)-1]
			}
			return []gallery.Metric{
				gallery.NewMetric("Hosts up", fmt.Sprintf("%d / %d", up, len(hosts))).
					WithIcon(icons.Server).
					WithLink("/ops/hosts"),
				gallery.NewMetric("Fleet CPU", fmt.Sprintf("%.0f%%", last(cpu))).
					WithIcon(icons.Cpu).
					WithTrend(cpu...),
				gallery.NewMetric("Hottest package · "+hottestName, fmt.Sprintf("%.1f °C", hottest)).
					WithIcon(icons.Thermometer).
					WithTrend(temp...).
					WithLink("/ops/hosts?filter[hot]=true"),
				gallery.NewMetric("Power draw", fmt.Sprintf("%.1f kW", last(power))).
					WithIcon(icons.Zap).
					WithTrend(power...),
				gallery.NewMetric(fmt.Sprintf("Open alerts · %d critical", critical), fmt.Sprint(critical+warning)).
					WithIcon(icons.Siren).
					WithTrend(alerts...).
					WithLink("/ops/alerts").
					Inverted(),
			}
		})
}

// trend splits the last two minutes of fleet history into sparklines.
func trend(history []telemetry.Sample) (cpu, temp, power, alerts []float64) {
	if len(history) > 60 {
		history = history[len(history)-60:]
	}
	for _, s := range history {
		cpu = append(cpu, s.CPU)
		temp = append(temp, s.Temp)
		power = append(power, s.Power)
		alerts = append(alerts, s.Alerts)
	}
	return
}

// since writes how long ago a time was.
func since(t, now time.Time) string {
	d := now.Sub(t).Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	}
	return fmt.Sprintf("%dm ago", int(d.Minutes()))
}

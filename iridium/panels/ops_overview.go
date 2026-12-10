package panels

import (
	"fmt"
	"github.com/a-h/templ"
	"math"
	"net/http"
	"sort"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/alerts"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/hosts"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium-icons/icon/icons"
	layoutmgr "github.com/goiridium/iridium-layout-manager"
	gallery "github.com/goiridium/iridium-widget-gallery"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/widget/chart"
)

// NewOpsOverview is the Fleet monitor's dashboard, built with the
// iridium_layout_manager plugin. Each user starts with two pages and can add,
// rename and remove pages of their own: unlock it to add, drag, resize or
// remove widgets, and open Settings to change a page's columns and spacing. The widgets carry no titles of their
// own, so the grid reads as one surface; the block names appear in the
// layout manager's gallery. The widgets that show readings poll every half
// second, the history widgets every two seconds, and the open alerts table
// is Live, refreshed when the sampler pushes an SSE
// event. A new session starts from defaultFleetLayout and keeps its changes.
//
// The layout manager registers its routes under the page's slug, so the page
// lives at /ops/overview and NewOpsPanel redirects the panel's root to it.
func NewOpsOverview() *layoutmgr.LayoutManagerPage {
	timeline := fleetEvents()
	return layoutmgr.NewLayoutManagerPage("Overview", "/overview").
		Title("Fleet overview").
		Description("A simulated server room, with readings twice a second.").
		NavGroup("Monitor").
		NavIcon(icons.LayoutDashboard).
		NavOrder(0).
		HeaderComponents(fleetHelp(), preview.Button("fleet-overview")).
		ContentSize(enum.PageSize12Xl).
		// Compact padding: a page on the default spacing has 0.5rem between
		// its blocks at every screen size.
		CompactVerticalPadding().
		// Columns at every screen size: one on phones, two on large phones
		// and tablets, three on laptops, four on desktops. Settings lets each
		// user change them per screen size.
		GridColumns(map[string]int{"xs": 1, "sm": 2, "md": 2, "lg": 3, "xl": 4, "2xl": 4}).
		Settings().
		Blocks(
			layoutmgr.WidgetBlock("kpis", "Fleet figures", hosts.FleetMetrics("kpis", telemetry.LiveInterval)),
			layoutmgr.WidgetBlock("gauges", "Fleet load gauges", fleetGauges()),
			layoutmgr.WidgetBlock("racks", "Rack status", rackBoard(timeline)),
			layoutmgr.WidgetBlock("open-alerts", "Open alerts (live table)", alerts.TableWidget("open-alerts", alerts.OpenAlertsTable())),
			layoutmgr.WidgetBlock("events", "Hardware events", timeline),
			layoutmgr.WidgetBlock("hottest", "Hottest packages", hottestHosts()),
			layoutmgr.WidgetBlock("tracker", "Rack health tracker", rackTracker()),
			layoutmgr.WidgetBlock("chart", "CPU and temperature chart", fleetChart()),
		).
		LoadHook(func(*http.Request) (layoutmgr.LayoutState, error) {
			return defaultFleetLayout(), nil
		})
}

// defaultFleetLayout is the arrangement a new session starts from: the live
// state of the room first, its recent history second, both with compact
// spacing. Widths are columns of the four-column desktop grid.
func defaultFleetLayout() layoutmgr.LayoutState {
	block := func(kind string, cols int) layoutmgr.Block {
		return layoutmgr.Block{ID: "default-" + kind, Type: kind, Cols: cols}
	}
	return layoutmgr.LayoutState{Layouts: []layoutmgr.Layout{
		{Name: "Now", Spacing: layoutmgr.SpacingCompact, Blocks: []layoutmgr.Block{
			block("kpis", 4),
			block("gauges", 2), block("racks", 2),
			block("open-alerts", 2), block("hottest", 2),
		}},
		{Name: "History", Spacing: layoutmgr.SpacingCompact, Blocks: []layoutmgr.Block{
			block("chart", 4),
			block("tracker", 2), block("events", 2),
		}},
	}}
}

func fleetGauges() *gallery.Gauges {
	return gallery.NewGauges("gauges").
		Poll(telemetry.LiveInterval).
		GaugesFn(func(gallery.Ctx) []gallery.Gauge {
			var cpu, mem, inlet float64
			var power, capacity int
			up := 0
			for _, h := range telemetry.Default.Snapshot() {
				power += h.Power
				capacity += h.PowerCap
				inlet = math.Max(inlet, h.Inlet)
				if h.Status == telemetry.Rebooting {
					continue
				}
				up++
				cpu += h.CPU
				mem += h.Memory
			}
			if up > 0 {
				cpu, mem = cpu/float64(up), mem/float64(up)
			}
			return []gallery.Gauge{
				gallery.NewGauge("CPU", cpu, 100).
					WithDisplay(fmt.Sprintf("%.0f%%", cpu)).
					WithCaption("Mean of hosts up"),
				gallery.NewGauge("Memory", mem, 100).
					WithDisplay(fmt.Sprintf("%.0f%%", mem)).
					WithCaption("Mean of hosts up"),
				gallery.NewGauge("Power", float64(power), float64(capacity)).
					WithDisplay(fmt.Sprintf("%.1f kW", float64(power)/1000)).
					WithCaption(fmt.Sprintf("of %.1f kW capped", float64(capacity)/1000)),
				gallery.NewGauge("Warmest inlet", inlet, 40).
					WithDisplay(fmt.Sprintf("%.1f °C", inlet)).
					WithCaption("ASHRAE A1 limit 32 °C").
					WithTone(map[bool]gallery.Tone{true: gallery.ToneDanger, false: gallery.ToneSuccess}[inlet > 32]),
			}
		})
}

// rackBoard shows each rack's health. Its item action breaks the rack's
// cooling, and the event log renders again to show it.
func rackBoard(refresh ...interface{ GetSlug() string }) *gallery.StatusBoard {
	return gallery.NewStatusBoard("racks").
		Poll(telemetry.LiveInterval).
		ServicesFn(func(gallery.Ctx) []gallery.Service {
			hostsByRack := map[string][]telemetry.Host{}
			for _, h := range telemetry.Default.Snapshot() {
				hostsByRack[h.Rack] = append(hostsByRack[h.Rack], h)
			}
			var out []gallery.Service
			for _, rack := range telemetry.Racks {
				status, critical, warning, inlet, faults := gallery.StatusOperational, 0, 0, 0.0, 0
				for _, h := range hostsByRack[rack] {
					inlet = math.Max(inlet, h.Inlet)
					switch h.Status {
					case telemetry.Critical:
						critical++
					case telemetry.Warning:
						warning++
					}
					if h.Fault != "" {
						faults++
					}
				}
				switch {
				case critical > 0:
					status = gallery.StatusDown
				case warning > 0:
					status = gallery.StatusDegraded
				}
				detail := fmt.Sprintf("%d hosts · inlet %.1f °C", len(hostsByRack[rack]), inlet)
				if critical+warning > 0 {
					detail += fmt.Sprintf(" · %d critical, %d warning", critical, warning)
				}
				out = append(out, gallery.NewService(rack, status).
					WithKey(rack).
					WithDetail(detail).
					WithLink("/ops/hosts?filter[Rack]="+rack))
			}
			return out
		}).
		ItemActions(
			gallery.NewAction("cooling").
				Icon(icons.Snowflake).
				Tooltip("Fail this rack's cooling for two minutes. Inlet air warms by about 11 °C.").
				Ghost().
				IconOnly().
				Confirm("Fail the rack's cooling?", "Every host in the rack breathes air about 11 °C warmer for two minutes.").
				Callback(func(ctx *gallery.ActionCtx) error {
					var first uint
					for _, h := range telemetry.Default.Snapshot() {
						if h.Rack == ctx.Item() {
							first = h.ID
							break
						}
					}
					var watcher uint
					if iu, ok := ctx.User(); ok {
						watcher = iu.GetID()
					}
					if _, err := telemetry.Default.InjectFault(first, "cooling", 2, database.ActorName(ctx), watcher); err != nil {
						toast(ctx, "The cooling kept running", err.Error()+".", gallery.ToneWarning)
						return nil
					}
					ctx.Refresh(refresh...)
					toast(ctx, ctx.Item()+" cooling failed", "Inlet temperatures climb over the next few samples. You'll be notified when it trips an alert.", gallery.ToneWarning)
					return nil
				}),
		)
}

// hottestHosts ranks the hosts by package temperature.
func hottestHosts() *gallery.BarList {
	return gallery.NewBarList("hottest").
		Poll(telemetry.LiveInterval).
		Headings("Host", "°C").
		Limit(6).
		Tone(gallery.ToneWarning).
		ItemsFn(func(gallery.Ctx) []gallery.BarItem {
			list := telemetry.Default.Snapshot()
			sort.Slice(list, func(i, j int) bool { return list[i].Temp > list[j].Temp })
			out := make([]gallery.BarItem, 0, len(list))
			for _, h := range list {
				out = append(out, gallery.NewBarItem(h.Name, math.Round(h.Temp)).
					WithKey(h.Name).
					WithLink(fmt.Sprintf("/ops/hosts/%d", h.ID)))
			}
			return out
		})
}

// rackTracker shows each rack's worst state in ten-second blocks.
func rackTracker() *gallery.Tracker {
	tones := map[string]gallery.Tone{
		telemetry.Healthy:     gallery.ToneSuccess,
		telemetry.Warning:     gallery.ToneWarning,
		telemetry.Critical:    gallery.ToneDanger,
		telemetry.Maintenance: gallery.ToneNeutral,
		telemetry.Rebooting:   gallery.ToneInfo,
	}
	return gallery.NewTracker("rack-history").
		Poll(telemetry.Interval).
		Range("6 min ago", "now").
		TracksFn(func(gallery.Ctx) []gallery.Track {
			var out []gallery.Track
			for _, rack := range telemetry.Racks {
				var blocks []gallery.Block
				healthy := 0
				history := telemetry.Default.RackHistory(rack)
				for _, b := range history {
					if b.Status == telemetry.Healthy {
						healthy++
					}
					blocks = append(blocks, gallery.NewBlock(tones[b.Status], fmt.Sprintf("%s · %s · hottest %.0f °C", b.At.Local().Format("15:04:05"), b.Status, b.Hottest)))
				}
				summary := ""
				if len(history) > 0 {
					summary = fmt.Sprintf("%.0f%% healthy", float64(healthy)/float64(len(history))*100)
				}
				out = append(out, gallery.NewTrack(rack, blocks...).
					WithSummary(summary))
			}
			return out
		})
}

func fleetEvents() *gallery.Timeline {
	return gallery.NewTimeline("events").
		Poll(telemetry.Interval).
		Limit(8).
		EventsFn(func(gallery.Ctx) []gallery.Event {
			return hosts.TimelineEvents(telemetry.Default.Events(8, 0))
		})
}

// fleetChart is Iridium's own chart of the last three minutes, drawn when the
// page loads.
func fleetChart() *chart.ChartWidgetResolvable[*ctxwidget.Widget] {
	return chart.New[*ctxwidget.Widget]("fleet-history").
		ChartType("line").
		ChartDataFn(func(*ctxwidget.Widget) map[string]any {
			var at []string
			var cpu, temp []float64
			for _, s := range telemetry.Default.FleetHistory() {
				at = append(at, s.At.Local().Format("15:04:05"))
				cpu = append(cpu, s.CPU)
				temp = append(temp, s.Temp)
			}
			return map[string]any{
				"categories": at,
				"series": []map[string]any{
					{"name": "Mean CPU %", "data": cpu},
					{"name": "Hottest package °C", "data": temp},
				},
			}
		})
}

// fleetHelp is a "How it works" button whose popover explains the panel, so
// the page description can stay one line.
func fleetHelp() templ.Component {
	return templ.Raw(`<button type="button" class="ir-btn-outline" popovertarget="fleet-help">How it works</button>
<div id="fleet-help" popover class="demo-popover">
<h2>How the Fleet monitor works</h2>
<ul>
<li>Sixteen simulated hosts in three racks. Readings move twice a second, and the simulation samples every two seconds. <strong>Import hosts</strong> adds more.</li>
<li>Live tables refresh over SSE on every sample; the other widgets poll.</li>
<li>Inject a fault on the Hosts page, or fail a rack's cooling with the snowflake, and watch readings climb and alerts fire.</li>
<li>Click <strong>Edit</strong> to rearrange this page, add widgets or add pages of your own.</li>
</ul>
<button type="button" class="ir-btn-outline" popovertarget="fleet-help" popovertargetaction="hide">Close</button>
</div>`)
}

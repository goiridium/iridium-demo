package hosts

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/fleetui"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/sensors"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	gallery "github.com/goiridium/iridium-widget-gallery"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget/chart"
)

// NewHostPage is one host: load and cooling gauges in one row, above its
// power and cooling form, then a live table of its sensors, a chart of the
// last three minutes, and its details beside its event log. The route's {host} picks the record.
func NewHostPage() *pages.PanelFormRecordPage[telemetry.Host] {
	return PanelFormRecordPage("host", CoolingForm()).
		RecordParam("host").
		Route("/hosts/{host}").
		NavHidden().
		TabHidden().
		HeaderComponents(preview.Button("fleet-host")).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[telemetry.Host]) (string, error) {
			return ctx.Model.Name, nil
		}).
		DescriptionFn(func(ctx *ctxpanel.PanelPageRecord[telemetry.Host]) (string, error) {
			h := ctx.Model
			return fmt.Sprintf("%s · %s · %s · %s", telemetry.RoleLabel(h.Role), h.Model, h.Rack, h.Address), nil
		}).
		HeaderActions(
			RecordAction("maintenance").
				DriverFn(formDriver).
				Outline().
				Icon(icons.Wrench).
				LabelFn(func(ctx *ctxpanel.PanelPageRecord[telemetry.Host]) (string, error) {
					if ctx.Model != nil && ctx.Model.Maintenance {
						return "End maintenance", nil
					}
					return "Start maintenance", nil
				}).
				Callback(func(ctx *ctxpanel.PanelPageRecord[telemetry.Host]) error {
					h, _ := telemetry.Default.SetMaintenance(ctx.Request.Context(), ctx.Model.ID, !ctx.Model.Maintenance, database.ActorName(ctx))
					notification.New(h.Name + " is " + map[bool]string{true: "in maintenance", false: "back in service"}[h.Maintenance]).
						Info().
						Send(ctx)
					ctx.Reload()
					return nil
				}),
			RecordAction("reboot").
				DriverFn(formDriver).
				Label("Reboot").
				Outline().
				Icon(icons.RotateCw).
				RequiresConfirmation().
				ConfirmationTitle("Reboot this host?").
				ConfirmationMessage("It is down for about 12 seconds. A reboot clears its faults.").
				Callback(func(ctx *ctxpanel.PanelPageRecord[telemetry.Host]) error {
					if h, ok := telemetry.Default.Reboot(ctx.Request.Context(), ctx.Model.ID, database.ActorName(ctx)); ok {
						notification.New(h.Name + " is rebooting").
							Info().
							Send(ctx)
					}
					return nil
				}),
			RecordAction("inject").
				DriverFn(formDriver).
				Label("Inject fault").
				Icon(icons.Zap).
				ModalTitle("Inject a fault").
				ModalSubmitLabel("Inject").
				ModalMD().
				ModalForm(FaultForm()),
		).
		// Load gets more width for its three gauges; both cards are the
		// same height, so the row has no gaps.
		HeaderColumns(map[string]int{"xs": 1, "md": 5}).
		HeaderWidgets(loadGauges(), coolingGauges()).
		FooterColumns(map[string]int{"xs": 1, "xl": 2}).
		FooterWidgets(
			sensors.TableWidget("sensors", sensors.HostSensors()).
				SpanFull(),
			hostChart().
				SpanFull(),
			hostCard(),
			hostEvents(),
		).
		// A narrower page than the tables: the gauges and the form read better
		// with less width.
		ContentSize(enum.PageSize6Xl)
}

func hostFor(ctx interface {
	IntParam(string, int, int) (int, error)
}) (telemetry.Host, bool) {
	id, err := ctx.IntParam("host", 1, 999)
	if err != nil {
		return telemetry.Host{}, false
	}
	return telemetry.Default.Host(uint(id))
}

var gaugeTone = map[string]gallery.Tone{"ok": gallery.ToneSuccess, "warn": gallery.ToneWarning, "crit": gallery.ToneDanger}

// gauges is a polling set of the host's gauges; the header shows two of
// them, load and cooling, beside the details card.
func gauges(slug, title string, ico *icon.Icon, build func(h telemetry.Host) []gallery.Gauge) *gallery.Gauges {
	return gallery.NewGauges(slug).
		Title(title).
		Icon(ico).
		Poll(telemetry.Interval).
		GaugesFn(func(ctx gallery.Ctx) []gallery.Gauge {
			h, ok := hostFor(ctx)
			if !ok {
				return nil
			}
			return build(h)
		})
}

// loadGauges are the work the host is doing: CPU, memory and power.
func loadGauges() *gallery.Gauges {
	g := gauges("load", "Load", icons.Cpu, func(h telemetry.Host) []gallery.Gauge {
		lo, hi := telemetry.PowerRange(h.Role)
		return []gallery.Gauge{
			gallery.NewGauge("CPU", h.CPU, 100).
				WithDisplay(fmt.Sprintf("%.0f%%", h.CPU)).
				WithTone(gaugeTone[fleetui.Tone(h.CPU, 85, 95)]),
			gallery.NewGauge("Memory", h.Memory, 100).
				WithDisplay(fmt.Sprintf("%.0f%%", h.Memory)).
				WithTone(gaugeTone[fleetui.Tone(h.Memory, 85, 93)]),
			gallery.NewGauge("Power", float64(h.Power)-lo, hi-lo).
				WithDisplay(fmt.Sprintf("%d W", h.Power)).
				WithCaption(fmt.Sprintf("Cap %d W", h.PowerCap)),
		}
	})
	return g.Span(map[string]int{"xs": 1, "md": 3})
}

// coolingGauges are the host's package temperature and fans.
func coolingGauges() *gallery.Gauges {
	g := gauges("cooling", "Cooling", icons.Thermometer, func(h telemetry.Host) []gallery.Gauge {
		return []gallery.Gauge{
			gallery.NewGauge("Package", h.Temp, 105).
				WithDisplay(fmt.Sprintf("%.0f °C", h.Temp)).
				WithCaption(fmt.Sprintf("Inlet %.1f °C", h.Inlet)).
				WithTone(gaugeTone[fleetui.Tone(h.Temp, 76, 88)]),
			gallery.NewGauge("Fans", h.FanPct, 100).
				WithDisplay(fmt.Sprintf("%.0f%%", h.FanPct)).
				WithCaption(fmt.Sprintf("%d RPM", h.FanRPM)).
				WithTone(gaugeTone[map[bool]string{true: "crit", false: "ok"}[h.FanRPM < 1000 && h.Status != telemetry.Rebooting]]),
		}
	})
	return g.Span(map[string]int{"xs": 1, "md": 2})
}

// hostCard is the host's identity and state, refreshed with the gauges.
func hostCard() *gallery.InfoCard {
	return gallery.NewInfoCard("details").
		Title("Details").
		Icon(icons.ServerCog).
		Poll(telemetry.Interval).
		RowsFn(func(ctx gallery.Ctx) []gallery.Row {
			h, ok := hostFor(ctx)
			if !ok {
				return nil
			}
			tone := map[string]gallery.Tone{telemetry.Healthy: gallery.ToneSuccess, telemetry.Warning: gallery.ToneWarning, telemetry.Critical: gallery.ToneDanger}[h.Status]
			if tone == "" {
				tone = gallery.ToneNeutral
			}
			fault := h.Fault
			if fault == "" {
				fault = "None"
			}
			return []gallery.Row{
				gallery.BadgeRow("Status", gallery.NewBadge(h.Status, tone)),
				gallery.TextRow("Fault", fault),
				gallery.TextRow("Uptime", h.Uptime(telemetry.Default.Now())),
				gallery.CodeRow("Address", h.Address),
				gallery.TextRow("Disk", fmt.Sprintf("%.1f%% used", h.Disk)),
				gallery.TextRow("Network", fmt.Sprintf("%.0f Mbps", h.Network)),
			}
		})
}

// hostChart is Iridium's own chart of the last three minutes, drawn when the
// page loads.
func hostChart() *chart.ChartWidgetResolvable[*ctxwidget.Widget] {
	return chart.New[*ctxwidget.Widget]("history").
		Label("Last three minutes").
		ChartType("line").
		ChartDataFn(func(ctx *ctxwidget.Widget) (map[string]any, error) {
			id, _ := ctx.IntParam("host", 1, 999)
			var at []string
			var cpu, temp []float64
			for _, s := range telemetry.Default.HostHistory(uint(id)) {
				at = append(at, s.At.Format("15:04:05"))
				cpu = append(cpu, s.CPU)
				temp = append(temp, s.Temp)
			}
			return map[string]any{
				"categories": at,
				"series": []map[string]any{
					{"name": "CPU %", "data": cpu},
					{"name": "Package °C", "data": temp},
				},
			}, nil
		})
}

// hostEvents is the host's slice of the event log.
func hostEvents() *gallery.Timeline {
	return gallery.NewTimeline("events").
		Title("Events").
		Icon(icons.ScrollText).
		Poll(telemetry.Interval).
		Limit(8).
		EventsFn(func(ctx gallery.Ctx) []gallery.Event {
			id, _ := ctx.IntParam("host", 1, 999)
			return TimelineEvents(telemetry.Default.Events(8, uint(id)))
		})
}

// TimelineEvents turns fleet events into timeline entries.
func TimelineEvents(events []telemetry.Event) []gallery.Event {
	tones := map[string]gallery.Tone{"info": gallery.ToneInfo, "success": gallery.ToneSuccess, "warning": gallery.ToneWarning, "danger": gallery.ToneDanger}
	iconsFor := map[string]*icon.Icon{"info": icons.Info, "success": icons.CircleCheck, "warning": icons.TriangleAlert, "danger": icons.Siren}
	out := make([]gallery.Event, 0, len(events))
	for _, e := range events {
		ev := gallery.NewEvent(e.Title, e.At).
			WithIcon(iconsFor[e.Tone], tones[e.Tone])
		if e.Detail != "" {
			ev = ev.WithDescription(e.Detail)
		}
		if e.Actor != "" {
			ev = ev.By(e.Actor)
		}
		if e.HostID != 0 {
			ev = ev.WithLink(fmt.Sprintf("/ops/hosts/%d", e.HostID))
		}
		out = append(out, ev)
	}
	return out
}

//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Reading -source=./iridium/telemetry/alerts.go

package sensors

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/fleetui"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/tablesettings"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
)

// NewSensorsPage lists every sensor on every host: 128 readings that scroll
// in as you go and refresh live.
func NewSensorsPage() pages.IPanelPage {
	return PanelTablePage("sensors", GetSensorsTable()).
		Title("Sensors").
		NavLabel("Sensors").
		Description("Every sensor on every host, with its warning and critical thresholds. Readings refresh every two seconds.").
		NavGroup("Monitor").
		NavIcon(icons.Thermometer).
		NavOrder(2).
		HeaderComponents(preview.Button("fleet-sensors")).
		ContentSize(enum.PageSize12Xl)
}

// readings builds the rows from the latest sample. "host" filters by host ID
// and "attention" keeps sensors past a threshold.
func readings(hostID uint) *slicedriver.SliceDriver[telemetry.Reading] {
	rows := telemetry.Default.Readings()
	if hostID != 0 {
		kept := rows[:0]
		for _, r := range rows {
			if r.HostID == hostID {
				kept = append(kept, r)
			}
		}
		rows = kept
	}
	return slicedriver.New(&rows, &sync.RWMutex{}).
		WithFilter("HostID", func(r *telemetry.Reading, f driver.Filter) bool {
			for _, v := range f.GetAll() {
				if v == strconv.Itoa(int(r.HostID)) {
					return true
				}
			}
			return len(f.GetAll()) == 0
		}).
		WithFilter("attention", func(r *telemetry.Reading, f driver.Filter) bool {
			return f.Get() != "true" || r.State == telemetry.SensorWarn || r.State == telemetry.SensorCrit
		})
}

// GetSensorsTable is the live table of every sensor.
// SensorTableSettings are the sensors table's per-user settings and defaults.
var SensorTableSettings = tablesettings.Table{
	Key:   "fleet-sensors",
	Title: "Sensors table",
	Defaults: database.TablePreferences{
		Density: "comfortable", Pagination: "full", Infinite: true, Live: true, RowColours: true,
	},
	OptionalColumns: []collections.Pair[string, string]{
		{Key: "Rack", Value: "Rack"},
		{Key: "Kind", Value: "Kind"},
		{Key: "Warn", Value: "Thresholds"},
	},
	Tabs:     pairs(telemetry.SensorKinds()),
	RowTints: true,
}

func GetSensorsTable() *ReadingTable {
	t := Table().
		ID(telemetry.FEID+"-sensors").
		PerPage(40, 80, 160).
		DriverFn(func(*ctxdriver.TableResolve) (driver.IDriver[telemetry.Reading], error) {
			return readings(0), nil
		}).
		TitleIcon(icons.Thermometer).
		Title("Sensor readings").
		EmptyMessage("No sensors match these filters.").
		RowBackgroundColorFn(func(ctx *ctxtable.TableRowAction[telemetry.Reading]) (string, error) {
			if !SensorTableSettings.For(ctx).RowColours {
				return "", nil
			}
			return rowTint(ctx)
		}).
		ClickURLFn(func(ctx *ctxdriver.TableRow[telemetry.Reading]) (string, error) {
			return fleetui.HostURL(ctx.Model.HostID), nil
		}).
		Columns(readingColumns(true)...).
		Filters(
			TabFilter("Kind").
				AboveTable().
				TabsFn(SensorTableSettings.VisibleTabs).
				HiddenFn(SensorTableSettings.NoTabs),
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
			SelectFilter("Rack").
				Options(pairs(rackOptions())),
			SelectFilter("State").
				Options(pairs([][2]string{{telemetry.SensorOK, "OK"}, {telemetry.SensorWarn, "Warning"}, {telemetry.SensorCrit, "Critical"}, {telemetry.SensorOff, "Offline"}})),
			SwitchFilter("attention").
				Label("Past a threshold").
				Pinned().
				Inline(),
		)
	return tablesettings.Apply(SensorTableSettings, t)
}

// HostSensors is one host's sensors, for the host's page.
func HostSensors() *ReadingTable {
	return Table().
		ID(telemetry.FEID + "-host-sensors").
		Live().
		PerPage(10).
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[telemetry.Reading], error) {
			id, err := ctx.IntParam("host", 1, 999)
			if err != nil {
				return nil, err
			}
			return readings(uint(id)), nil
		}).
		TitleIcon(icons.Activity).
		Title("Sensors · live").
		RowBackgroundColorFn(rowTint).
		Columns(readingColumns(false)...)
}

func rowTint(ctx *ctxtable.TableRowAction[telemetry.Reading]) (string, error) {
	switch ctx.Model.State {
	case telemetry.SensorCrit:
		return fleetui.RowTint(telemetry.Critical), nil
	case telemetry.SensorWarn:
		return fleetui.RowTint(telemetry.Warning), nil
	case telemetry.SensorOff:
		return fleetui.RowTint(telemetry.Rebooting), nil
	}
	return "", nil
}

var stateColors = map[string]string{telemetry.SensorOK: "#16a34a", telemetry.SensorWarn: "#d97706", telemetry.SensorCrit: "#dc2626", telemetry.SensorOff: "#64748b"}

func readingColumns(withHost bool) []table.IColumnResolvable[telemetry.Reading] {
	// The sensors page can hide columns in its settings; a host's own sensor
	// table shows them all.
	hidden := func(column string) func(*ctxdriver.Column) (bool, error) {
		return func(ctx *ctxdriver.Column) (bool, error) {
			if !withHost {
				return false, nil
			}
			return SensorTableSettings.Hidden(column)(ctx)
		}
	}
	var cols []table.IColumnResolvable[telemetry.Reading]
	if withHost {
		cols = append(cols,
			TextColumn("Host").
				Sortable().
				Searchable(),
			TextColumn("Rack").
				ExcludeFn(hidden("Rack")).
				Sortable().
				Toggleable(),
		)
	}
	return append(cols,
		TextColumn("Sensor").
			Sortable().
			Searchable(),
		TextColumn("Kind").
			ExcludeFn(hidden("Kind")).
			Sortable().
			Toggleable().
			StateFn(func(v string, _ *ctxdriver.TableCell[telemetry.Reading]) (string, error) {
				for _, k := range telemetry.SensorKinds() {
					if k[0] == v {
						return k[1], nil
					}
				}
				return v, nil
			}),
		CustomColumn("Value").
			Label("Reading").
			Sortable().
			ComponentFn(func(ctx *ctxdriver.TableCell[telemetry.Reading]) (templ.Component, error) {
				r := ctx.Model
				tone := map[string]string{telemetry.SensorWarn: "warn", telemetry.SensorCrit: "crit"}[r.State]
				if tone == "" {
					tone = "ok"
				}
				return fleetui.Chip(telemetry.FormatValue(r.Value, r.Unit), tone), nil
			}),
		TextColumn("Warn").
			Label("Thresholds").
			ExcludeFn(hidden("Warn")).
			StateFn(func(_ string, ctx *ctxdriver.TableCell[telemetry.Reading]) (string, error) {
				r := ctx.Model
				if r.Warn == 0 && r.Crit == 0 {
					return "—", nil
				}
				sign := "≥"
				if r.Below {
					sign = "≤"
				}
				return fmt.Sprintf("warn %s %s · crit %s %s", sign, telemetry.FormatValue(r.Warn, r.Unit), sign, telemetry.FormatValue(r.Crit, r.Unit)), nil
			}),
		BadgeColumn("State").
			Sortable().
			StateFn(func(v string, _ *ctxdriver.TableCell[telemetry.Reading]) (string, error) {
				return map[string]string{telemetry.SensorOK: "OK", telemetry.SensorWarn: "Warning", telemetry.SensorCrit: "Critical", telemetry.SensorOff: "Offline"}[v], nil
			}).
			CustomColorFn(func(ctx *ctxdriver.TableCell[telemetry.Reading]) (string, error) {
				return stateColors[ctx.Model.State], nil
			}),
	)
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

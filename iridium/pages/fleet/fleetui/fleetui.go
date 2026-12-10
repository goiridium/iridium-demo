// Package fleetui renders the small pieces the Fleet monitor's tables and
// forms share: usage bars, temperature chips and status colours.
package fleetui

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
)

// StatusColors colour host statuses in badges.
var StatusColors = map[string]string{
	telemetry.Healthy:     "#16a34a",
	telemetry.Warning:     "#d97706",
	telemetry.Critical:    "#dc2626",
	telemetry.Maintenance: "#64748b",
	telemetry.Rebooting:   "#2563eb",
}

// SeverityColors colour alert severities.
var SeverityColors = map[string]string{"critical": "#dc2626", "warning": "#d97706", "info": "#2563eb"}

// AlertStatusColors colour alert statuses.
var AlertStatusColors = map[string]string{
	telemetry.Firing:       "#dc2626",
	telemetry.Acknowledged: "#d97706",
	telemetry.Silenced:     "#64748b",
	telemetry.Resolved:     "#16a34a",
}

// RowTint is a table row's background for a host status.
func RowTint(status string) string {
	switch status {
	case telemetry.Critical:
		return "color-mix(in oklab, #dc2626 12%, transparent)"
	case telemetry.Warning:
		return "color-mix(in oklab, #f59e0b 10%, transparent)"
	case telemetry.Rebooting, telemetry.Maintenance:
		return "color-mix(in oklab, #64748b 10%, transparent)"
	}
	return ""
}

// Tone is ok, warn or crit for a value against two thresholds.
func Tone(v, warn, crit float64) string {
	switch {
	case crit > 0 && v >= crit:
		return "crit"
	case warn > 0 && v >= warn:
		return "warn"
	}
	return "ok"
}

// Bar is a usage bar with its value beside it.
func Bar(value, max float64, label, tone string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		pct := 0.0
		if max > 0 {
			pct = min(100, value/max*100)
		}
		_, err := fmt.Fprintf(w, `<span class="demo-meter" data-tone="%s" role="meter" aria-valuenow="%.0f" aria-valuemin="0" aria-valuemax="%.0f"><span style="width:%.1f%%"></span></span><span class="demo-meter-label">%s</span>`,
			tone, value, max, pct, templ.EscapeString(label))
		return err
	})
}

// Chip is a coloured reading, such as a temperature.
func Chip(label, tone string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := fmt.Fprintf(w, `<span class="demo-chip" data-tone="%s">%s</span>`, tone, templ.EscapeString(label))
		return err
	})
}

// HostURL is a host's page. Row clicks take a URL as written, not relative
// to the panel, so it includes the panel's path.
func HostURL(id uint) string {
	return fmt.Sprintf("/ops/hosts/%d", id)
}

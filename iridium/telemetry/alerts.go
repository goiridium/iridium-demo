package telemetry

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Rule raises an alert when a host's metric stays past a threshold for a
// while. The rules table and its live form edit Fleet.Rules directly through
// a slice driver; the sampler evaluates them on its next step.
type Rule struct {
	ID         uint
	Name       string
	Metric     string
	Comparator string // ">" or "<"
	Threshold  float64
	For        int // seconds the breach must last
	Severity   string
	Scope      string // a rack, or "" for every rack
	Enabled    bool
	Runbook    string
	CreatedBy  string
}

// Metric describes one reading a rule can watch.
type Metric struct {
	Key, Label, Unit string
	Min, Max, Step   float64
	Default          float64
	Comparator       string
}

// Metrics are the readings rules can watch.
var Metrics = []Metric{
	{"temp", "CPU package temperature", "°C", 30, 110, 1, 80, ">"},
	{"inlet", "Inlet air temperature", "°C", 15, 45, 0.5, 27, ">"},
	{"cpu", "CPU utilisation", "%", 0, 100, 1, 90, ">"},
	{"memory", "Memory used", "%", 0, 100, 1, 90, ">"},
	{"fan", "Fan speed", "RPM", 0, 12000, 100, 1000, "<"},
	{"power", "Power draw", "W", 0, 1500, 10, 1200, ">"},
	{"disk", "Disk used", "%", 0, 100, 1, 90, ">"},
	{"network", "Network throughput", "Mbps", 0, 2000, 10, 1000, ">"},
}

// MetricFor finds a metric by key.
func MetricFor(key string) Metric {
	for _, m := range Metrics {
		if m.Key == key {
			return m
		}
	}
	return Metrics[0]
}

// Value reads a metric from a host.
func (h Host) Value(metric string) float64 {
	switch metric {
	case "temp":
		return h.Temp
	case "inlet":
		return h.Inlet
	case "cpu":
		return h.CPU
	case "memory":
		return h.Memory
	case "fan":
		return float64(h.FanRPM)
	case "power":
		return float64(h.Power)
	case "disk":
		return h.Disk
	case "network":
		return h.Network
	}
	return 0
}

// Describe writes the rule's condition: "CPU package temperature > 85 °C for 6 s".
func (r Rule) Describe() string {
	m := MetricFor(r.Metric)
	s := fmt.Sprintf("%s %s %s", m.Label, r.Comparator, FormatValue(r.Threshold, m.Unit))
	if r.For > 0 {
		s += fmt.Sprintf(" for %d s", r.For)
	}
	return s
}

// Breached reports whether a value is past the rule's threshold.
func (r Rule) Breached(v float64) bool {
	if r.Comparator == "<" {
		return v < r.Threshold
	}
	return v > r.Threshold
}

// Applies reports whether the rule watches a host.
func (r Rule) Applies(h Host) bool {
	return (r.Scope == "" || r.Scope == h.Rack) && !h.Maintenance && h.Status != Rebooting
}

// FormatValue writes a reading with its unit.
func FormatValue(v float64, unit string) string {
	switch unit {
	case "RPM", "W", "Mbps":
		return fmt.Sprintf("%.0f %s", v, unit)
	case "%":
		return fmt.Sprintf("%.0f%%", v)
	}
	return fmt.Sprintf("%.1f %s", v, unit)
}

func defaultRules() []Rule {
	return []Rule{
		{1, "CPU package critical", "temp", ">", 88, 4, "critical", "", true, "Check the fans, then drain the host before it throttles or trips.", "Fleet defaults"},
		{2, "CPU running warm", "temp", ">", 76, 8, "warning", "", true, "Look for a busy process or a fan curve that is too quiet.", "Fleet defaults"},
		{3, "Fan stalled", "fan", "<", 1000, 2, "critical", "", true, "Replace the fan module. The host is passively cooled until then.", "Fleet defaults"},
		{4, "Sustained CPU saturation", "cpu", ">", 95, 10, "warning", "", true, "Find the process with top; restart it or move its traffic.", "Fleet defaults"},
		{5, "Memory pressure", "memory", ">", 93, 4, "warning", "", true, "Restart the leaking service before the OOM killer picks one.", "Fleet defaults"},
		{6, "Disk almost full", "disk", ">", 90, 0, "critical", "", true, "Rotate logs and clear old snapshots.", "Fleet defaults"},
		{7, "Inlet above ASHRAE A1", "inlet", ">", 32, 6, "warning", "", true, "Check the rack's cooling unit and blanking panels.", "Fleet defaults"},
		{8, "GPU rack drawing hard", "power", ">", 1290, 10, "info", "Rack B1", false, "Informational: the GPU nodes are close to their power cap.", "Fleet defaults"},
	}
}

// Alert statuses.
const (
	Firing       = "firing"
	Acknowledged = "acknowledged"
	Silenced     = "silenced"
	Resolved     = "resolved"
)

// Alert is one rule firing on one host.
type Alert struct {
	ID            uint
	RuleID        uint
	Rule          string
	HostID        uint
	Host          string
	Rack          string
	Severity      string
	Metric        string
	Condition     string
	Value         float64 // when it fired
	Current       float64 // the latest reading while open
	Unit          string
	Status        string
	RaisedAt      time.Time
	ResolvedAt    time.Time
	AckedBy       string
	Note          string
	SilencedUntil time.Time
	// SilenceMinutes is the silence form's choice; it is not stored state.
	SilenceMinutes int
}

// Open reports whether the alert still needs attention.
func (a Alert) Open() bool { return a.Status != Resolved }

const alertLimit = 400

// evaluate checks every rule against every host. The caller holds Mu.
func (f *Fleet) evaluate(now time.Time) []raisedAlert {
	var raised []raisedAlert
	open := map[[2]uint]int{}
	for i, a := range f.Alerts {
		if a.Open() {
			open[[2]uint{a.RuleID, a.HostID}] = i
		}
	}
	for _, r := range f.Rules {
		for hi := range f.Hosts {
			h := &f.Hosts[hi]
			key := [2]uint{r.ID, h.ID}
			v := h.Value(r.Metric)
			idx, isOpen := open[key]
			if !r.Enabled || !r.Applies(*h) {
				delete(f.breaches, key)
				continue
			}
			if isOpen {
				f.Alerts[idx].Current = v
			}
			if !r.Breached(v) {
				delete(f.breaches, key)
				if isOpen {
					f.resolve(idx, now, "back within limits")
				}
				continue
			}
			since, ok := f.breaches[key]
			if !ok {
				since = now
				f.breaches[key] = now
			}
			if isOpen {
				a := &f.Alerts[idx]
				if a.Status == Silenced && now.After(a.SilencedUntil) {
					a.Status = Firing
					f.log(Event{Title: a.Rule + " on " + a.Host + " is firing again", Detail: "The silence ended and the condition still holds.", Tone: toneFor(a.Severity), HostID: a.HostID})
				}
				continue
			}
			if now.Sub(since) < time.Duration(r.For)*time.Second {
				continue
			}
			m := MetricFor(r.Metric)
			f.nextAlert++
			a := Alert{
				ID:        f.nextAlert,
				RuleID:    r.ID,
				Rule:      r.Name,
				HostID:    h.ID,
				Host:      h.Name,
				Rack:      h.Rack,
				Severity:  r.Severity,
				Metric:    m.Label,
				Condition: fmt.Sprintf("%s %s", r.Comparator, FormatValue(r.Threshold, m.Unit)),
				Value:     v,
				Current:   v,
				Unit:      m.Unit,
				Status:    Firing,
				RaisedAt:  now,
			}
			f.Alerts = append(f.Alerts, a)
			open[key] = len(f.Alerts) - 1
			f.log(Event{Title: r.Name + " on " + h.Name, Detail: fmt.Sprintf("%s at %s (%s).", m.Label, FormatValue(v, m.Unit), a.Condition), Tone: toneFor(r.Severity), HostID: h.ID})
			if w := f.watcherFor(h); w != 0 && !f.quiet {
				raised = append(raised, raisedAlert{alert: a, watcher: w})
			}
		}
	}
	// Rules that were deleted resolve their alerts.
	for i := range f.Alerts {
		a := &f.Alerts[i]
		if a.Open() && !slices.ContainsFunc(f.Rules, func(r Rule) bool { return r.ID == a.RuleID }) {
			f.resolve(i, now, "rule deleted")
		}
	}
	if len(f.Alerts) > alertLimit {
		drop := len(f.Alerts) - alertLimit
		kept := f.Alerts[:0]
		for _, a := range f.Alerts {
			if drop > 0 && !a.Open() {
				drop--
				continue
			}
			kept = append(kept, a)
		}
		f.Alerts = kept
	}
	return raised
}

func (f *Fleet) resolve(i int, now time.Time, why string) {
	a := &f.Alerts[i]
	a.Status = Resolved
	a.ResolvedAt = now
	f.log(Event{Title: a.Rule + " resolved on " + a.Host, Detail: strings.ToUpper(why[:1]) + why[1:] + ".", Tone: "success", HostID: a.HostID})
}

func (f *Fleet) resolveWhere(match func(*Alert) bool, why string) {
	for i := range f.Alerts {
		if f.Alerts[i].Open() && match(&f.Alerts[i]) {
			f.resolve(i, f.now, why)
		}
	}
}

func toneFor(severity string) string {
	switch severity {
	case "critical":
		return "danger"
	case "warning":
		return "warning"
	}
	return "info"
}

// AlertsSnapshot copies the alerts, newest first.
func (f *Fleet) AlertsSnapshot() []Alert {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	out := slices.Clone(f.Alerts)
	slices.Reverse(out)
	return out
}

// OpenAlerts counts open alerts by severity.
func (f *Fleet) OpenAlerts() (critical, warning, info int) {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	for _, a := range f.Alerts {
		if !a.Open() || a.Status == Silenced {
			continue
		}
		switch a.Severity {
		case "critical":
			critical++
		case "warning":
			warning++
		default:
			info++
		}
	}
	return
}

// Acknowledge marks alerts as seen, with an optional note.
func (f *Fleet) Acknowledge(ctx context.Context, ids []uint, note, actor string) int {
	return f.updateAlerts(ctx, ids, func(a *Alert) bool {
		if a.Status != Firing && a.Status != Silenced {
			return false
		}
		a.Status, a.AckedBy = Acknowledged, actor
		if note != "" {
			a.Note = note
		}
		f.log(Event{Title: actor + " acknowledged " + a.Rule + " on " + a.Host, Detail: note, Actor: actor, Tone: "info", HostID: a.HostID})
		return true
	})
}

// Silence hides alerts for a while; they fire again if the condition holds
// when it ends.
func (f *Fleet) Silence(ctx context.Context, ids []uint, minutes int, note, actor string) int {
	minutes = min(max(minutes, 1), 120)
	return f.updateAlerts(ctx, ids, func(a *Alert) bool {
		if !a.Open() {
			return false
		}
		a.Status, a.SilencedUntil = Silenced, f.now.Add(time.Duration(minutes)*time.Minute)
		if note != "" {
			a.Note = note
		}
		f.log(Event{Title: fmt.Sprintf("%s silenced %s on %s for %d min", actor, a.Rule, a.Host, minutes), Detail: note, Actor: actor, Tone: "info", HostID: a.HostID})
		return true
	})
}

// Resolve closes alerts by hand. They fire again if the condition holds.
func (f *Fleet) Resolve(ctx context.Context, ids []uint, actor string) int {
	return f.updateAlerts(ctx, ids, func(a *Alert) bool {
		if !a.Open() {
			return false
		}
		a.Status, a.ResolvedAt = Resolved, f.now
		key := [2]uint{a.RuleID, a.HostID}
		delete(f.breaches, key)
		f.log(Event{Title: actor + " resolved " + a.Rule + " on " + a.Host, Actor: actor, Tone: "success", HostID: a.HostID})
		return true
	})
}

func (f *Fleet) updateAlerts(ctx context.Context, ids []uint, apply func(*Alert) bool) int {
	f.Mu.Lock()
	n := 0
	for i := range f.Alerts {
		if slices.Contains(ids, f.Alerts[i].ID) && apply(&f.Alerts[i]) {
			n++
		}
	}
	f.updateStatuses()
	f.Mu.Unlock()
	if n > 0 {
		Changed(ctx)
	}
	return n
}

// Match is a host a rule would fire on, with its reading.
type Match struct {
	Host  string
	Value float64
}

// Matches lists the hosts past a rule's threshold right now, ignoring how
// long it must last. The rule form shows it as you edit.
func (f *Fleet) Matches(r Rule) (matches []Match, watched int) {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	for _, h := range f.Hosts {
		if !r.Applies(h) {
			continue
		}
		watched++
		if v := h.Value(r.Metric); r.Breached(v) {
			matches = append(matches, Match{Host: h.Name, Value: v})
		}
	}
	return matches, watched
}

// RuleLogged notes a change to the rules in the event log.
func (f *Fleet) RuleLogged(title, actor string) {
	f.Mu.Lock()
	f.log(Event{Title: title, Actor: actor, Tone: "info"})
	f.Mu.Unlock()
}

// Sensors //

// Reading is one sensor on one host, as the sensors table lists them.
type Reading struct {
	ID        uint
	HostID    uint
	Host      string
	Rack      string
	Sensor    string
	Kind      string
	Value     float64
	Unit      string
	Warn      float64
	Crit      float64
	Below     bool // the thresholds are minimums
	State     string
	UpdatedAt time.Time
}

// Sensor states.
const (
	SensorOK   = "ok"
	SensorWarn = "warn"
	SensorCrit = "crit"
	SensorOff  = "offline"
)

// SensorKinds are the kinds of sensor, as the table filters them.
func SensorKinds() [][2]string {
	return [][2]string{{"temperature", "Temperature"}, {"fan", "Fan"}, {"power", "Power"}, {"utilisation", "Utilisation"}, {"storage", "Storage"}, {"network", "Network"}}
}

// Readings lists every sensor of every host from the latest sample.
func (f *Fleet) Readings() []Reading {
	hosts := f.Snapshot()
	out := make([]Reading, 0, len(hosts)*8)
	for _, h := range hosts {
		add := func(n uint, sensor, kind string, v float64, unit string, warn, crit float64, below bool) {
			r := Reading{ID: h.ID*100 + n, HostID: h.ID, Host: h.Name, Rack: h.Rack, Sensor: sensor, Kind: kind, Value: v, Unit: unit, Warn: warn, Crit: crit, Below: below, State: SensorOK, UpdatedAt: h.UpdatedAt}
			past := func(t float64) bool {
				if below {
					return v < t
				}
				return v > t
			}
			switch {
			case h.Status == Rebooting && kind != "temperature":
				r.State = SensorOff
			case crit != 0 && past(crit):
				r.State = SensorCrit
			case warn != 0 && past(warn):
				r.State = SensorWarn
			}
			out = append(out, r)
		}
		add(1, "CPU package", "temperature", h.Temp, "°C", 76, 88, false)
		add(2, "Inlet air", "temperature", h.Inlet, "°C", 27, 32, false)
		add(3, "System fan", "fan", float64(h.FanRPM), "RPM", 1500, 1000, true)
		add(4, "PSU output", "power", float64(h.Power), "W", float64(h.PowerCap)*0.9, float64(h.PowerCap)*0.99, false)
		add(5, "CPU", "utilisation", h.CPU, "%", 85, 95, false)
		add(6, "Memory", "utilisation", h.Memory, "%", 85, 93, false)
		add(7, "Root volume", "storage", h.Disk, "%", 80, 90, false)
		add(8, "Uplink", "network", h.Network, "Mbps", 0, 0, false)
	}
	return out
}

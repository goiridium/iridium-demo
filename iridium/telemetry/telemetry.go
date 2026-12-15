// Package telemetry simulates a small server room for the Fleet monitor panel:
// sixteen hosts in three racks, each with CPU, memory, temperature, fan,
// power, disk and network sensors. A sampler moves every sensor every two
// seconds, a rule engine raises and resolves alerts from the readings, and
// every change refreshes the panel's live tables over SSE.
//
// The fleet is held in memory. The panel's tables and forms read it through
// slice drivers.
package telemetry

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/goiridium/iridium/network/sse"
)

// FEID prefixes every live table of the fleet, so one SSE event refreshes them
// all.
const FEID = "fleet"

// HostFormID prefixes the power and cooling forms, which warn when a host
// reboots while someone is editing it.
const HostFormID = "fleet-host-form"

// Interval is how often the sampler reads the sensors.
const Interval = 2 * time.Second

// Host statuses.
const (
	Healthy     = "healthy"
	Warning     = "warning"
	Critical    = "critical"
	Maintenance = "maintenance"
	Rebooting   = "rebooting"
)

// Host is one server and its latest readings.
type Host struct {
	ID          uint
	Name        string
	Rack        string
	Role        string
	Model       string
	Address     string
	Status      string
	CPU         float64 // utilisation, %
	Memory      float64 // %
	Temp        float64 // CPU package, °C
	Inlet       float64 // °C
	FanRPM      int
	FanPct      float64
	Power       int     // W
	Disk        float64 // %
	Network     float64 // Mbps
	Throttled   bool
	BootedAt    time.Time
	Fault       string // the active fault's label, if any
	FanProfile  string // quiet, balanced or performance
	FanFloor    int    // minimum fan duty, %
	PowerCap    int    // W
	Maintenance bool
	Notes       string
	Imported    bool // added through the import page
	UpdatedAt   time.Time
}

// Uptime is how long the host has been up, rounded for display.
func (h Host) Uptime(now time.Time) string {
	if h.Status == Rebooting {
		return "rebooting"
	}
	d := now.Sub(h.BootedAt)
	switch {
	case d >= 24*time.Hour:
		return fmt.Sprintf("%dd %dh", int(d.Hours())/24, int(d.Hours())%24)
	case d >= time.Hour:
		return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
	default:
		return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
	}
}

// role describes how a kind of server behaves.
type role struct {
	label            string
	idleW, maxW      float64
	cpu, mem         float64
	heat             float64
	netPerCPU        float64
	defaultCap       int
	defaultFanFloor  int
	defaultProfile   string
	model            string
	diskBase, diskUp float64
}

var roles = map[string]role{
	"web":     {"Web", 90, 280, 34, 44, 1.0, 9, 260, 20, "balanced", "1U compute", 38, 0},
	"api":     {"API", 100, 300, 44, 56, 1.0, 12, 280, 20, "balanced", "1U compute", 42, 0},
	"db":      {"Database", 140, 420, 50, 78, 1.05, 7, 400, 30, "performance", "2U compute", 61, 0.004},
	"cache":   {"Cache", 80, 220, 24, 84, 0.95, 16, 200, 20, "quiet", "1U compute", 22, 0},
	"storage": {"Storage", 110, 320, 18, 38, 0.9, 6, 300, 25, "quiet", "4U storage", 71, 0.01},
	"gpu":     {"GPU", 260, 1400, 68, 58, 1.18, 3, 1300, 35, "performance", "4U accelerator", 34, 0},
}

// RoleOptions are the roles, keyed as hosts store them.
func RoleOptions() [][2]string {
	return [][2]string{{"web", "Web"}, {"api", "API"}, {"db", "Database"}, {"cache", "Cache"}, {"storage", "Storage"}, {"gpu", "GPU"}}
}

// RoleLabel names a role.
func RoleLabel(key string) string {
	if r, ok := roles[key]; ok {
		return r.label
	}
	return key
}

// Racks are the racks, in floor order.
var Racks = []string{"Rack A1", "Rack A2", "Rack B1"}

var rackInlet = map[string]float64{"Rack A1": 22.4, "Rack A2": 23.1, "Rack B1": 24.2}

// Fleet holds the hosts, rules, alerts and history. Mu guards everything; the
// slice drivers over Rules take it too.
type Fleet struct {
	Mu     sync.RWMutex
	Hosts  []Host
	Rules  []Rule
	Alerts []Alert

	rng       *rand.Rand
	now       time.Time
	paused    bool
	faults    []fault
	reboots   map[uint]int
	breaches  map[[2]uint]time.Time
	events    []Event
	history   map[uint]*ring
	fleet     *ring
	racks     map[string]*rackTrack
	nextAlert uint
	steps     int
	quiet     bool // warming up: no notifications or SSE
	onAlert   func(context.Context, Alert, uint)
}

// Default is the fleet the panel shows.
var Default = New(rand.New(rand.NewPCG(42, 1701)), time.Now())

// New builds the fleet and runs it for five minutes, so the charts and
// trackers have history on the first visit.
func New(rng *rand.Rand, now time.Time) *Fleet {
	f := &Fleet{
		rng:      rng,
		reboots:  map[uint]int{},
		breaches: map[[2]uint]time.Time{},
		history:  map[uint]*ring{},
		fleet:    newRing(historySize),
		racks:    map[string]*rackTrack{},
		Rules:    defaultRules(),
	}
	layout := []struct{ rack, name, role string }{
		{"Rack A1", "web-01", "web"}, {"Rack A1", "web-02", "web"}, {"Rack A1", "web-03", "web"},
		{"Rack A1", "api-01", "api"}, {"Rack A1", "api-02", "api"}, {"Rack A1", "cache-01", "cache"},
		{"Rack A2", "db-01", "db"}, {"Rack A2", "db-02", "db"}, {"Rack A2", "db-03", "db"},
		{"Rack A2", "stor-01", "storage"}, {"Rack A2", "stor-02", "storage"},
		{"Rack B1", "gpu-01", "gpu"}, {"Rack B1", "gpu-02", "gpu"}, {"Rack B1", "gpu-03", "gpu"},
		{"Rack B1", "api-03", "api"}, {"Rack B1", "web-04", "web"},
	}
	start := now.Add(-time.Duration(warmupSteps) * Interval)
	for i, l := range layout {
		r := roles[l.role]
		inlet := rackInlet[l.rack]
		h := Host{
			ID:         uint(i + 1),
			Name:       l.name,
			Rack:       l.rack,
			Role:       l.role,
			Model:      r.model,
			Address:    fmt.Sprintf("10.20.%d.%d", slices.Index(Racks, l.rack)+1, 10+i),
			Status:     Healthy,
			CPU:        r.cpu,
			Memory:     r.mem,
			Inlet:      inlet,
			Temp:       inlet + 25,
			Disk:       r.diskBase + rng.Float64()*8,
			BootedAt:   start.Add(-time.Duration(3+rng.IntN(60*24*40)) * time.Minute),
			FanProfile: r.defaultProfile,
			FanFloor:   r.defaultFanFloor,
			PowerCap:   r.defaultCap,
		}
		f.Hosts = append(f.Hosts, h)
		f.history[h.ID] = newRing(historySize)
	}
	for _, rack := range Racks {
		f.racks[rack] = &rackTrack{}
	}
	f.quiet = true
	for i := range warmupSteps {
		f.step(start.Add(time.Duration(i+1) * Interval))
	}
	f.quiet = false
	return f
}

const warmupSteps = 150

// Start samples the fleet until ctx ends. ctx carries the app
// (app.Context), whose broker refreshes the fleet's tables and through which
// the alert hook sends its notifications.
func Start(ctx context.Context, every time.Duration) {
	go func() {
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		// Between samples the Hosts page's readings keep moving.
		live := time.NewTicker(LiveInterval)
		defer live.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				Default.Step(ctx, now)
			case <-live.C:
				Default.Flicker(ctx)
			}
		}
	}()
}

// OnAlert sets what happens when an alert fires on a host someone is watching
// (because they injected its fault). The panel sends that person a toast,
// in the context Step was given.
func (f *Fleet) OnAlert(fn func(ctx context.Context, a Alert, watcher uint)) {
	f.Mu.Lock()
	f.onAlert = fn
	f.Mu.Unlock()
}

// Step reads every sensor once, then evaluates the rules. ctx carries the
// app whose pages show the fleet.
func (f *Fleet) Step(ctx context.Context, now time.Time) {
	f.Mu.Lock()
	if f.paused {
		f.Mu.Unlock()
		return
	}
	raised := f.step(now)
	hook := f.onAlert
	f.Mu.Unlock()
	if hook != nil {
		for _, r := range raised {
			hook(ctx, r.alert, r.watcher)
		}
	}
	Changed(ctx)
}

// Changed refreshes the fleet's live tables in every open browser.
// ctx is a request's context, or the sampler's (Start), which carry the
// app's broker.
func Changed(ctx context.Context) {
	sse.From(ctx).
		UpdateByFEIDPrefix(FEID)
}

// Paused reports whether the sampler is stopped.
func (f *Fleet) Paused() bool {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	return f.paused
}

// SetPaused freezes or resumes the sensors.
func (f *Fleet) SetPaused(ctx context.Context, paused bool, actor string) {
	f.Mu.Lock()
	f.paused = paused
	if paused {
		f.log(Event{Title: "Sampling paused", Detail: "Readings are frozen until sampling resumes.", Actor: actor, Tone: "info"})
	} else {
		f.log(Event{Title: "Sampling resumed", Actor: actor, Tone: "info"})
	}
	f.Mu.Unlock()
	Changed(ctx)
}

// Now is the time of the latest sample.
func (f *Fleet) Now() time.Time {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	return f.now
}

// Snapshot copies the hosts for rendering.
func (f *Fleet) Snapshot() []Host {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	return slices.Clone(f.Hosts)
}

// Host copies one host.
func (f *Fleet) Host(id uint) (Host, bool) {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	if i := f.hostIndex(id); i >= 0 {
		return f.Hosts[i], true
	}
	return Host{}, false
}

func (f *Fleet) hostIndex(id uint) int {
	return slices.IndexFunc(f.Hosts, func(h Host) bool { return h.ID == id })
}

// Reboot takes a host down for about twelve seconds. It comes back with its
// faults cleared, except a rack's cooling.
func (f *Fleet) Reboot(ctx context.Context, id uint, actor string) (Host, bool) {
	f.Mu.Lock()
	i := f.hostIndex(id)
	if i < 0 || f.Hosts[i].Status == Rebooting {
		f.Mu.Unlock()
		return Host{}, false
	}
	f.reboots[id] = 6
	f.Hosts[i].Status = Rebooting
	f.faults = slices.DeleteFunc(f.faults, func(x fault) bool { return x.host == id })
	f.Hosts[i].Fault = ""
	h := f.Hosts[i]
	f.log(Event{Title: h.Name + " is rebooting", Detail: "Requested from the hosts table.", Actor: actor, Tone: "info", HostID: id})
	f.Mu.Unlock()
	sse.From(ctx).
		RecordChanged(HostFormID, fmt.Sprint(id), sse.RecordAdvisory{
			Title:   h.Name + " is rebooting",
			Message: "Someone rebooted this host while you were editing it. Its readings will settle once it is back.",
		})
	Changed(ctx)
	return h, true
}

// SetMaintenance puts a host into maintenance, where it idles and raises no
// alerts, or takes it out.
func (f *Fleet) SetMaintenance(ctx context.Context, id uint, on bool, actor string) (Host, bool) {
	f.Mu.Lock()
	i := f.hostIndex(id)
	if i < 0 {
		f.Mu.Unlock()
		return Host{}, false
	}
	f.Hosts[i].Maintenance = on
	if on {
		f.Hosts[i].Status = Maintenance
		f.resolveWhere(func(a *Alert) bool { return a.HostID == id }, "host entered maintenance")
		f.log(Event{Title: f.Hosts[i].Name + " entered maintenance", Detail: "Its alerts are suppressed.", Actor: actor, Tone: "info", HostID: id})
	} else {
		f.Hosts[i].Status = Healthy
		f.log(Event{Title: f.Hosts[i].Name + " is back in service", Actor: actor, Tone: "success", HostID: id})
	}
	h := f.Hosts[i]
	f.Mu.Unlock()
	Changed(ctx)
	return h, true
}

// Cooling is what the power and cooling form edits.
type Cooling struct {
	FanProfile string
	FanFloor   int
	PowerCap   int
	Notes      string
}

// Configure applies a host's power and cooling settings. The sampler owns the
// readings, so only these fields are written.
func (f *Fleet) Configure(ctx context.Context, id uint, c Cooling, actor string) (Host, bool) {
	f.Mu.Lock()
	i := f.hostIndex(id)
	if i < 0 {
		f.Mu.Unlock()
		return Host{}, false
	}
	h := &f.Hosts[i]
	h.FanProfile, h.FanFloor, h.PowerCap, h.Notes = c.FanProfile, c.FanFloor, c.PowerCap, c.Notes
	f.log(Event{Title: h.Name + " power and cooling updated", Detail: fmt.Sprintf("%s fans, %d%% floor, %d W cap.", ProfileLabel(c.FanProfile), c.FanFloor, c.PowerCap), Actor: actor, Tone: "info", HostID: id})
	out := *h
	f.Mu.Unlock()
	Changed(ctx)
	return out, true
}

// Profiles are the fan curves.
func ProfileOptions() [][2]string {
	return [][2]string{{"quiet", "Quiet"}, {"balanced", "Balanced"}, {"performance", "Performance"}}
}

// ProfileLabel names a fan curve.
func ProfileLabel(key string) string {
	for _, o := range ProfileOptions() {
		if o[0] == key {
			return o[1]
		}
	}
	return key
}

// profileStart is the temperature at which a curve lifts the fans above their
// floor.
var profileStart = map[string]float64{"quiet": 58, "balanced": 48, "performance": 40}

// fanDuty is the fan duty a curve asks for at a temperature.
func fanDuty(profile string, floor int, temp float64) float64 {
	start, ok := profileStart[profile]
	if !ok {
		start = profileStart["balanced"]
	}
	return clamp((temp-start)*2.8, float64(floor), 100)
}

// Predict estimates where a host settles with these settings at its current
// load: the temperature, fan duty, power and whether the cap throttles it.
// The power and cooling form shows it as you drag.
func Predict(h Host, c Cooling) (temp, duty float64, power int, throttled bool) {
	r := roles[h.Role]
	cpu := h.CPU
	if h.Status == Rebooting || h.Maintenance {
		cpu = 3
	}
	watts := r.idleW + (r.maxW-r.idleW)*math.Pow(cpu/100, 1.2)
	if c.PowerCap > 0 && watts > float64(c.PowerCap) {
		throttled = true
		watts = float64(c.PowerCap)
		cpu = 100 * math.Pow(max(0, (watts-r.idleW)/(r.maxW-r.idleW)), 1/1.2)
	}
	failed := h.Fault == faultLabels["fan"]
	temp = h.Temp
	for range 40 {
		duty = fanDuty(c.FanProfile, c.FanFloor, temp)
		if failed {
			duty = 0
		}
		temp = equilibrium(h.Inlet, cpu, duty, r.heat, failed)
	}
	return round1(temp), math.Round(duty), int(math.Round(watts)), throttled
}

func equilibrium(inlet, cpu, duty, heat float64, failed bool) float64 {
	if failed {
		// Passively cooled: the heat sink alone carries the load away.
		return math.Min(103, inlet+38+cpu*0.62*heat*1.6)
	}
	return inlet + 8 + cpu*0.62*heat*(1.25-0.55*duty/100)
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// PowerRange is a role's idle and nameplate draw, the bounds of its power cap.
func PowerRange(roleKey string) (idle, max float64) {
	r, ok := roles[roleKey]
	if !ok {
		return 50, 1500
	}
	return r.idleW, r.maxW
}

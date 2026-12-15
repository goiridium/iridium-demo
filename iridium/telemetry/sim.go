package telemetry

import (
	"context"
	"fmt"
	"math"
	"slices"
	"time"
)

// Fault kinds, as the inject form offers them.
var faultLabels = map[string]string{
	"fan":     "Fan failure",
	"runaway": "Runaway process",
	"leak":    "Memory leak",
	"disk":    "Disk filling",
	"cooling": "Rack cooling failure",
}

// FaultOptions are the faults the inject form offers.
func FaultOptions() [][2]string {
	return [][2]string{{"fan", "Fan failure"}, {"runaway", "Runaway process"}, {"leak", "Memory leak"}, {"disk", "Disk filling"}, {"cooling", "Rack cooling failure"}}
}

// FaultDescription says what a fault does to the readings.
func FaultDescription(kind string) string {
	return map[string]string{
		"fan":     "The fans stop. The package climbs past 85 °C and trips the fan and heat rules.",
		"runaway": "A process pins the CPU near 100%. Power rises to the cap and the package heats up.",
		"leak":    "Memory use climbs steadily until the host is out of memory.",
		"disk":    "A log grows without rotation, filling the disk a few percent a minute.",
		"cooling": "The rack's cooling unit trips. Every host in the rack breathes air about 11 °C warmer.",
	}[kind]
}

// fault is something wrong with a host or a rack, until it expires or the
// host reboots.
type fault struct {
	kind    string
	host    uint   // 0 for a rack fault
	rack    string // the rack of a cooling fault
	until   time.Time
	watcher uint // the user who injected it, told when it trips an alert
}

// InjectFault breaks a host on purpose. A cooling fault breaks the host's
// whole rack. The user who injects it is told when it trips an alert.
func (f *Fleet) InjectFault(ctx context.Context, hostID uint, kind string, minutes int, actor string, watcher uint) (Host, error) {
	if _, ok := faultLabels[kind]; !ok {
		return Host{}, fmt.Errorf("unknown fault %q", kind)
	}
	minutes = min(max(minutes, 1), 10)
	f.Mu.Lock()
	defer func() {
		f.Mu.Unlock()
		Changed(ctx)
	}()
	i := f.hostIndex(hostID)
	if i < 0 {
		return Host{}, fmt.Errorf("host %d does not exist", hostID)
	}
	h := f.Hosts[i]
	if h.Status == Rebooting {
		return h, fmt.Errorf("%s is rebooting", h.Name)
	}
	ft := fault{kind: kind, host: hostID, until: f.now.Add(time.Duration(minutes) * time.Minute), watcher: watcher}
	where := h.Name
	if kind == "cooling" {
		ft.host, ft.rack, where = 0, h.Rack, h.Rack
	}
	// One fault of a kind per target: a second injection extends the first.
	f.faults = slices.DeleteFunc(f.faults, func(x fault) bool { return x.kind == kind && x.host == ft.host && x.rack == ft.rack })
	f.faults = append(f.faults, ft)
	f.applyFaultLabels()
	f.log(Event{Title: faultLabels[kind] + " injected on " + where, Detail: fmt.Sprintf("Clears in %d min, or when the host reboots.", minutes), Actor: actor, Tone: "warning", HostID: ft.host})
	return f.Hosts[i], nil
}

// ClearFaults ends every fault early.
func (f *Fleet) ClearFaults(ctx context.Context, actor string) int {
	f.Mu.Lock()
	n := len(f.faults)
	f.faults = nil
	f.applyFaultLabels()
	if n > 0 {
		f.log(Event{Title: fmt.Sprintf("Cleared %d fault(s)", n), Actor: actor, Tone: "success"})
	}
	f.Mu.Unlock()
	Changed(ctx)
	return n
}

// ActiveFaults counts the faults in play.
func (f *Fleet) ActiveFaults() int {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	return len(f.faults)
}

func (f *Fleet) hasFault(h *Host, kind string) bool {
	for _, x := range f.faults {
		if x.kind == kind && (x.host == h.ID || (x.host == 0 && x.rack == h.Rack)) {
			return true
		}
	}
	return false
}

func (f *Fleet) watcherFor(h *Host) uint {
	for _, x := range f.faults {
		if x.watcher != 0 && (x.host == h.ID || (x.host == 0 && x.rack == h.Rack)) {
			return x.watcher
		}
	}
	return 0
}

func (f *Fleet) applyFaultLabels() {
	for i := range f.Hosts {
		h := &f.Hosts[i]
		h.Fault = ""
		for _, x := range f.faults {
			if x.host == h.ID || (x.host == 0 && x.rack == h.Rack) {
				h.Fault = faultLabels[x.kind]
				break
			}
		}
	}
}

type raisedAlert struct {
	alert   Alert
	watcher uint
}

// step advances the simulation to now. The caller holds Mu.
func (f *Fleet) step(now time.Time) []raisedAlert {
	f.now = now
	f.steps++

	// Faults expire; now and then, something breaks by itself.
	expired := slices.DeleteFunc(slices.Clone(f.faults), func(x fault) bool { return !now.After(x.until) })
	f.faults = slices.DeleteFunc(f.faults, func(x fault) bool { return now.After(x.until) })
	for _, x := range expired {
		where := x.rack
		if x.host != 0 {
			if i := f.hostIndex(x.host); i >= 0 {
				where = f.Hosts[i].Name
			}
		}
		f.log(Event{Title: faultLabels[x.kind] + " cleared on " + where, Tone: "success", HostID: x.host})
	}
	if len(f.faults) < 2 && f.rng.Float64() < 1.0/75 {
		f.randomFault()
	}
	f.applyFaultLabels()

	// A slow swell of load across the fleet, so the charts have a shape.
	swell := 10 * math.Sin(float64(f.steps)/45)
	cooling := map[string]float64{}
	for _, rack := range Racks {
		if f.hasFault(&Host{Rack: rack}, "cooling") {
			cooling[rack] = 11
		}
	}

	for i := range f.Hosts {
		h := &f.Hosts[i]
		r := roles[h.Role]
		h.Inlet = round1(h.Inlet + (rackInlet[h.Rack]+cooling[h.Rack]+f.noise(0.25)-h.Inlet)*0.3)

		if left, ok := f.reboots[h.ID]; ok {
			// Down: no load, fans at full while firmware boots.
			h.CPU, h.Network, h.Power, h.FanPct, h.FanRPM, h.Throttled = 0, 0, 18, 100, 12000, false
			h.Temp = round1(h.Temp + (h.Inlet+6-h.Temp)*0.3)
			if left <= 1 {
				delete(f.reboots, h.ID)
				h.BootedAt = now
				h.Memory = r.mem * 0.6
				h.Status = Healthy
				if h.Maintenance {
					h.Status = Maintenance
				}
				f.log(Event{Title: h.Name + " is back up", Detail: "Booted cleanly.", Tone: "success", HostID: h.ID})
			} else {
				f.reboots[h.ID] = left - 1
			}
			f.record(h)
			continue
		}

		target := r.cpu + swell*(r.cpu/50) + f.noise(4)
		switch {
		case h.Maintenance:
			target = 3
		case f.hasFault(h, "runaway"):
			target = 99
		case f.rng.Float64() < 0.02:
			target += 30 // a burst of traffic
		}
		cpu := clamp(h.CPU+(target-h.CPU)*0.35+f.noise(2.5), 1, 100)
		watts := r.idleW + (r.maxW-r.idleW)*math.Pow(cpu/100, 1.2)
		h.Throttled = false
		if float64(h.PowerCap) > 0 && watts > float64(h.PowerCap) {
			h.Throttled = true
			watts = float64(h.PowerCap)
			cpu = 100 * math.Pow(math.Max(0, (watts-r.idleW)/(r.maxW-r.idleW)), 1/1.2)
		}
		h.CPU = round1(cpu)
		h.Power = int(math.Round(watts + f.noise(3)))

		failed := f.hasFault(h, "fan")
		duty := fanDuty(h.FanProfile, h.FanFloor, h.Temp)
		if failed {
			duty = 0
		}
		h.FanPct = math.Round(duty)
		h.FanRPM = int(math.Max(0, math.Round(1800+duty*102+f.noise(60))))
		if failed {
			h.FanRPM = int(math.Max(0, f.noise(40)))
		}
		eq := equilibrium(h.Inlet, h.CPU, duty, r.heat, failed)
		h.Temp = round1(h.Temp + (eq-h.Temp)*0.2 + f.noise(0.35))

		mem := r.mem + f.noise(1)
		if f.hasFault(h, "leak") {
			mem = math.Min(99.4, h.Memory+1.1)
		} else if h.Memory > r.mem+3 {
			mem = h.Memory - 2 // the leak's process was restarted
		}
		h.Memory = round1(clamp(h.Memory+(mem-h.Memory)*0.5, 5, 99.6))

		fill := r.diskUp
		if f.hasFault(h, "disk") {
			fill = 0.9
		}
		h.Disk = round1(clamp(h.Disk+fill+f.noise(0.02), 1, 99.7))
		h.Network = round1(math.Max(0, h.CPU*float64(r.netPerCPU)+f.noise(15)))
		h.UpdatedAt = now
		f.record(h)
	}

	raised := f.evaluate(now)
	f.updateStatuses()
	f.sampleFleet(now)
	return raised
}

func (f *Fleet) randomFault() {
	kinds := []string{"fan", "runaway", "leak", "runaway", "disk", "fan"}
	kind := kinds[f.rng.IntN(len(kinds))]
	h := &f.Hosts[f.rng.IntN(len(f.Hosts))]
	if h.Maintenance || f.reboots[h.ID] > 0 {
		return
	}
	f.faults = append(f.faults, fault{kind: kind, host: h.ID, until: f.now.Add(time.Duration(60+f.rng.IntN(90)) * time.Second)})
	f.log(Event{Title: faultLabels[kind] + " on " + h.Name, Detail: "Detected by the sampler.", Tone: "warning", HostID: h.ID})
}

func (f *Fleet) noise(scale float64) float64 { return (f.rng.Float64()*2 - 1) * scale }

// updateStatuses sets each host's status from its open alerts.
func (f *Fleet) updateStatuses() {
	worst := map[uint]string{}
	for _, a := range f.Alerts {
		if a.Status == Resolved {
			continue
		}
		if a.Severity == "critical" || worst[a.HostID] == "" {
			worst[a.HostID] = a.Severity
		}
	}
	for i := range f.Hosts {
		h := &f.Hosts[i]
		switch {
		case f.reboots[h.ID] > 0:
			h.Status = Rebooting
		case h.Maintenance:
			h.Status = Maintenance
		case worst[h.ID] == "critical":
			h.Status = Critical
		case worst[h.ID] == "warning":
			h.Status = Warning
		default:
			h.Status = Healthy
		}
	}
}

// History //

const historySize = 90

// Sample is one reading kept for charts.
type Sample struct {
	At      time.Time
	CPU     float64
	Temp    float64
	Power   float64
	Memory  float64
	Network float64
	Alerts  float64
}

type ring struct {
	samples []Sample
	size    int
}

func newRing(size int) *ring { return &ring{size: size} }

func (r *ring) push(s Sample) {
	r.samples = append(r.samples, s)
	if len(r.samples) > r.size {
		r.samples = slices.Delete(r.samples, 0, len(r.samples)-r.size)
	}
}

func (f *Fleet) record(h *Host) {
	f.history[h.ID].push(Sample{At: f.now, CPU: h.CPU, Temp: h.Temp, Power: float64(h.Power), Memory: h.Memory, Network: h.Network})
}

// HostHistory copies a host's recent samples, oldest first.
func (f *Fleet) HostHistory(id uint) []Sample {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	if r, ok := f.history[id]; ok {
		return slices.Clone(r.samples)
	}
	return nil
}

// FleetHistory copies the fleet's recent samples: mean CPU, hottest package,
// total power in kW and open alerts.
func (f *Fleet) FleetHistory() []Sample {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	return slices.Clone(f.fleet.samples)
}

// rackTrack keeps a rack's health in ten-second blocks.
type rackTrack struct {
	worst  string
	blocks []RackBlock
}

// RackBlock is a rack's worst health over ten seconds.
type RackBlock struct {
	At      time.Time
	Status  string
	Hottest float64
}

const rackBlocks = 36

func (f *Fleet) sampleFleet(now time.Time) {
	var cpu, hottest, power float64
	up := 0
	for _, h := range f.Hosts {
		if h.Status == Rebooting {
			continue
		}
		up++
		cpu += h.CPU
		hottest = math.Max(hottest, h.Temp)
		power += float64(h.Power)
	}
	open := 0
	for _, a := range f.Alerts {
		if a.Status != Resolved {
			open++
		}
	}
	if up > 0 {
		cpu /= float64(up)
	}
	f.fleet.push(Sample{At: now, CPU: round1(cpu), Temp: hottest, Power: math.Round(power/100) / 10, Alerts: float64(open)})

	rank := map[string]int{Healthy: 0, Maintenance: 1, Rebooting: 2, Warning: 3, Critical: 4}
	for _, rack := range Racks {
		t := f.racks[rack]
		worst, hot := t.worst, 0.0
		for _, h := range f.Hosts {
			if h.Rack == rack {
				hot = math.Max(hot, h.Temp)
				if rank[h.Status] > rank[worst] {
					worst = h.Status
				}
			}
		}
		if worst == "" {
			worst = Healthy
		}
		t.worst = worst
		if f.steps%5 == 0 {
			t.blocks = append(t.blocks, RackBlock{At: now, Status: t.worst, Hottest: hot})
			if len(t.blocks) > rackBlocks {
				t.blocks = t.blocks[len(t.blocks)-rackBlocks:]
			}
			t.worst = ""
		}
	}
}

// RackHistory copies a rack's health blocks, oldest first.
func (f *Fleet) RackHistory(rack string) []RackBlock {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	if t, ok := f.racks[rack]; ok {
		return slices.Clone(t.blocks)
	}
	return nil
}

// Events //

// Event is one line of the hardware event log.
type Event struct {
	At     time.Time
	Title  string
	Detail string
	Actor  string
	Tone   string // info, success, warning, danger
	HostID uint
}

const eventLimit = 120

func (f *Fleet) log(e Event) {
	if e.At.IsZero() {
		e.At = f.now
	}
	f.events = append(f.events, e)
	if len(f.events) > eventLimit {
		f.events = f.events[len(f.events)-eventLimit:]
	}
}

// Events copies the latest events, newest first. A host ID limits them to
// that host.
func (f *Fleet) Events(limit int, hostID uint) []Event {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	var out []Event
	for i := len(f.events) - 1; i >= 0 && len(out) < limit; i-- {
		if hostID == 0 || f.events[i].HostID == hostID {
			out = append(out, f.events[i])
		}
	}
	return out
}

// FaultOrder is what the inject fault form submits.
type FaultOrder struct {
	HostID  string
	Kind    string
	Minutes float64
}

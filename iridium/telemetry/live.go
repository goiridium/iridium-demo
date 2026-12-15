package telemetry

import (
	"context"
	"math"
	"time"

	"github.com/goiridium/iridium/network/sse"
)

// LiveInterval is how often the Hosts page's readings move between samples.
// The simulation still steps every Interval: history, alerts and faults
// count samples, so only the readings on screen move faster.
const LiveInterval = 500 * time.Millisecond

// HostsTableID is the Hosts page's live table. Flicker refreshes only this
// table, so the other pages keep their two-second pace.
const HostsTableID = FEID + "-hosts"

// Flicker nudges each running host's load, fans, power and network a little,
// the way real sensors wobble between samples, and refreshes the Hosts
// table through the broker ctx carries. The next sample carries on from the
// nudged readings.
func (f *Fleet) Flicker(ctx context.Context) {
	f.Mu.Lock()
	if f.paused {
		f.Mu.Unlock()
		return
	}
	for i := range f.Hosts {
		h := &f.Hosts[i]
		if _, rebooting := f.reboots[h.ID]; rebooting || h.CPU == 0 {
			continue
		}
		h.CPU = round1(math.Min(100, math.Max(1, h.CPU+f.noise(2.5))))
		h.Memory = round1(math.Min(100, math.Max(1, h.Memory+f.noise(0.4))))
		h.Temp = round1(h.Temp + f.noise(0.3))
		h.FanRPM = max(0, h.FanRPM+int(f.noise(90)))
		h.Power = max(0, h.Power+int(f.noise(4)))
		h.Network = round1(math.Max(0, h.Network*(1+f.noise(0.06))))
	}
	f.Mu.Unlock()
	sse.From(ctx).
		UpdateByFEIDPrefix(HostsTableID)
}

package telemetry

import (
	"context"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"
)

// MaxHosts bounds the fleet, so repeated imports can't grow it without limit.
const MaxHosts = 32

// HostSpec is a host to add to the fleet, as an inventory file describes it.
type HostSpec struct {
	Name        string
	Role        string
	Rack        string
	Address     string
	FanProfile  string
	PowerCap    int
	Maintenance bool
	Notes       string
}

var hostName = regexp.MustCompile(`^[a-z][a-z0-9-]{1,30}$`)

// CheckSpec reports what is wrong with a spec, or "" if the fleet can take it.
// taken holds the names and addresses of hosts listed before it in the same
// import, so duplicates within one file are caught too.
func (f *Fleet) CheckSpec(s HostSpec, taken map[string]bool) string {
	switch {
	case !hostName.MatchString(s.Name):
		return "Name must be 2 to 31 lowercase letters, digits or dashes"
	case taken[s.Name]:
		return "Another host already has this name"
	case !slices.ContainsFunc(RoleOptions(), func(o [2]string) bool { return o[0] == s.Role }):
		return "Unknown role"
	case !slices.Contains(Racks, s.Rack):
		return "Unknown rack"
	}
	addr, err := netip.ParseAddr(s.Address)
	switch {
	case err != nil || !addr.Is4():
		return "Address must be an IPv4 address"
	case !strings.HasPrefix(s.Address, "10.20."):
		return "Address must be in the server room's 10.20.0.0/16 network"
	case taken[s.Address]:
		return "Another host already has this address"
	}
	if lo, hi := PowerRange(s.Role); s.PowerCap != 0 && (float64(s.PowerCap) < lo || float64(s.PowerCap) > hi) {
		return fmt.Sprintf("Power cap must be %.0f to %.0f W for this role", lo, hi)
	}
	return ""
}

// Taken lists the names and addresses the fleet already uses.
func (f *Fleet) Taken() map[string]bool {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	taken := make(map[string]bool, 2*len(f.Hosts))
	for _, h := range f.Hosts {
		taken[h.Name], taken[h.Address] = true, true
	}
	return taken
}

// Room is how many more hosts the fleet can take.
func (f *Fleet) Room() int {
	f.Mu.RLock()
	defer f.Mu.RUnlock()
	return MaxHosts - len(f.Hosts)
}

// AddHosts adds hosts to the fleet. They boot cold and warm up on the next
// samples. Every spec is checked again here, so nothing is added unless all
// of them fit.
func (f *Fleet) AddHosts(ctx context.Context, specs []HostSpec, actor string) ([]Host, error) {
	taken := f.Taken()
	for _, s := range specs {
		if problem := f.CheckSpec(s, taken); problem != "" {
			return nil, fmt.Errorf("%s: %s", s.Name, strings.ToLower(problem[:1])+problem[1:])
		}
		taken[s.Name], taken[s.Address] = true, true
	}
	f.Mu.Lock()
	if len(f.Hosts)+len(specs) > MaxHosts {
		room := MaxHosts - len(f.Hosts)
		f.Mu.Unlock()
		return nil, fmt.Errorf("the server room has space for %d more hosts", room)
	}
	var next uint
	for _, h := range f.Hosts {
		next = max(next, h.ID)
	}
	var added []Host
	for _, s := range specs {
		next++
		r := roles[s.Role]
		h := Host{
			ID:          next,
			Name:        s.Name,
			Rack:        s.Rack,
			Role:        s.Role,
			Model:       r.model,
			Address:     s.Address,
			Status:      Healthy,
			Memory:      r.mem / 2,
			Inlet:       rackInlet[s.Rack],
			Temp:        rackInlet[s.Rack] + 4,
			Disk:        r.diskBase,
			BootedAt:    f.now,
			FanProfile:  cmpOr(s.FanProfile, r.defaultProfile),
			FanFloor:    r.defaultFanFloor,
			PowerCap:    cmpOrInt(s.PowerCap, r.defaultCap),
			Maintenance: s.Maintenance,
			Notes:       s.Notes,
			Imported:    true,
		}
		if h.Maintenance {
			h.Status = Maintenance
		}
		f.Hosts = append(f.Hosts, h)
		f.history[h.ID] = newRing(historySize)
		f.log(Event{Title: h.Name + " added to " + h.Rack, Detail: fmt.Sprintf("%s · %s", RoleLabel(h.Role), h.Address), Actor: actor, Tone: "success", HostID: h.ID})
		added = append(added, h)
	}
	f.Mu.Unlock()
	Changed(ctx)
	return added, nil
}

// RemoveImported takes every imported host out of the fleet and resolves its
// alerts, returning the room to the hosts it started with.
func (f *Fleet) RemoveImported(ctx context.Context, actor string) int {
	f.Mu.Lock()
	var gone []uint
	for _, h := range f.Hosts {
		if h.Imported {
			gone = append(gone, h.ID)
		}
	}
	if len(gone) == 0 {
		f.Mu.Unlock()
		return 0
	}
	f.resolveWhere(func(a *Alert) bool { return slices.Contains(gone, a.HostID) }, "host removed")
	f.Hosts = slices.DeleteFunc(f.Hosts, func(h Host) bool { return h.Imported })
	f.faults = slices.DeleteFunc(f.faults, func(x fault) bool { return slices.Contains(gone, x.host) })
	for _, id := range gone {
		delete(f.history, id)
		delete(f.reboots, id)
	}
	f.log(Event{Title: fmt.Sprintf("Removed %d imported hosts", len(gone)), Actor: actor, Tone: "info"})
	f.Mu.Unlock()
	Changed(ctx)
	return len(gone)
}

func cmpOr(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

func cmpOrInt(v, fallback int) int {
	if v == 0 {
		return fallback
	}
	return v
}

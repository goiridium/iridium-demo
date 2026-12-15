// Package floor simulates the warehouse's packing benches. Each bench claims
// an order in processing, picks, packs and labels it, then ships it. The floor
// keeps the store busy on its own: it releases pending orders when benches sit
// idle, takes in new web orders, and lets carriers deliver what has shipped.
// Every change refreshes the live tables over SSE.
package floor

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/applog"
	"github.com/goiridium/iridium-demo/iridium/notify"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/network/sse"
)

// FEID prefixes the live tables that show the floor.
const FEID = "floor"

// Station is one packing bench.
type Station struct {
	ID       uint
	Bench    string
	Picker   string
	OrderID  uint
	Order    string
	Customer string
	Items    int
	Priority bool
	Stage    string
	Progress int
	Since    time.Time
}

const (
	Idle      = "Idle"
	Picking   = "Picking"
	Packing   = "Packing"
	Labelling = "Labelling"
)

// Pacing for the background loop.
const (
	releaseEvery = 20 * time.Second
	arrivalEvery = 45 * time.Second
	transitTime  = 2 * time.Minute
	maxPending   = 5
)

// Floor holds the benches. Only Step changes them; requests ask for changes
// through Expedite and SetPaused.
type Floor struct {
	mu          sync.RWMutex
	stations    []Station
	paused      bool
	boosts      map[uint]bool
	lastRelease time.Time
	lastArrival time.Time
	rng         *rand.Rand
}

// Default is the floor the panel shows.
var Default = New(rand.New(rand.NewPCG(7, 11)))

// New sets up six idle benches.
func New(rng *rand.Rand) *Floor {
	pickers := []string{"Maria Ochoa", "James Park", "Priya Nair", "Tom Becker", "Aya Hassan", "Liam Doyle"}
	f := &Floor{rng: rng, boosts: map[uint]bool{}, lastRelease: time.Now(), lastArrival: time.Now()}
	for i, p := range pickers {
		f.stations = append(f.stations, Station{ID: uint(i + 1), Bench: fmt.Sprintf("Bench %d", i+1), Picker: p, Stage: Idle})
	}
	return f
}

// Snapshot copies the benches for rendering.
func (f *Floor) Snapshot() []Station {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return slices.Clone(f.stations)
}

// Paused reports whether the floor is stopped.
func (f *Floor) Paused() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.paused
}

// SetPaused stops or restarts the floor. ctx is the request's, whose app's
// broker refreshes the floor's tables.
func (f *Floor) SetPaused(ctx context.Context, paused bool) {
	f.mu.Lock()
	f.paused = paused
	f.mu.Unlock()
	changed(ctx)
}

// Expedite rushes a bench's order on the next step.
func (f *Floor) Expedite(stationID uint) {
	f.mu.Lock()
	f.boosts[stationID] = true
	f.mu.Unlock()
}

// BenchFor names the bench working on an order, if any.
func (f *Floor) BenchFor(orderID uint) string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	for _, s := range f.stations {
		if s.OrderID == orderID {
			return s.Bench
		}
	}
	return ""
}

// Start runs the floor until ctx ends. ctx carries the app (app.Context),
// whose broker refreshes the floor's tables and whose notification centre
// keeps what it sends.
func Start(ctx context.Context, every time.Duration) {
	go func() {
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				Default.Step(ctx)
			}
		}
	}()
}

// Step advances the floor once.
func (f *Floor) Step(ctx context.Context) {
	f.mu.Lock()
	if f.paused {
		f.mu.Unlock()
		return
	}
	stations := slices.Clone(f.stations)
	boosts := f.boosts
	f.boosts = map[uint]bool{}
	f.mu.Unlock()

	ordersChanged := false
	claimed := map[uint]bool{}
	for i := range stations {
		s := &stations[i]
		if s.OrderID == 0 {
			continue
		}
		step := 6 + f.rng.IntN(9)
		if s.Priority {
			step += 5
		}
		if boosts[s.ID] {
			step += 35
		}
		s.Progress = min(100, s.Progress+step)
		s.Stage = stageFor(s.Progress)
		if s.Progress < 100 {
			claimed[s.OrderID] = true
			continue
		}
		if ship(ctx, *s, f.rng) {
			ordersChanged = true
		}
		*s = Station{ID: s.ID, Bench: s.Bench, Picker: s.Picker, Stage: Idle}
	}

	idle := 0
	for i := range stations {
		s := &stations[i]
		if s.OrderID != 0 {
			continue
		}
		order, ok := nextOrder(ctx, claimed)
		if !ok {
			idle++
			continue
		}
		claimed[order.ID] = true
		applog.Write(applog.StoreFile, "DEBUG", s.Bench+" claimed "+order.OrderNumber, "picker", s.Picker, "priority", order.Priority)
		items := 0
		for _, line := range order.Items {
			items += line.Quantity
		}
		*s = Station{ID: s.ID, Bench: s.Bench, Picker: s.Picker, OrderID: order.ID, Order: order.OrderNumber, Customer: order.Customer.Name,
			Items: items, Priority: order.Priority, Stage: Picking, Progress: 2, Since: time.Now()}
	}

	now := time.Now()
	if idle > 0 && now.Sub(f.lastRelease) >= releaseEvery {
		f.lastRelease = now
		ordersChanged = release(ctx) || ordersChanged
	}
	if now.Sub(f.lastArrival) >= arrivalEvery {
		f.lastArrival = now
		ordersChanged = arrive(ctx, f.rng, false) || ordersChanged
	}
	ordersChanged = deliver(ctx) || ordersChanged

	f.mu.Lock()
	f.stations = stations
	f.mu.Unlock()
	changed(ctx)
	if ordersChanged {
		notify.OrdersChanged(ctx)
	}
}

func stageFor(progress int) string {
	switch {
	case progress < 45:
		return Picking
	case progress < 85:
		return Packing
	default:
		return Labelling
	}
}

// changed refreshes the floor's tables through the broker of the app ctx
// belongs to.
func changed(ctx context.Context) {
	sse.From(ctx).
		UpdateByFEIDPrefix(FEID)
}

// nextOrder is the oldest unclaimed order in processing, priority first.
func nextOrder(ctx context.Context, claimed map[uint]bool) (database.Order, bool) {
	var order database.Order
	query := database.DB.WithContext(ctx).
		Preload("Customer").
		Where("status = ?", "processing")
	if len(claimed) > 0 {
		ids := make([]uint, 0, len(claimed))
		for id := range claimed {
			ids = append(ids, id)
		}
		query = query.Where("id NOT IN ?", ids)
	}
	err := query.Order("priority DESC, created_at ASC, id ASC").
		First(&order).Error
	return order, err == nil
}

var carriers = []string{"DHL", "FedEx", "UPS", "Canada Post"}

// ship marks the bench's order shipped and creates its shipment, unless
// someone changed the order while it was being packed.
func ship(ctx context.Context, s Station, rng *rand.Rand) bool {
	var order database.Order
	if database.DB.WithContext(ctx).
		First(&order, s.OrderID).Error != nil || order.Status != "processing" {
		applog.Write(applog.StoreFile, "WARN", "Dropped an order changed while it was being packed", "bench", s.Bench, "order", s.Order)
		return false
	}
	carrier := carriers[rng.IntN(len(carriers))]
	shipment := database.Shipment{OrderID: order.ID, Carrier: carrier, Status: "in_transit", ShippedAt: time.Now(),
		TrackingNumber: fmt.Sprintf("%s-%04d-%04d", strings.ToUpper(carrier[:3]), rng.IntN(10000), rng.IntN(10000))}
	if database.DB.WithContext(ctx).
		Model(&order).
		Update("status", "shipped").Error != nil ||
		database.DB.WithContext(ctx).
			Create(&shipment).Error != nil {
		return false
	}
	url := fmt.Sprintf("/admin/orders/%d/view", order.ID)
	database.LogActivity(ctx, s.Picker, "shipping", fmt.Sprintf("Packed %s at %s and shipped it with %s", order.OrderNumber, s.Bench, carrier), url)
	// An open edit form for this order warns that the record moved on.
	sse.From(ctx).
		RecordChanged("order-form", fmt.Sprint(order.ID), sse.RecordAdvisory{
			Title:   order.OrderNumber + " has shipped",
			Message: "The fulfilment floor shipped this order while you were editing it. Reload to see its new status.",
		})
	if userID, ok := notify.TakeWatcher(order.ID); ok {
		var watcher database.User
		if database.DB.WithContext(ctx).
			First(&watcher, userID).Error == nil {
			n := notification.New(order.OrderNumber + " has shipped").
				Description(fmt.Sprintf("%s packed it at %s. %s tracking %s.", s.Picker, s.Bench, carrier, shipment.TrackingNumber)).
				Success().
				Actions(notification.Invoke(notify.ViewOrder, order.ID))
			n.SendTo(ctx, &watcher)
			_ = n.Persist(ctx, &watcher)
		}
	}
	return true
}

// release sends the oldest pending order to the floor when benches are idle.
func release(ctx context.Context) bool {
	var order database.Order
	if database.DB.WithContext(ctx).
		Where("status = ?", "pending").
		Order("priority DESC, created_at ASC").
		First(&order).Error != nil {
		return false
	}
	if database.DB.WithContext(ctx).
		Model(&order).
		Update("status", "processing").Error != nil {
		return false
	}
	database.LogActivity(ctx, "Dispatcher", "order", "Released "+order.OrderNumber+" to the floor", fmt.Sprintf("/admin/orders/%d/view", order.ID))
	return true
}

// PlaceWebOrder takes in a web order now, as if a customer had just checked
// out, however long the pending queue is. It reports whether one was placed.
func PlaceWebOrder(ctx context.Context) bool {
	placed := arrive(ctx, rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 3)), true)
	if placed {
		notify.OrdersChanged(ctx)
	}
	return placed
}

// arrive takes in a new web order while the pending queue is short, or
// always when forced. The floor's loop passes its own generator; a request
// passes a fresh one, since the loop's isn't safe to share.
func arrive(ctx context.Context, rng *rand.Rand, force bool) bool {
	var pending int64
	database.DB.WithContext(ctx).
		Model(&database.Order{}).
		Where("status = ?", "pending").
		Count(&pending)
	if pending >= maxPending && !force {
		return false
	}
	var customers []database.Customer
	var products []database.Product
	database.DB.WithContext(ctx).
		Find(&customers)
	database.DB.WithContext(ctx).
		Where("status = ? AND stock > 0", "active").
		Find(&products)
	if len(customers) == 0 || len(products) == 0 {
		return false
	}
	customer := customers[rng.IntN(len(customers))]
	order := database.Order{
		OrderNumber: fmt.Sprintf("NW-%s-%04d", time.Now().Format("0102"), rng.IntN(10000)),
		CustomerID:  customer.ID,
		Status:      "pending",
		Priority:    rng.IntN(5) == 0,
		Notes:       "Placed on the web store.",
	}
	for _, i := range rng.Perm(len(products))[:1+rng.IntN(min(3, len(products)))] {
		p := products[i]
		order.Items = append(order.Items, database.OrderLineItem{ProductID: p.ID, Quantity: 1 + rng.IntN(4), UnitPrice: p.SalePrice()})
	}
	if database.DB.WithContext(ctx).
		Create(&order).Error != nil {
		return false
	}
	url := fmt.Sprintf("/admin/orders/%d/view", order.ID)
	database.LogActivity(ctx, customer.Name, "order", fmt.Sprintf("Placed order %s ($%.2f) on the web store", order.OrderNumber, order.Total), url)
	// Priority orders also reach the administrators' inbox.
	if !order.Priority {
		return true
	}
	var admins []database.User
	database.DB.WithContext(ctx).
		Find(&admins)
	for i := range admins {
		if admins[i].IsAdmin() {
			_ = notification.New("Priority web order "+order.OrderNumber).
				Description(fmt.Sprintf("%s · $%.2f CAD", customer.Name, order.Total)).
				Info().
				Actions(notification.Invoke(notify.ViewOrder, order.ID), notification.Invoke(notify.MarkProcessing, order.ID)).
				Persist(ctx, &admins[i])
		}
	}
	return true
}

// deliver completes shipments that have been in transit long enough.
func deliver(ctx context.Context) bool {
	var shipments []database.Shipment
	database.DB.WithContext(ctx).
		Preload("Order").
		Where("status = ? AND shipped_at < ?", "in_transit", time.Now().Add(-transitTime)).
		Limit(3).
		Find(&shipments)
	for _, s := range shipments {
		database.DB.WithContext(ctx).
			Model(&s).
			Update("status", "delivered")
		if s.Order.Status == "shipped" {
			database.DB.WithContext(ctx).
				Model(&s.Order).
				Update("status", "completed")
		}
		database.LogActivity(ctx, s.Carrier, "shipping", fmt.Sprintf("Delivered %s (%s)", s.Order.OrderNumber, s.TrackingNumber), fmt.Sprintf("/admin/orders/%d/view", s.OrderID))
	}
	return len(shipments) > 0
}

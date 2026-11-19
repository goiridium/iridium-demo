package database

import (
	"fmt"
	"maps"
	"math"
	"math/rand"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
)

// seedInventory adds the supplier, delivery and activity data. Each step runs
// only while its table is empty, so an older demo database gains the new data
// without duplicating anything.
func seedInventory(db *gorm.DB) error {
	if err := backfillProducts(db); err != nil {
		return err
	}
	if err := seedSuppliers(db); err != nil {
		return err
	}
	if err := backfillSpecs(db); err != nil {
		return err
	}
	return seedActivity(db)
}

var skuPrefixes = map[string]string{
	"Electronics":       "ELE",
	"Office":            "OFF",
	"Cables & Adapters": "CBL",
	"Computers":         "CMP",
	"Audio":             "AUD",
	"Furniture":         "FRN",
}

// SKUPrefix is the three-letter SKU series for a category.
func SKUPrefix(c Category) string {
	if prefix, ok := skuPrefixes[c.Name]; ok {
		return prefix
	}
	letters := strings.ToUpper(strings.ReplaceAll(c.Slug, "-", ""))
	if len(letters) < 3 {
		return "NWS"
	}
	return letters[:3]
}

// A few products sell close to cost, so margin warnings have something to show.
var thinMargins = map[string]float64{
	"Wireless Headphones": 0.78,
	"Gaming Chair":        0.74,
	"HDMI Cable 4K":       0.88,
}

// backfillProducts gives every product a SKU and a unit cost.
func backfillProducts(db *gorm.DB) error {
	var products []Product
	if err := db.Preload("Category").
		Where("sku = '' OR sku IS NULL").
		Order("id").
		Find(&products).Error; err != nil {
		return err
	}
	for _, p := range products {
		prefix := SKUPrefix(p.Category)
		factor, ok := thinMargins[p.Name]
		if !ok {
			factor = 0.48 + float64(p.ID%7)*0.035
		}
		updates := map[string]any{"sku": fmt.Sprintf("%s-%03d", prefix, p.ID)}
		if p.Cost == 0 {
			updates["cost"] = math.Round(p.Price*factor*100) / 100
		}
		if err := db.Model(&Product{}).
			Where("id = ?", p.ID).
			Updates(updates).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedSuppliers(db *gorm.DB) error {
	var count int64
	if err := db.Model(&Supplier{}).
		Count(&count).Error; err != nil || count > 0 {
		return err
	}
	type seedSupplier struct {
		Supplier
		categories []string
		extra      []string
	}
	seeds := []seedSupplier{
		{Supplier{Name: "Brightline Electronics", Email: "orders@brightline.example", Country: "Taiwan", LeadTimeDays: 14, Rating: 5, Color: "#2563eb", Preferred: true, Notes: "Main source for computers and peripherals."}, []string{"Computers"}, []string{"Smart Watch"}},
		{Supplier{Name: "Northern Office Supply", Email: "sales@northernoffice.example", Country: "Canada", LeadTimeDays: 3, Rating: 4, Color: "#059669", Preferred: true, Notes: "Next-day delivery within Ontario."}, []string{"Office"}, []string{"Desk Lamp", "Laptop Stand"}},
		{Supplier{Name: "CableCo Wholesale", Email: "wholesale@cableco.example", Country: "United States", LeadTimeDays: 5, Rating: 3, Color: "#d97706"}, []string{"Cables & Adapters"}, nil},
		{Supplier{Name: "Soundwave Audio", Email: "partners@soundwave.example", Country: "Germany", LeadTimeDays: 21, Rating: 4, Color: "#7c3aed", Notes: "Minimum order of 10 units per line."}, []string{"Audio"}, nil},
		{Supplier{Name: "Ergo Works", Email: "trade@ergoworks.example", Country: "Sweden", LeadTimeDays: 28, Rating: 5, Color: "#0d9488"}, []string{"Furniture"}, nil},
		{Supplier{Name: "Pacific Trade Partners", Email: "hello@pacifictrade.example", Country: "Singapore", LeadTimeDays: 35, Rating: 2, Color: "#e11d48", Notes: "Backup source. Check quality on arrival."}, nil, []string{"Wireless Mouse", "USB-C Hub", "Portable Charger", "Phone Stand", "Ring Light", "Webcam HD"}},
	}
	var products []Product
	if err := db.Preload("Category").
		Order("id").
		Find(&products).Error; err != nil {
		return err
	}
	suppliers := make([]Supplier, len(seeds))
	for i, s := range seeds {
		supplier := s.Supplier
		for _, p := range products {
			if slices.Contains(s.categories, p.Category.Name) || slices.Contains(s.extra, p.Name) {
				supplier.Products = append(supplier.Products, p)
			}
		}
		if err := db.Create(&supplier).Error; err != nil {
			return err
		}
		suppliers[i] = supplier
	}

	// Past deliveries give each supplier a history and the activity log some stock entries.
	now := time.Now()
	history := []struct {
		supplier int
		daysAgo  int
		lines    map[string]int
	}{
		{0, 12, map[string]int{"Laptop Pro": 10, "Monitor 27\"": 12, "Webcam HD": 20}},
		{1, 9, map[string]int{"Printer All-in-One": 6, "Desk Mat": 40, "Ergonomic Mouse Pad": 30}},
		{2, 6, map[string]int{"HDMI Cable 4K": 50, "USB-C Hub": 25, "Surge Protector": 30}},
		{4, 3, map[string]int{"Gaming Chair": 8, "Monitor Arm": 12}},
		{3, 1, map[string]int{"Bluetooth Speaker": 24, "Microphone USB": 10}},
	}
	byName := make(map[string]Product, len(products))
	for _, p := range products {
		byName[p.Name] = p
	}
	for i, h := range history {
		supplier := suppliers[h.supplier]
		delivery := Delivery{Reference: fmt.Sprintf("DLV-%04d", 2401+i), SupplierID: supplier.ID, FileName: strings.ToLower(strings.Fields(supplier.Name)[0]) + "-delivery.csv", ReceivedBy: "Maria Ochoa"}
		for _, name := range slices.Sorted(maps.Keys(h.lines)) {
			p := byName[name]
			delivery.Lines = append(delivery.Lines, DeliveryLine{ProductID: p.ID, SKU: p.SKU, Name: p.Name, Quantity: h.lines[name], UnitCost: p.Cost})
			delivery.Units += h.lines[name]
			delivery.Value += float64(h.lines[name]) * p.Cost
		}
		delivery.Value = math.Round(delivery.Value*100) / 100
		delivery.CreatedAt = businessHour(now, h.daysAgo, 9+i)
		if err := db.Create(&delivery).Error; err != nil {
			return err
		}
	}
	return nil
}

// seedActivity writes two weeks of history drawn from the seeded records, plus
// routine staff activity, so every day in the log's date picker has entries.
func seedActivity(db *gorm.DB) error {
	// The floor logs around the clock, so a long-running server drops old entries.
	if err := db.Where("at < ?", time.Now().Add(-ActivityRetention)).
		Delete(&Activity{}).Error; err != nil {
		return err
	}
	var count int64
	if err := db.Model(&Activity{}).
		Count(&count).Error; err != nil || count > 0 {
		return err
	}
	now := time.Now()
	var entries []Activity
	add := func(at time.Time, actor, kind, message, url string) {
		if at.After(now) {
			at = now.Add(-time.Minute)
		}
		entries = append(entries, Activity{At: at, Actor: actor, Kind: kind, Message: message, URL: url})
	}

	var orders []Order
	if err := db.Preload("Customer").
		Order("id").
		Find(&orders).Error; err != nil {
		return err
	}
	for _, o := range orders {
		add(o.CreatedAt, o.Customer.Name, "order", fmt.Sprintf("Placed order %s ($%.2f)", o.OrderNumber, o.Total), fmt.Sprintf("/admin/orders/%d/view", o.ID))
	}
	var shipments []Shipment
	if err := db.Preload("Order").
		Where("shipped_at > ?", time.Time{}).
		Find(&shipments).Error; err != nil {
		return err
	}
	for _, s := range shipments {
		add(s.ShippedAt, "Fulfilment floor", "shipping", fmt.Sprintf("Shipped %s with %s (%s)", s.Order.OrderNumber, s.Carrier, s.TrackingNumber), fmt.Sprintf("/admin/orders/%d/view", s.OrderID))
	}
	var deliveries []Delivery
	if err := db.Preload("Supplier").
		Find(&deliveries).Error; err != nil {
		return err
	}
	for _, d := range deliveries {
		add(d.CreatedAt, d.ReceivedBy, "stock", fmt.Sprintf("Received %s from %s: %d units", d.Reference, d.Supplier.Name, d.Units), fmt.Sprintf("/admin/suppliers/%d/view", d.SupplierID))
	}

	// Routine staff activity, generated from a fixed seed so the log reads the same each run.
	var products []Product
	if err := db.Order("id").
		Find(&products).Error; err != nil {
		return err
	}
	staff := []string{"Maria Ochoa", "James Park", "Priya Nair", "Tom Becker", "Aya Hassan", "Liam Doyle"}
	r := rand.New(rand.NewSource(42))
	for day := 13; day >= 0; day-- {
		for n := 0; n < 3+r.Intn(4); n++ {
			who := staff[r.Intn(len(staff))]
			p := products[r.Intn(len(products))]
			at := businessHour(now, day, 8+r.Intn(10)).Add(time.Duration(r.Intn(60)) * time.Minute)
			url := fmt.Sprintf("/admin/products/%d/view", p.ID)
			switch r.Intn(5) {
			case 0:
				add(at, who, "stock", fmt.Sprintf("Restocked %s (+10)", p.Name), url)
			case 1:
				add(at, who, "catalogue", fmt.Sprintf("Updated the price of %s", p.Name), url)
			case 2:
				add(at, who, "catalogue", fmt.Sprintf("Edited the description of %s", p.Name), url)
			case 3:
				add(at, who, "team", "Signed in", "")
			default:
				add(at, who, "stock", fmt.Sprintf("Counted %s: %d on hand", p.Name, p.Stock), url)
			}
		}
	}
	return db.CreateInBatches(entries, 100).Error
}

// businessHour is a local time on a day before now.
func businessHour(now time.Time, daysAgo, hour int) time.Time {
	day := now.AddDate(0, 0, -daysAgo)
	return time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, time.Local)
}

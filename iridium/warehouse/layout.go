// Package warehouse holds the warehouse layout: halls, the aisles in each
// hall, and the bins along each aisle. Like an app's configuration file, the
// layout lives in memory rather than the database; slice drivers serve it to
// Iridium's forms and tables. Bins show the catalogue's current stock.
package warehouse

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
)

// Aisle is one aisle of a hall. ID is its position in the hall, from 1.
type Aisle struct {
	ID           uint
	Code         string
	Name         string
	Temperature  string
	PickPriority float64
	BinCapacity  int
	Closed       bool
	Notes        string
}

// Hall is a building of the warehouse.
type Hall struct {
	ID         int
	Name       string
	Short      string
	Categories []string
	Aisles     []Aisle
}

// Bin is one storage location along an aisle.
type Bin struct {
	ID        uint
	Code      string
	ProductID uint
	SKU       string
	Product   string
	Units     int
	Capacity  int
}

var (
	// Mu guards Halls; the aisle form's slice driver locks it while saving.
	Mu    sync.RWMutex
	Halls = []Hall{
		{ID: 1, Name: "North hall", Short: "N", Categories: []string{"Computers", "Electronics"}, Aisles: []Aisle{
			{ID: 1, Code: "N1", Name: "Laptops and desktops", Temperature: "ambient", PickPriority: 4, BinCapacity: 40},
			{ID: 2, Code: "N2", Name: "Displays and peripherals", Temperature: "ambient", PickPriority: 3, BinCapacity: 60},
			{ID: 3, Code: "N3", Name: "Small electronics", Temperature: "secure", PickPriority: 5, BinCapacity: 80, Notes: "High-value stock. Pick with a supervisor present."},
		}},
		{ID: 2, Name: "South hall", Short: "S", Categories: []string{"Furniture", "Office"}, Aisles: []Aisle{
			{ID: 1, Code: "S1", Name: "Furniture", Temperature: "ambient", PickPriority: 2, BinCapacity: 20, Notes: "Two-person lift for chairs."},
			{ID: 2, Code: "S2", Name: "Office supplies", Temperature: "ambient", PickPriority: 3, BinCapacity: 90},
		}},
		{ID: 3, Name: "Mezzanine", Short: "M", Categories: []string{"Audio", "Cables & Adapters"}, Aisles: []Aisle{
			{ID: 1, Code: "M1", Name: "Audio", Temperature: "cool", PickPriority: 3, BinCapacity: 50},
			{ID: 2, Code: "M2", Name: "Cables and adapters", Temperature: "ambient", PickPriority: 2, BinCapacity: 120},
			{ID: 3, Code: "M3", Name: "Overflow", Temperature: "ambient", PickPriority: 1, BinCapacity: 150, Closed: true, Notes: "Closed for re-racking."},
		}},
	}
)

// HallByID returns the index of a hall, or -1.
func HallByID(id int) int {
	return slices.IndexFunc(Halls, func(h Hall) bool { return h.ID == id })
}

// AisleDriver serves one hall's aisles. Saving an aisle writes the layout.
func AisleDriver(hallID int) (*slicedriver.SliceDriver[Aisle], error) {
	Mu.RLock()
	index := HallByID(hallID)
	Mu.RUnlock()
	if index < 0 {
		return nil, fmt.Errorf("hall %d does not exist", hallID)
	}
	return slicedriver.NewSliceDriver(&Halls[index].Aisles, &Mu), nil
}

// Bins lists an aisle's bins: the hall's products are spread across its open
// aisles, one bin each, holding the product's current stock.
func Bins(ctx context.Context, hallID int, aisleID uint) []Bin {
	Mu.RLock()
	index := HallByID(hallID)
	if index < 0 {
		Mu.RUnlock()
		return nil
	}
	hall := Halls[index]
	hall.Aisles = slices.Clone(hall.Aisles)
	Mu.RUnlock()

	var open []Aisle
	for _, a := range hall.Aisles {
		if !a.Closed {
			open = append(open, a)
		}
	}
	at := slices.IndexFunc(open, func(a Aisle) bool { return a.ID == aisleID })
	if at < 0 {
		return nil
	}
	aisle := open[at]
	var products []database.Product
	database.DB.WithContext(ctx).
		Joins("JOIN categories ON categories.id = products.category_id").
		Where("categories.name IN ?", hall.Categories).
		Order("products.id").Find(&products)
	var bins []Bin
	for i, p := range products {
		if i%len(open) != at {
			continue
		}
		n := uint(len(bins) + 1)
		bins = append(bins, Bin{ID: n, Code: fmt.Sprintf("%s-%02d", aisle.Code, n), ProductID: p.ID, SKU: p.SKU, Product: p.Name, Units: p.Stock, Capacity: aisle.BinCapacity})
	}
	return bins
}

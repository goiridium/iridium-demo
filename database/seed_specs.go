package database

import (
	"github.com/goiridium/iridium/core/collections"
	"gorm.io/gorm"
)

type pair = collections.Pair[string, string]

// categorySpecs are the specifications every product in a category starts with.
var categorySpecs = map[string][]pair{
	"Computers":         {{Key: "Connectivity", Value: "USB-C, Bluetooth 5.3"}, {Key: "Warranty", Value: "2 years"}, {Key: "Compatibility", Value: "macOS, Windows, Linux"}},
	"Audio":             {{Key: "Battery life", Value: "Up to 30 hours"}, {Key: "Connectivity", Value: "Bluetooth 5.3"}, {Key: "Warranty", Value: "1 year"}},
	"Furniture":         {{Key: "Material", Value: "Steel and recycled aluminium"}, {Key: "Assembly", Value: "Tool-free, under 10 minutes"}, {Key: "Warranty", Value: "5 years"}},
	"Cables & Adapters": {{Key: "Length", Value: "1.8 m"}, {Key: "Jacket", Value: "Braided nylon"}, {Key: "Warranty", Value: "Lifetime"}},
	"Office":            {{Key: "Material", Value: "Recycled polyester"}, {Key: "Warranty", Value: "1 year"}},
}

// productSpecs replace the category's defaults for the products customers ask
// about most.
var productSpecs = map[string][]pair{
	"Laptop Pro":          {{Key: "Processor", Value: "12-core, 4.1 GHz"}, {Key: "Memory", Value: "32 GB"}, {Key: "Storage", Value: "1 TB SSD"}, {Key: "Display", Value: "14.2\" 3024 × 1964"}, {Key: "Weight", Value: "1.6 kg"}, {Key: "Warranty", Value: "2 years"}},
	"Mechanical Keyboard": {{Key: "Switches", Value: "Tactile brown"}, {Key: "Layout", Value: "ANSI, 75%"}, {Key: "Backlight", Value: "Per-key RGB"}, {Key: "Connectivity", Value: "USB-C, Bluetooth"}, {Key: "Warranty", Value: "2 years"}},
	"Monitor 27\"":        {{Key: "Resolution", Value: "3840 × 2160"}, {Key: "Panel", Value: "IPS, HDR 600"}, {Key: "Refresh rate", Value: "144 Hz"}, {Key: "Inputs", Value: "2 × HDMI 2.1, DisplayPort, USB-C 90 W"}, {Key: "Warranty", Value: "3 years"}},
	"Wireless Headphones": {{Key: "Driver", Value: "40 mm dynamic"}, {Key: "Noise cancelling", Value: "Adaptive, 6 microphones"}, {Key: "Battery life", Value: "Up to 35 hours"}, {Key: "Weight", Value: "254 g"}, {Key: "Warranty", Value: "1 year"}},
	"Gaming Chair":        {{Key: "Material", Value: "Breathable mesh, aluminium base"}, {Key: "Max load", Value: "150 kg"}, {Key: "Recline", Value: "90° to 155°"}, {Key: "Armrests", Value: "4D adjustable"}, {Key: "Warranty", Value: "5 years"}},
	"Smart Watch":         {{Key: "Display", Value: "1.9\" AMOLED, always on"}, {Key: "Water resistance", Value: "5 ATM"}, {Key: "Battery life", Value: "Up to 7 days"}, {Key: "Sensors", Value: "Heart rate, SpO₂, GPS"}, {Key: "Warranty", Value: "1 year"}},
	"USB-C Hub":           {{Key: "Ports", Value: "HDMI 4K60, 2 × USB-A, USB-C PD, SD, microSD, Ethernet"}, {Key: "Pass-through", Value: "100 W"}, {Key: "Housing", Value: "Aluminium"}, {Key: "Warranty", Value: "2 years"}},
	"Desk Lamp":           {{Key: "Brightness", Value: "1000 lm, 5 levels"}, {Key: "Colour temperature", Value: "2700 K to 6500 K"}, {Key: "Power", Value: "USB-C, 12 W"}, {Key: "Warranty", Value: "2 years"}},
}

// supplierTerms are the trading terms agreed with each seeded supplier.
var supplierTerms = map[string][]pair{
	"Brightline Electronics": {{Key: "Account", Value: "BRT-20417"}, {Key: "Payment", Value: "Net 45"}, {Key: "Incoterms", Value: "FOB Kaohsiung"}, {Key: "Minimum order", Value: "$2,500 CAD"}, {Key: "Returns", Value: "30 days, 5% restocking"}},
	"Northern Office Supply": {{Key: "Account", Value: "NOS-1188"}, {Key: "Payment", Value: "Net 30"}, {Key: "Delivery", Value: "Next day in Ontario"}, {Key: "Minimum order", Value: "None"}},
	"CableCo Wholesale":      {{Key: "Account", Value: "CC-77310"}, {Key: "Payment", Value: "Net 30"}, {Key: "Incoterms", Value: "DAP Toronto"}, {Key: "Volume discount", Value: "4% over 500 units"}},
	"Soundwave Audio":        {{Key: "Account", Value: "SWA-DE-0932"}, {Key: "Payment", Value: "50% upfront, 50% on delivery"}, {Key: "Incoterms", Value: "EXW Hamburg"}, {Key: "Minimum order", Value: "10 units per line"}},
	"Ergo Works":             {{Key: "Account", Value: "EW-5521"}, {Key: "Payment", Value: "Net 60"}, {Key: "Incoterms", Value: "CIF Montréal"}, {Key: "Warranty claims", Value: "Handled by Ergo Works"}},
	"Pacific Trade Partners": {{Key: "Account", Value: "PTP-0094"}, {Key: "Payment", Value: "Prepaid"}, {Key: "Incoterms", Value: "FOB Singapore"}, {Key: "Inspection", Value: "Check quality on arrival"}},
}

// backfillSpecs gives products and suppliers without any specifications or
// terms the seeded ones, so an older database gains them too.
func backfillSpecs(db *gorm.DB) error {
	var products []Product
	if err := db.Preload("Category").
		Where("specs IS NULL OR specs = '' OR specs = 'null'").
		Find(&products).Error; err != nil {
		return err
	}
	for _, p := range products {
		specs, ok := productSpecs[p.Name]
		if !ok {
			specs = categorySpecs[p.Category.Name]
		}
		if len(specs) == 0 {
			continue
		}
		if err := db.Model(&Product{ID: p.ID}).
			Select("Specs").
			Updates(Product{Specs: specsColumn(specs)}).Error; err != nil {
			return err
		}
	}
	var suppliers []Supplier
	if err := db.Where("terms IS NULL OR terms = '' OR terms = 'null'").
		Find(&suppliers).Error; err != nil {
		return err
	}
	for _, s := range suppliers {
		terms, ok := supplierTerms[s.Name]
		if !ok {
			continue
		}
		if err := db.Model(&Supplier{ID: s.ID}).
			Select("Terms").
			Updates(Supplier{Terms: specsColumn(terms)}).Error; err != nil {
			return err
		}
	}
	return nil
}

// specsColumn copies seeded pairs so a record never shares the seed's slice.
func specsColumn(pairs []pair) []pair {
	return append([]pair(nil), pairs...)
}

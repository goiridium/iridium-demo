package database

import (
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// staffSeed is the staff accounts (the panel's users), with an admin and a
// non-admin role so the role-based policies are visible.
var staffSeed = []User{
	{Email: DemoEmail, Name: "Demo Admin", Roles: []string{"admin"}},
	{Email: "maria@northwind.dev", Name: "Maria Ochoa", Roles: []string{"staff"}},
	{Email: "james@northwind.dev", Name: "James Park", Roles: []string{"staff"}},
	{Email: "priya@northwind.dev", Name: "Priya Nair", Roles: []string{"staff"}},
	{Email: "tom@northwind.dev", Name: "Tom Becker", Roles: []string{"staff"}},
	{Email: "aya@northwind.dev", Name: "Aya Hassan", Roles: []string{"staff"}},
	{Email: "liam@northwind.dev", Name: "Liam Doyle", Roles: []string{"staff"}},
	{Email: "sofia@northwind.dev", Name: "Sofia Ricci", Roles: []string{"staff"}},
	{Email: "noah@northwind.dev", Name: "Noah Kim", Roles: []string{"staff"}},
	{Email: "emma@northwind.dev", Name: "Emma Larsen", Roles: []string{"staff"}},
	{Email: "omar@northwind.dev", Name: "Omar Farouk", Roles: []string{"staff"}},
	{Email: "ines@northwind.dev", Name: "Ines Costa", Roles: []string{"staff"}},
}

// staffArtwork is the bundled initials avatar of staffSeed[i].
func staffArtwork(i int) string { return fmt.Sprintf("/runtime/catalogue/team-%d.svg", i+1) }

func seedData(db *gorm.DB) error {
	// Check if data already exists
	var userCount int64
	if err := db.Model(&User{}).
		Count(&userCount).Error; err != nil {
		return err
	}
	var categoryCount int64
	if err := db.Model(&Category{}).
		Count(&categoryCount).Error; err != nil {
		return err
	}
	if userCount > 0 && categoryCount > 0 {
		return nil
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(DemoPassword), PasswordCost)
	if err != nil {
		return err
	}
	password := string(passwordHash)

	staff := make([]User, len(staffSeed))
	for i, member := range staffSeed {
		staff[i] = member
		staff[i].PasswordHash = password
		staff[i].Artwork = staffArtwork(i)
	}
	for i := range staff {
		if err := db.Where("email = ?", staff[i].Email).
			FirstOrCreate(&staff[i]).Error; err != nil {
			return err
		}
	}

	// Categories: a small self-referential tree to exercise nested pages. The
	// parent pointers reference IDs GORM fills on Create, so the tree is built
	// in two passes: top-level rows first, then the children.
	topLevel := []Category{
		{Name: "Electronics", Slug: "electronics", Color: "#3b82f6"},
		{Name: "Office", Slug: "office", Color: "#10b981"},
		{Name: "Cables & Adapters", Slug: "cables", Color: "#f59e0b"},
	}
	if err := db.Create(&topLevel).Error; err != nil {
		return err
	}
	categories := append([]Category(nil), topLevel...)
	children := []Category{
		{Name: "Computers", Slug: "computers", Color: "#6366f1", ParentID: &topLevel[0].ID},
		{Name: "Audio", Slug: "audio", Color: "#8b5cf6", ParentID: &topLevel[0].ID},
		{Name: "Furniture", Slug: "furniture", Color: "#14b8a6", ParentID: &topLevel[1].ID},
	}
	if err := db.Create(&children).Error; err != nil {
		return err
	}
	categories = append(categories, children...)

	catByName := func(name string) uint {
		for _, c := range categories {
			if c.Name == name {
				return c.ID
			}
		}
		return 0
	}

	// Products reference categories and use the richer fields: color swatches,
	// featured toggles, discount sliders and an active/archived status.
	type seedProduct struct {
		Name, Description, Image, Color string
		Price                           float64
		Stock                           int
		Category                        string
		Featured                        bool
		DiscountPct                     float64
		Status                          string
	}
	productsSeed := []seedProduct{
		{"Laptop Pro", "High-performance laptop for professionals", "/runtime/catalogue/computer.svg", "#1d4ed8", 1299.99, 15, "Computers", true, 5, "active"},
		{"Mechanical Keyboard", "RGB mechanical keyboard with tactile switches", "/runtime/catalogue/keyboard.svg", "#db2777", 89.99, 30, "Computers", true, 0, "active"},
		{"Monitor 27\"", "4K UHD monitor with HDR support", "/runtime/catalogue/display.svg", "#0ea5e9", 399.99, 20, "Computers", false, 10, "active"},
		{"Wireless Mouse", "Ergonomic wireless mouse with precision tracking", "/runtime/catalogue/accessory.svg", "#f43f5e", 29.99, 50, "Computers", false, 0, "active"},
		{"External SSD 1TB", "Portable solid-state drive with USB 3.2", "/runtime/catalogue/accessory.svg", "#64748b", 129.99, 28, "Computers", false, 0, "active"},
		{"Wireless Headphones", "Noise-cancelling over-ear headphones", "/runtime/catalogue/audio.svg", "#7c3aed", 249.99, 18, "Audio", true, 15, "active"},
		{"Bluetooth Speaker", "Portable waterproof speaker", "/runtime/catalogue/audio.svg", "#0891b2", 59.99, 42, "Audio", false, 0, "active"},
		{"Smart Watch", "Fitness tracking smartwatch", "/runtime/catalogue/accessory.svg", "#2563eb", 199.99, 26, "Audio", false, 0, "active"},
		{"Gaming Chair", "Ergonomic gaming chair with lumbar support", "/runtime/catalogue/chair.svg", "#16a34a", 299.99, 12, "Furniture", false, 20, "active"},
		{"Laptop Stand", "Aluminum laptop stand with cooling", "/runtime/catalogue/accessory.svg", "#94a3b8", 44.99, 38, "Furniture", false, 0, "active"},
		{"Monitor Arm", "Adjustable single monitor arm mount", "/runtime/catalogue/display.svg", "#475569", 89.99, 24, "Furniture", false, 0, "active"},
		{"Desk Lamp", "LED desk lamp with adjustable brightness", "/runtime/catalogue/office.svg", "#eab308", 34.99, 45, "Furniture", false, 0, "active"},
		{"USB-C Hub", "7-in-1 USB-C hub with HDMI and card reader", "/runtime/catalogue/accessory.svg", "#78716c", 49.99, 25, "Cables & Adapters", false, 0, "active"},
		{"HDMI Cable 4K", "High-speed HDMI cable 6ft", "/runtime/catalogue/accessory.svg", "#dc2626", 14.99, 70, "Cables & Adapters", false, 0, "active"},
		{"Surge Protector", "8-outlet surge protector with USB ports", "/runtime/catalogue/accessory.svg", "#ea580c", 29.99, 56, "Cables & Adapters", false, 0, "active"},
		{"Cable Organizer", "Desktop cable management system", "/runtime/catalogue/accessory.svg", "#65a30d", 15.99, 75, "Cables & Adapters", false, 0, "active"},
		{"Webcam HD", "1080p webcam with auto-focus", "/runtime/catalogue/accessory.svg", "#0f766e", 79.99, 35, "Computers", false, 0, "active"},
		{"Document Scanner", "Portable document scanner", "/runtime/catalogue/office.svg", "#155e75", 149.99, 19, "Computers", false, 0, "active"},
		{"Printer All-in-One", "Wireless printer with scanner and copier", "/runtime/catalogue/office.svg", "#334155", 199.99, 15, "Office", false, 0, "active"},
		{"Drawing Tablet", "Digital drawing tablet with pen", "/runtime/catalogue/computer.svg", "#4f46e5", 179.99, 22, "Computers", false, 0, "active"},
		{"Ring Light", "LED ring light for video calls", "/runtime/catalogue/audio.svg", "#f59e0b", 44.99, 33, "Audio", false, 0, "active"},
		{"Wireless Keyboard", "Compact wireless keyboard", "/runtime/catalogue/keyboard.svg", "#be123c", 49.99, 44, "Computers", false, 0, "archived"},
		{"USB Flash Drive 128GB", "High-speed USB 3.0 flash drive", "/runtime/catalogue/accessory.svg", "#0d9488", 24.99, 65, "Cables & Adapters", false, 0, "active"},
		{"Portable Charger", "20000mAh power bank with fast charging", "/runtime/catalogue/accessory.svg", "#0891b2", 39.99, 48, "Cables & Adapters", false, 0, "active"},
		{"Laptop Sleeve", "Protective laptop sleeve 15.6\"", "/runtime/catalogue/accessory.svg", "#0f172a", 19.99, 62, "Office", false, 0, "active"},
		{"Ergonomic Mouse Pad", "Mouse pad with wrist rest", "/runtime/catalogue/office.svg", "#4338ca", 22.99, 52, "Office", false, 0, "active"},
		{"Screen Cleaner Kit", "Cleaning kit for monitors and screens", "/runtime/catalogue/office.svg", "#0ea5e9", 12.99, 80, "Office", false, 0, "active"},
		{"Phone Stand", "Adjustable phone holder for desk", "/runtime/catalogue/accessory.svg", "#334155", 19.99, 55, "Office", false, 0, "active"},
		{"Microphone USB", "Professional USB microphone for streaming", "/runtime/catalogue/audio.svg", "#7c3aed", 99.99, 31, "Audio", true, 0, "active"},
		{"Desk Mat", "Large non-slip desk mat", "/runtime/catalogue/office.svg", "#166534", 24.99, 60, "Office", false, 0, "active"},
	}
	products := make([]Product, 0, len(productsSeed))
	for _, sp := range productsSeed {
		products = append(products, Product{
			Name:        sp.Name,
			Description: sp.Description,
			Price:       sp.Price,
			Stock:       sp.Stock,
			Artwork:     sp.Image,
			CategoryID:  catByName(sp.Category),
			Color:       sp.Color,
			Featured:    sp.Featured,
			DiscountPct: sp.DiscountPct,
			Status:      sp.Status,
		})
	}
	if err := db.Create(&products).Error; err != nil {
		return err
	}

	// Customers with loyalty tiers.
	type seedCustomer struct {
		Name, Email, Phone, Company, Tier string
	}
	customerSeed := []seedCustomer{
		{"Acme Corporation", "orders@acme.example", "+1 415 555 0101", "Acme Corp", "gold"},
		{"Globex Ltd", "procurement@globex.example", "+44 20 7946 0958", "Globex Ltd", "gold"},
		{"Initech", "purchasing@initech.example", "+1 512 555 0144", "Initech", "silver"},
		{"Umbrella Retail", "buy@umbrella.example", "+1 206 555 0199", "Umbrella Retail", "silver"},
		{"Hooli Store", "ops@hooli.example", "+1 650 555 0110", "Hooli Store", "silver"},
		{"Stark Industries", "fulfilment@stark.example", "+1 212 555 0180", "Stark Industries", "gold"},
		{"Wayne Enterprises", "supply@wayne.example", "+1 212 555 0177", "Wayne Enterprises", "gold"},
		{"Cyberdyne Systems", "orders@cyberdyne.example", "+1 408 555 0121", "Cyberdyne Systems", "bronze"},
		{"Pied Piper", "devices@piedpiper.example", "+1 415 555 0132", "Pied Piper", "bronze"},
		{"Soylent Corp", "stock@soylent.example", "+1 213 555 0150", "Soylent Corp", "bronze"},
		{"Tyrell Corporation", "purchasing@tyrell.example", "+1 213 555 0168", "Tyrell Corporation", "silver"},
		{"Vandelay Industries", "imports@vandelay.example", "+1 212 555 0190", "Vandelay Industries", "bronze"},
	}
	customers := make([]Customer, 0, len(customerSeed))
	for i, c := range customerSeed {
		customers = append(customers, Customer{
			Name:    c.Name,
			Email:   c.Email,
			Phone:   c.Phone,
			Company: c.Company,
			Tier:    c.Tier,
			Artwork: fmt.Sprintf("/runtime/catalogue/customer-%d.svg", i+1),
		})
	}
	if err := db.Create(&customers).Error; err != nil {
		return err
	}

	// Orders reference products and customers, and carry inline line items.
	now := time.Now()
	orders := []Order{
		{OrderNumber: "NW-1001", CustomerID: customers[0].ID, Status: "completed", Priority: false, TagColor: "#10b981", Items: itemsFor(products, "Laptop Pro", 2, "Wireless Mouse", 2), Notes: "Rush delivery requested."},
		{OrderNumber: "NW-1002", CustomerID: customers[1].ID, Status: "shipped", Priority: true, TagColor: "#f59e0b", Items: itemsFor(products, "Monitor 27\"", 4, "Monitor Arm", 4, "HDMI Cable 4K", 4)},
		{OrderNumber: "NW-1003", CustomerID: customers[2].ID, Status: "processing", Priority: false, TagColor: "#3b82f6", Items: itemsFor(products, "Mechanical Keyboard", 10, "Ergonomic Mouse Pad", 10)},
		{OrderNumber: "NW-1004", CustomerID: customers[3].ID, Status: "pending", Priority: true, TagColor: "#ef4444", Items: itemsFor(products, "Wireless Headphones", 1)},
		{OrderNumber: "NW-1005", CustomerID: customers[4].ID, Status: "shipped", Priority: false, TagColor: "#0ea5e9", Items: itemsFor(products, "External SSD 1TB", 3, "USB-C Hub", 3)},
		{OrderNumber: "NW-1006", CustomerID: customers[5].ID, Status: "completed", Priority: false, TagColor: "#10b981", Items: itemsFor(products, "Gaming Chair", 2, "Desk Mat", 2)},
		{OrderNumber: "NW-1007", CustomerID: customers[6].ID, Status: "processing", Priority: true, TagColor: "#f59e0b", Items: itemsFor(products, "Smart Watch", 6)},
		{OrderNumber: "NW-1008", CustomerID: customers[7].ID, Status: "pending", Priority: false, TagColor: "#8b5cf6", Items: itemsFor(products, "Bluetooth Speaker", 4, "Ring Light", 2)},
		{OrderNumber: "NW-1009", CustomerID: customers[8].ID, Status: "cancelled", Priority: false, TagColor: "#64748b", Items: itemsFor(products, "Drawing Tablet", 1)},
		{OrderNumber: "NW-1010", CustomerID: customers[9].ID, Status: "shipped", Priority: false, TagColor: "#0ea5e9", Items: itemsFor(products, "Printer All-in-One", 2, "Screen Cleaner Kit", 10)},
		{OrderNumber: "NW-1011", CustomerID: customers[10].ID, Status: "processing", Priority: false, TagColor: "#3b82f6", Items: itemsFor(products, "Portable Charger", 20, "USB Flash Drive 128GB", 20)},
		{OrderNumber: "NW-1012", CustomerID: customers[11].ID, Status: "completed", Priority: true, TagColor: "#ef4444", Items: itemsFor(products, "Microphone USB", 2, "Webcam HD", 2)},
		{OrderNumber: "NW-1013", CustomerID: customers[0].ID, Status: "pending", Priority: false, TagColor: "#8b5cf6", Items: itemsFor(products, "Laptop Stand", 5)},
		{OrderNumber: "NW-1014", CustomerID: customers[2].ID, Status: "shipped", Priority: false, TagColor: "#0ea5e9", Items: itemsFor(products, "Desk Lamp", 8, "Phone Stand", 8)},
		{OrderNumber: "NW-1015", CustomerID: customers[5].ID, Status: "processing", Priority: false, TagColor: "#3b82f6", Items: itemsFor(products, "Document Scanner", 1, "Cable Organizer", 5)},
	}
	// Uneven daily volume makes the trend useful without synthetic chart values.
	daysAgo := []int{13, 12, 11, 11, 9, 8, 8, 8, 6, 5, 3, 2, 2, 1, 0}
	for i := range orders {
		orders[i].CreatedAt = now.Add(-time.Duration(daysAgo[i]) * 24 * time.Hour)
		orders[i].RecalculateTotal()
	}
	if err := db.Create(&orders).Error; err != nil {
		return err
	}

	// Shipments for orders that are on their way or delivered.
	shipments := []Shipment{
		{OrderID: orders[0].ID, Carrier: "DHL", TrackingNumber: "DHL-8823-4101", Status: "delivered", ShippedAt: now.Add(-1 * 24 * time.Hour)},
		{OrderID: orders[4].ID, Carrier: "FedEx", TrackingNumber: "FDX-7721-0093", Status: "delivered", ShippedAt: now.Add(-5 * 24 * time.Hour)},
		{OrderID: orders[9].ID, Carrier: "UPS", TrackingNumber: "1Z-9988-2211", Status: "in_transit", ShippedAt: now.Add(-2 * 24 * time.Hour)},
		{OrderID: orders[13].ID, Carrier: "DHL", TrackingNumber: "DHL-1122-8890", Status: "pending", ShippedAt: time.Time{}},
	}
	if err := db.Create(&shipments).Error; err != nil {
		return err
	}

	return nil
}

// itemsFor builds line items from product names and quantities, looking up the
// product IDs and unit prices. Arguments alternate name (string) and quantity
// (int): itemsFor(products, "Laptop Pro", 2, "Wireless Mouse", 2).
func itemsFor(products []Product, args ...any) []OrderLineItem {
	priceByName := make(map[string]Product, len(products))
	for _, p := range products {
		priceByName[p.Name] = p
	}
	items := make([]OrderLineItem, 0, len(args)/2)
	for i := 0; i+1 < len(args); i += 2 {
		name, _ := args[i].(string)
		quantity, _ := args[i+1].(int)
		if quantity <= 0 {
			quantity = 1
		}
		p, ok := priceByName[name]
		if !ok {
			continue
		}
		items = append(items, OrderLineItem{ProductID: p.ID, Name: name, Quantity: quantity, UnitPrice: p.Price})
	}
	return items
}

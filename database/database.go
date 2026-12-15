package database

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/collections"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User is a staff account that can sign in to the store admin. It is also the
// model Iridium authenticates against, so it implements the user.IUser
// contract alongside the store's own fields.
type User struct {
	ID                uint     `gorm:"primaryKey" json:"id"`
	Email             string   `gorm:"uniqueIndex;not null" json:"email"`
	Name              string   `gorm:"not null" json:"name"`
	PasswordHash      string   `gorm:"not null" json:"password_hash"`
	Password          string   `gorm:"-" json:"-"`
	Roles             []string `gorm:"serializer:json" json:"roles"`
	ProfilePictureURL string   `json:"profile_picture_url"`
	// Artwork is the bundled picture shown until a photo is uploaded. It is
	// not an upload, so form state leaves it out.
	Artwork string `json:"artwork" form:"-"`
	// TablePrefs holds each table's settings for this user, keyed by table.
	// Forms never edit it directly, so form state leaves it out.
	TablePrefs map[string]TablePreferences `gorm:"serializer:json" json:"-" form:"-"`
	CreatedAt  time.Time                   `json:"created_at"`
	UpdatedAt  time.Time                   `json:"updated_at"`
}

// TablePreferences are one user's settings for one table. Each field turns a
// table feature on or off, or chooses between its variants.
type TablePreferences struct {
	Density       string   `json:"density"`
	Infinite      bool     `json:"infinite"`
	Pagination    string   `json:"pagination"`
	Live          bool     `json:"live"`
	Persist       bool     `json:"persist"`
	RowColours    bool     `json:"row_colours"`
	HiddenColumns []string `json:"hidden_columns"`
	Reorderable   bool     `json:"reorderable"`
	MultiSort     bool     `json:"multi_sort"`
	SortLabels    bool     `json:"sort_labels"`
	MenuLeft      bool     `json:"menu_left"`
	RightClick    bool     `json:"right_click"`
	HiddenTabs    []string `json:"hidden_tabs"`
}

// IsAdmin reports whether the account carries the admin role.
func (u *User) IsAdmin() bool {
	return u.HasRole("admin")
}

// HasRole reports whether the account carries a specific role.
func (u *User) HasRole(role string) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// BeforeSave hashes a new password without replacing an existing hash on edit.
func (u *User) BeforeSave(tx *gorm.DB) error {
	// GORM updates may use a zero-valued model and a separate destination.
	if destination, ok := tx.Statement.Dest.(*User); ok {
		u = destination
	}
	if u.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), PasswordCost)
		if err != nil {
			return err
		}
		u.PasswordHash = string(hash)
		u.Password = ""
	}
	if u.PasswordHash == "" {
		return errors.New("a password is required for a new user")
	}
	return nil
}

// GetID is the account's key as Iridium names users: its digits.
func (u *User) GetID() string {
	return user.FormatID(u.ID)
}

// GetPasswordHash lets the account sign in with its password.
func (u *User) GetPasswordHash() string {
	return u.PasswordHash
}

// Users finds staff accounts for Iridium's sign-in (sessionguard): by the ID
// a session keeps and by the email address an account signs in with.
type Users struct {
	DB *gorm.DB
}

// FindByID returns the account with this ID, or nil for none.
func (p Users) FindByID(ctx context.Context, id string) (user.IUser, error) {
	return p.find(ctx, "id = ?", id)
}

// FindByIdentifier returns the account with this email address, or nil for
// none.
func (p Users) FindByIdentifier(ctx context.Context, identifier string) (user.IUser, error) {
	return p.find(ctx, "email = ?", identifier)
}

func (p Users) find(ctx context.Context, query string, arg string) (user.IUser, error) {
	var usr User
	err := p.DB.WithContext(ctx).
		Where(query, arg).
		First(&usr).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &usr, nil
}

// LowStockThreshold is the stock level below which a product needs reordering.
const LowStockThreshold = 25

// Product is an item in the store catalogue. Suppliers is the other side of a
// many-to-many relationship; it is managed from the supplier page rather than
// the product form, so form state never carries it.
type Product struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	SKU         string     `gorm:"index" json:"sku"`
	Name        string     `gorm:"not null" json:"name"`
	Description string     `json:"description"`
	Price       float64    `gorm:"not null" json:"price"`
	Cost        float64    `gorm:"default:0" json:"cost"`
	Stock       int        `gorm:"default:0" json:"stock"`
	ImageURL    string     `json:"image_url"`
	Artwork     string     `json:"artwork" form:"-"` // bundled picture shown until an image is uploaded
	CategoryID  uint       `gorm:"index" json:"category_id"`
	Category    Category   `gorm:"foreignKey:CategoryID" json:"category"`
	Suppliers   []Supplier `gorm:"many2many:supplier_products" json:"-" form:"-"`
	Color       string     `json:"color"`
	Featured    bool       `gorm:"default:false" json:"featured"`
	DiscountPct float64    `gorm:"default:0" json:"discount_pct"`
	Status      string     `gorm:"default:'active'" json:"status"`
	// Specs are the product's specifications (material, weight, warranty) as
	// ordered pairs, edited with a key-value field and stored as JSON.
	Specs     []collections.Pair[string, string] `gorm:"serializer:json" json:"specs"`
	CreatedAt time.Time                          `json:"created_at"`
	UpdatedAt time.Time                          `json:"updated_at"`
}

// SalePrice is the price after the product's discount.
func (p Product) SalePrice() float64 {
	return math.Round(p.Price*(1-p.DiscountPct/100)*100) / 100
}

// MarginPct is the gross margin on the sale price, or 0 without a price.
func (p Product) MarginPct() float64 {
	sale := p.SalePrice()
	if sale <= 0 {
		return 0
	}
	return (sale - p.Cost) / sale * 100
}

// Supplier provides stock. Products is a many-to-many relationship through the
// supplier_products join table, and Deliveries a has-many.
type Supplier struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	Name         string `gorm:"not null" json:"name"`
	Email        string `json:"email"`
	Country      string `json:"country"`
	LeadTimeDays int    `gorm:"default:7" json:"lead_time_days"`
	Rating       int    `gorm:"default:3" json:"rating"`
	Color        string `json:"color"`
	Preferred    bool   `gorm:"default:false" json:"preferred"`
	Notes        string `json:"notes"`
	// Terms are the trading terms agreed with the supplier (payment, shipping,
	// minimum order), edited with a key-value field and stored as JSON.
	Terms      []collections.Pair[string, string] `gorm:"serializer:json" json:"terms"`
	Products   []Product                          `gorm:"many2many:supplier_products" json:"-" form:"-"`
	Deliveries []Delivery                         `gorm:"foreignKey:SupplierID" json:"-" form:"-"`
	CreatedAt  time.Time                          `json:"created_at"`
	UpdatedAt  time.Time                          `json:"updated_at"`
}

// DeliveryLine is one received line of a supplier delivery.
type DeliveryLine struct {
	ProductID uint    `json:"product_id"`
	SKU       string  `json:"sku"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitCost  float64 `json:"unit_cost"`
}

// Delivery records stock received from a supplier through the import page.
type Delivery struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	Reference  string         `gorm:"not null" json:"reference"`
	SupplierID uint           `gorm:"not null;index" json:"supplier_id"`
	Supplier   Supplier       `gorm:"foreignKey:SupplierID" json:"supplier"`
	FileName   string         `json:"file_name"`
	ReceivedBy string         `json:"received_by"`
	Lines      []DeliveryLine `gorm:"serializer:json" json:"lines"`
	Units      int            `json:"units"`
	Value      float64        `json:"value"`
	Skipped    int            `json:"skipped"`
	Notes      string         `json:"notes"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

// Activity is one entry in the store's activity log. The log page loads one
// day of entries at a time, so At is indexed.
type Activity struct {
	ID      uint      `gorm:"primaryKey" json:"id"`
	At      time.Time `gorm:"index" json:"at"`
	Actor   string    `json:"actor"`
	Kind    string    `json:"kind"`
	Message string    `json:"message"`
	URL     string    `json:"url"`
}

// Category groups products and may nest under a parent category. The parent
// back-reference is excluded from form state so the self-referential tree
// never recurses while serialising.
type Category struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	Slug      string    `json:"slug"`
	Color     string    `json:"color"`
	ParentID  *uint     `gorm:"index" json:"parent_id"`
	Parent    *Category `gorm:"foreignKey:ParentID" json:"-" form:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// A category cannot be its own ancestor, even after its parent is changed.
func (c *Category) BeforeSave(tx *gorm.DB) error {
	if destination, ok := tx.Statement.Dest.(*Category); ok {
		c = destination
	}
	seen := map[uint]bool{c.ID: true}
	parent := c.ParentID
	for parent != nil {
		if seen[*parent] {
			return errors.New("a category cannot be nested beneath itself")
		}
		seen[*parent] = true
		var ancestor Category
		if err := tx.Session(&gorm.Session{NewDB: true}).
			First(&ancestor, *parent).Error; err != nil {
			return err
		}
		parent = ancestor.ParentID
	}
	return nil
}

// Customer is a store customer.
type Customer struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	Email     string    `gorm:"not null" json:"email"`
	Phone     string    `json:"phone"`
	Company   string    `json:"company"`
	AvatarURL string    `json:"avatar_url"`
	Artwork   string    `json:"artwork" form:"-"` // bundled picture shown until an avatar is uploaded
	Tier      string    `gorm:"default:'bronze'" json:"tier"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// OrderLineItem is one line of an order, stored inline on the order record.
type OrderLineItem struct {
	ProductID uint    `json:"product_id"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}

// LineTotal is the value of this line before any order-level discount.
func (i OrderLineItem) LineTotal() float64 {
	return float64(i.Quantity) * i.UnitPrice
}

// Order is a customer's order with an inline line-item repeater.
type Order struct {
	ID          uint            `gorm:"primaryKey" json:"id"`
	OrderNumber string          `gorm:"not null;uniqueIndex" json:"order_number"`
	CustomerID  uint            `gorm:"not null;index" json:"customer_id"`
	Customer    Customer        `gorm:"foreignKey:CustomerID" json:"customer"`
	Status      string          `gorm:"default:'pending'" json:"status"`
	Priority    bool            `gorm:"default:false" json:"priority"`
	TagColor    string          `json:"tag_color"`
	Notes       string          `json:"notes"`
	Items       []OrderLineItem `gorm:"serializer:json" json:"items"`
	Total       float64         `json:"total"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// RecalculateTotal derives the order total from its line items.
func (o *Order) RecalculateTotal() {
	var total float64
	for _, item := range o.Items {
		total += item.LineTotal()
	}
	o.Total = math.Round(total*100) / 100
}

// BeforeSave keeps the stored total in sync with the line items.
func (o *Order) BeforeSave(tx *gorm.DB) error {
	if destination, ok := tx.Statement.Dest.(*Order); ok {
		o = destination
	}
	if len(o.Items) == 0 {
		return errors.New("an order needs at least one line item")
	}
	for i := range o.Items {
		item := &o.Items[i]
		if item.Quantity < 1 || item.Quantity > 10000 || item.UnitPrice < 0 || math.IsNaN(item.UnitPrice) || math.IsInf(item.UnitPrice, 0) {
			return errors.New("invalid order quantity or price")
		}
		var product Product
		if err := tx.Session(&gorm.Session{NewDB: true}).
			First(&product, item.ProductID).Error; err != nil {
			return fmt.Errorf("order product: %w", err)
		}
		item.Name = product.Name
	}
	o.RecalculateTotal()
	return nil
}

// Shipment tracks fulfilment of one order. It is mounted as a nested resource
// beneath Orders, so the order is resolved from the active route.
type Shipment struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	OrderID        uint      `gorm:"not null;index" json:"order_id"`
	Order          Order     `gorm:"foreignKey:OrderID" json:"order"`
	Carrier        string    `gorm:"not null" json:"carrier"`
	TrackingNumber string    `gorm:"not null" json:"tracking_number"`
	Status         string    `gorm:"default:'pending'" json:"status"`
	ShippedAt      time.Time `json:"shipped_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

var DB *gorm.DB

const DemoEmail = "demo@goiridium.dev"
const DemoPassword = "iridium-demo"

// InitDB initialises the database connection and runs migrations.
func InitDB(dbPath string) (*gorm.DB, error) {
	db, err := openDatabase(dbPath)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			if pool, poolErr := db.DB(); poolErr == nil {
				pool.Close()
			}
		}
	}()
	// Migrate and seed before exposing the connection to resources.
	err = db.AutoMigrate(
		&User{},
		&Category{},
		&Product{},
		&Customer{},
		&Order{},
		&Shipment{},
		&Supplier{},
		&Delivery{},
		&Activity{},
		&DatabaseNotification{},
	)
	if err != nil {
		return nil, err
	}
	err = SeedData(db)
	if err != nil {
		return nil, err
	}
	err = moveArtworkOutOfUploads(db)
	if err != nil {
		return nil, err
	}
	DB = db

	return db, nil
}

// moveArtworkOutOfUploads updates databases seeded before Artwork existed,
// which kept the bundled pictures in the upload fields. Iridium accepts only
// upload IDs there, so those records could not be saved.
func moveArtworkOutOfUploads(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		for _, move := range []struct{ table, upload string }{{"products", "image_url"}, {"customers", "avatar_url"}} {
			err := tx.Exec("UPDATE " + move.table + " SET artwork = " + move.upload + ", " + move.upload + " = '' WHERE " + move.upload + " LIKE '/runtime/catalogue/%'").Error
			if err != nil {
				return err
			}
		}
		for i, member := range staffSeed {
			err := tx.Model(&User{}).
				Where("email = ? AND (artwork IS NULL OR artwork = '')", member.Email).
				UpdateColumn("artwork", staffArtwork(i)).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// SeedData initialises the demo once and rolls back a partially failed seed.
func SeedData(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := seedData(tx); err != nil {
			return err
		}
		return seedInventory(tx)
	})
}

// IsAdmin reports whether an authenticated user carries the admin role.
func IsAdmin(iu user.IUser) bool {
	if u, ok := iu.(*User); ok {
		return u.IsAdmin()
	}
	return false
}

// UserID is the store's own key of the request's signed-in user, for the
// state the demo keeps per user (drafts, watched orders). ok is false for a
// guest. Iridium names users by GetID(), which is this key as text.
func UserID(ctx interface{ User() (user.IUser, bool) }) (uint, bool) {
	iu, ok := ctx.User()
	if !ok {
		return 0, false
	}
	u, ok := iu.(*User)
	if !ok || u == nil {
		return 0, false
	}
	return u.ID, true
}

// IsAdminContext reports whether the request's authenticated user is an admin.
// It accepts any Iridium context that exposes User(), including panel pages,
// record pages, table actions and inline-edit callbacks.
func IsAdminContext(ctx interface{ User() (user.IUser, bool) }) bool {
	iu, ok := ctx.User()
	return ok && IsAdmin(iu)
}

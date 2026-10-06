package database

import (
	"errors"
	"fmt"
	"time"

	"github.com/iridiumgo/iridium/core/auth/user"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	Email             string    `gorm:"uniqueIndex;not null" json:"email"`
	Name              string    `gorm:"not null" json:"name"`
	PasswordHash      string    `gorm:"not null" json:"password_hash"`
	Password          string    `gorm:"-" json:"-"`
	Roles             []string  `gorm:"serializer:json" json:"roles"`
	ProfilePictureURL string    `json:"profile_picture_url"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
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

func (u *User) GetByID(id uint) (user.IUser, error) {
	var usr User
	err := DB.Where("id = ?", id).First(&usr).Error
	if err != nil {
		return nil, err
	}
	return &usr, nil
}

func (u *User) GetID() uint {
	return u.ID
}

func (u *User) GetIdentifier() string {
	return u.Email
}

func (u *User) GetPasswordHash() string {
	return u.PasswordHash
}

func (u *User) GetByIdentifier(identifier string) (user.IUser, error) {
	var usr User
	err := DB.Where("email = ?", identifier).First(&usr).Error
	if err != nil {
		return nil, err
	}
	return &usr, nil
}

// Product represents a product in the inventory
type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	Price       float64   `gorm:"not null" json:"price"`
	Stock       int       `gorm:"default:0" json:"stock"`
	ImageURL    string    `json:"image_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Appointment represents a scheduled appointment
type Appointment struct {
	ID           uint        `gorm:"primaryKey" json:"id"`
	UserID       uint        `gorm:"not null;index" json:"user_id"`
	User         User        `gorm:"foreignKey:UserID" json:"user"`
	Title        string      `gorm:"not null" json:"title"`
	Description  string      `json:"description"`
	StartTime    time.Time   `gorm:"not null;index" json:"start_time"`
	EndTime      time.Time   `gorm:"not null" json:"end_time"`
	Status       string      `gorm:"default:'scheduled'" json:"status"` // scheduled, completed, cancelled
	BlackoutTime []time.Time `gorm:"serializer:json" json:"blackout_time"`
	RelatedFiles []string    `gorm:"serializer:json" json:"related_files"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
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
	err = db.AutoMigrate(&User{}, &Product{}, &Appointment{})
	if err != nil {
		return nil, err
	}
	err = SeedData(db)
	if err != nil {
		return nil, err
	}
	DB = db

	return db, nil
}

// SeedData initialises the demo once and rolls back a partially failed seed.
func SeedData(db *gorm.DB) error {
	return db.Transaction(seedData)
}

func seedData(db *gorm.DB) error {
	// Check if data already exists
	var userCount int64
	if err := db.Model(&User{}).Count(&userCount).Error; err != nil {
		return err
	}
	if userCount > 0 {
		return nil // Data already seeded
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(DemoPassword), PasswordCost)
	if err != nil {
		return err
	}
	password := string(passwordHash)
	// Create sample users
	users := []User{
		{Email: DemoEmail, Name: "Demo Admin", PasswordHash: password, Roles: []string{"admin"}},
		{
			Email:             "john.doe@example.com",
			Name:              "John Doe",
			Roles:             []string{"user"},
			ProfilePictureURL: "https://i.pravatar.cc/150?img=3",
			PasswordHash:      password,
		},
		{
			Email:             "jane.smith@example.com",
			Name:              "Jane Smith",
			Roles:             []string{"user"},
			ProfilePictureURL: "https://i.pravatar.cc/150?img=2",
			PasswordHash:      password,
		},
		{
			Email:             "bob.wilson@example.com",
			Name:              "Bob Wilson",
			Roles:             []string{"user"},
			ProfilePictureURL: "https://i.pravatar.cc/150?img=1",
			PasswordHash:      password,
		},
	}
	// Enough records make the user table's pagination useful straight away.
	for i := 1; i <= 27; i++ {
		users = append(users, User{Email: fmt.Sprintf("demo.user.%02d@example.com", i), Name: fmt.Sprintf("Demo User %02d", i), PasswordHash: password, Roles: []string{"user"}})
	}

	if err := db.Create(&users).Error; err != nil {
		return err
	}

	// Create 30 sample products
	products := []Product{
		{Name: "Laptop Pro", Description: "High-performance laptop for professionals", Price: 1299.99, Stock: 15, ImageURL: "https://images.unsplash.com/photo-1496181133206-80ce9b88a853?w=400"},
		{Name: "Wireless Mouse", Description: "Ergonomic wireless mouse with precision tracking", Price: 29.99, Stock: 50, ImageURL: "https://images.unsplash.com/photo-1527864550417-7fd91fc51a46?w=400"},
		{Name: "Mechanical Keyboard", Description: "RGB mechanical keyboard with tactile switches", Price: 89.99, Stock: 30, ImageURL: "https://images.unsplash.com/photo-1587829741301-dc798b83add3?w=400"},
		{Name: "USB-C Hub", Description: "7-in-1 USB-C hub with HDMI and card reader", Price: 49.99, Stock: 25, ImageURL: "https://images.unsplash.com/photo-1625948515291-69613efd103f?w=400"},
		{Name: "Monitor 27\"", Description: "4K UHD monitor with HDR support", Price: 399.99, Stock: 20, ImageURL: "https://images.unsplash.com/photo-1527443224154-c4a3942d3acf?w=400"},
		{Name: "Webcam HD", Description: "1080p webcam with auto-focus", Price: 79.99, Stock: 35, ImageURL: "https://images.unsplash.com/photo-1587826080692-f439cd0b70da?w=400"},
		{Name: "Desk Lamp", Description: "LED desk lamp with adjustable brightness", Price: 34.99, Stock: 45, ImageURL: "https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=400"},
		{Name: "External SSD 1TB", Description: "Portable solid-state drive with USB 3.2", Price: 129.99, Stock: 28, ImageURL: "https://images.unsplash.com/photo-1597872200969-2b65d56bd16b?w=400"},
		{Name: "Wireless Headphones", Description: "Noise-cancelling over-ear headphones", Price: 249.99, Stock: 18, ImageURL: "https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=400"},
		{Name: "Gaming Chair", Description: "Ergonomic gaming chair with lumbar support", Price: 299.99, Stock: 12, ImageURL: "https://images.unsplash.com/photo-1598550476439-6847785fcea6?w=400"},
		{Name: "Desk Mat", Description: "Large non-slip desk mat", Price: 24.99, Stock: 60, ImageURL: "https://images.unsplash.com/photo-1625225233840-695456021cde?w=400"},
		{Name: "Laptop Stand", Description: "Aluminum laptop stand with cooling", Price: 44.99, Stock: 38, ImageURL: "https://images.unsplash.com/photo-1527864550417-7fd91fc51a46?w=400"},
		{Name: "Cable Organizer", Description: "Desktop cable management system", Price: 15.99, Stock: 75, ImageURL: "https://images.unsplash.com/photo-1558618666-fcd25c85cd64?w=400"},
		{Name: "Drawing Tablet", Description: "Digital drawing tablet with pen", Price: 179.99, Stock: 22, ImageURL: "https://images.unsplash.com/photo-1612198188060-c7c2a3b66eae?w=400"},
		{Name: "Microphone USB", Description: "Professional USB microphone for streaming", Price: 99.99, Stock: 31, ImageURL: "https://images.unsplash.com/photo-1589003077984-894e133dabab?w=400"},
		{Name: "Phone Stand", Description: "Adjustable phone holder for desk", Price: 19.99, Stock: 55, ImageURL: "https://images.unsplash.com/photo-1598327105666-5b89351aff97?w=400"},
		{Name: "Bluetooth Speaker", Description: "Portable waterproof speaker", Price: 59.99, Stock: 42, ImageURL: "https://images.unsplash.com/photo-1608043152269-423dbba4e7e1?w=400"},
		{Name: "Smart Watch", Description: "Fitness tracking smartwatch", Price: 199.99, Stock: 26, ImageURL: "https://images.unsplash.com/photo-1579586337278-3befd40fd17a?w=400"},
		{Name: "Portable Charger", Description: "20000mAh power bank with fast charging", Price: 39.99, Stock: 48, ImageURL: "https://images.unsplash.com/photo-1609091839311-d5365f9ff1c5?w=400"},
		{Name: "Ring Light", Description: "LED ring light for video calls", Price: 44.99, Stock: 33, ImageURL: "https://images.unsplash.com/photo-1598134493156-d0159f2c9e3d?w=400"},
		{Name: "Ergonomic Mouse Pad", Description: "Mouse pad with wrist rest", Price: 22.99, Stock: 52, ImageURL: "https://images.unsplash.com/photo-1527864550417-7fd91fc51a46?w=400"},
		{Name: "USB Flash Drive 128GB", Description: "High-speed USB 3.0 flash drive", Price: 24.99, Stock: 65, ImageURL: "https://images.unsplash.com/photo-1624823183493-ed5832f48f18?w=400"},
		{Name: "Screen Cleaner Kit", Description: "Cleaning kit for monitors and screens", Price: 12.99, Stock: 80, ImageURL: "https://images.unsplash.com/photo-1585421514738-01798e348b17?w=400"},
		{Name: "Document Scanner", Description: "Portable document scanner", Price: 149.99, Stock: 19, ImageURL: "https://images.unsplash.com/photo-1612815154858-60aa4c59eaa6?w=400"},
		{Name: "Wireless Keyboard", Description: "Compact wireless keyboard", Price: 49.99, Stock: 44, ImageURL: "https://images.unsplash.com/photo-1587829741301-dc798b83add3?w=400"},
		{Name: "Monitor Arm", Description: "Adjustable single monitor arm mount", Price: 89.99, Stock: 24, ImageURL: "https://images.unsplash.com/photo-1527443224154-c4a3942d3acf?w=400"},
		{Name: "Printer All-in-One", Description: "Wireless printer with scanner and copier", Price: 199.99, Stock: 15, ImageURL: "https://images.unsplash.com/photo-1612815154858-60aa4c59eaa6?w=400"},
		{Name: "HDMI Cable 4K", Description: "High-speed HDMI cable 6ft", Price: 14.99, Stock: 70, ImageURL: "https://images.unsplash.com/photo-1558618666-fcd25c85cd64?w=400"},
		{Name: "Surge Protector", Description: "8-outlet surge protector with USB ports", Price: 29.99, Stock: 56, ImageURL: "https://images.unsplash.com/photo-1558618666-fcd25c85cd64?w=400"},
		{Name: "Laptop Sleeve", Description: "Protective laptop sleeve 15.6\"", Price: 19.99, Stock: 62, ImageURL: "https://images.unsplash.com/photo-1496181133206-80ce9b88a853?w=400"},
	}

	if err := db.Create(&products).Error; err != nil {
		return err
	}

	// Create 30 sample appointments
	now := time.Now()
	appointments := []Appointment{
		{UserID: users[0].ID, Title: "Product Demo", Description: "Demonstration of new product features", StartTime: now.Add(24 * time.Hour), EndTime: now.Add(25 * time.Hour), Status: "scheduled"},
		{UserID: users[1].ID, Title: "Sales Meeting", Description: "Quarterly sales review meeting", StartTime: now.Add(48 * time.Hour), EndTime: now.Add(50 * time.Hour), Status: "scheduled"},
		{UserID: users[0].ID, Title: "Training Session", Description: "New employee training", StartTime: now.Add(-24 * time.Hour), EndTime: now.Add(-22 * time.Hour), Status: "completed"},
		{UserID: users[2].ID, Title: "Client Consultation", Description: "Initial consultation with new client", StartTime: now.Add(72 * time.Hour), EndTime: now.Add(73 * time.Hour), Status: "scheduled"},
		{UserID: users[1].ID, Title: "Team Standup", Description: "Daily team synchronization", StartTime: now.Add(12 * time.Hour), EndTime: now.Add(12*time.Hour + 30*time.Minute), Status: "scheduled"},
		{UserID: users[0].ID, Title: "Project Review", Description: "Monthly project progress review", StartTime: now.Add(96 * time.Hour), EndTime: now.Add(98 * time.Hour), Status: "scheduled"},
		{UserID: users[2].ID, Title: "Workshop", Description: "Technical workshop on new tools", StartTime: now.Add(120 * time.Hour), EndTime: now.Add(124 * time.Hour), Status: "scheduled"},
		{UserID: users[1].ID, Title: "Interview", Description: "Job interview for senior developer", StartTime: now.Add(36 * time.Hour), EndTime: now.Add(37 * time.Hour), Status: "scheduled"},
		{UserID: users[0].ID, Title: "Planning Meeting", Description: "Sprint planning for next iteration", StartTime: now.Add(-48 * time.Hour), EndTime: now.Add(-46 * time.Hour), Status: "completed"},
		{UserID: users[2].ID, Title: "Code Review", Description: "Peer code review session", StartTime: now.Add(60 * time.Hour), EndTime: now.Add(61 * time.Hour), Status: "scheduled"},
		{UserID: users[1].ID, Title: "Client Presentation", Description: "Presenting quarterly results", StartTime: now.Add(84 * time.Hour), EndTime: now.Add(86 * time.Hour), Status: "scheduled"},
		{UserID: users[0].ID, Title: "Onboarding", Description: "New team member onboarding", StartTime: now.Add(108 * time.Hour), EndTime: now.Add(112 * time.Hour), Status: "scheduled"},
		{UserID: users[2].ID, Title: "System Maintenance", Description: "Scheduled system maintenance window", StartTime: now.Add(144 * time.Hour), EndTime: now.Add(146 * time.Hour), Status: "scheduled"},
		{UserID: users[1].ID, Title: "Budget Review", Description: "Department budget review", StartTime: now.Add(-72 * time.Hour), EndTime: now.Add(-70 * time.Hour), Status: "completed"},
		{UserID: users[0].ID, Title: "Customer Support Call", Description: "Addressing customer concerns", StartTime: now.Add(18 * time.Hour), EndTime: now.Add(19 * time.Hour), Status: "scheduled"},
		{UserID: users[2].ID, Title: "Architecture Discussion", Description: "Discussing system architecture changes", StartTime: now.Add(54 * time.Hour), EndTime: now.Add(56 * time.Hour), Status: "scheduled"},
		{UserID: users[1].ID, Title: "Team Lunch", Description: "Team building lunch", StartTime: now.Add(66 * time.Hour), EndTime: now.Add(68 * time.Hour), Status: "scheduled"},
		{UserID: users[0].ID, Title: "Performance Review", Description: "Annual performance review", StartTime: now.Add(132 * time.Hour), EndTime: now.Add(134 * time.Hour), Status: "scheduled"},
		{UserID: users[2].ID, Title: "Security Audit", Description: "Quarterly security audit", StartTime: now.Add(-96 * time.Hour), EndTime: now.Add(-92 * time.Hour), Status: "completed"},
		{UserID: users[1].ID, Title: "Vendor Meeting", Description: "Meeting with software vendors", StartTime: now.Add(42 * time.Hour), EndTime: now.Add(43 * time.Hour), Status: "scheduled"},
		{UserID: users[0].ID, Title: "Marketing Sync", Description: "Sync with marketing team", StartTime: now.Add(78 * time.Hour), EndTime: now.Add(79 * time.Hour), Status: "scheduled"},
		{UserID: users[2].ID, Title: "Infrastructure Review", Description: "Cloud infrastructure review", StartTime: now.Add(102 * time.Hour), EndTime: now.Add(104 * time.Hour), Status: "scheduled"},
		{UserID: users[1].ID, Title: "UX Research Session", Description: "User experience research", StartTime: now.Add(126 * time.Hour), EndTime: now.Add(128 * time.Hour), Status: "scheduled"},
		{UserID: users[0].ID, Title: "Release Planning", Description: "Planning next release cycle", StartTime: now.Add(-120 * time.Hour), EndTime: now.Add(-118 * time.Hour), Status: "completed"},
		{UserID: users[2].ID, Title: "Database Optimization", Description: "Optimizing database queries", StartTime: now.Add(30 * time.Hour), EndTime: now.Add(32 * time.Hour), Status: "scheduled"},
		{UserID: users[1].ID, Title: "Partnership Discussion", Description: "Discussing potential partnerships", StartTime: now.Add(90 * time.Hour), EndTime: now.Add(92 * time.Hour), Status: "scheduled"},
		{UserID: users[0].ID, Title: "Documentation Sprint", Description: "Writing technical documentation", StartTime: now.Add(114 * time.Hour), EndTime: now.Add(118 * time.Hour), Status: "scheduled"},
		{UserID: users[2].ID, Title: "API Design Review", Description: "Reviewing API design decisions", StartTime: now.Add(138 * time.Hour), EndTime: now.Add(140 * time.Hour), Status: "scheduled"},
		{UserID: users[1].ID, Title: "Incident Postmortem", Description: "Reviewing recent incident", StartTime: now.Add(-12 * time.Hour), EndTime: now.Add(-10 * time.Hour), Status: "completed"},
		{UserID: users[0].ID, Title: "Strategy Session", Description: "Quarterly strategy planning", StartTime: now.Add(156 * time.Hour), EndTime: now.Add(160 * time.Hour), Status: "scheduled"},
	}

	if err := db.Create(&appointments).Error; err != nil {
		return err
	}

	return nil
}

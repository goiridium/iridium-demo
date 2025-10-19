package database

import (
	"time"

	"github.com/iridiumgo/iridium/core/driver/database"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	Email             string    `gorm:"uniqueIndex;not null" json:"email"`
	Name              string    `gorm:"not null" json:"name"`
	ProfilePictureURL string    `json:"profile_picture_url"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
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
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null;index" json:"user_id"`
	User        User      `gorm:"foreignKey:UserID" json:"user"`
	Title       string    `gorm:"not null" json:"title"`
	Description string    `json:"description"`
	StartTime   time.Time `gorm:"not null;index" json:"start_time"`
	EndTime     time.Time `gorm:"not null" json:"end_time"`
	Status      string    `gorm:"default:'scheduled'" json:"status"` // scheduled, completed, cancelled
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// InitDB initializes the database connection and runs migrations
func InitDB(dbPath string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	database.SetDB(db)

	// Auto-migrate the schemas
	err = db.AutoMigrate(&User{}, &Product{}, &Appointment{})
	if err != nil {
		return nil, err
	}
	SeedData(db)

	return db, nil
}

// SeedData adds some sample data to the database for demo purposes
func SeedData(db *gorm.DB) error {
	// Check if data already exists
	var userCount int64
	db.Model(&User{}).Count(&userCount)
	if userCount > 0 {
		return nil // Data already seeded
	}

	// Create sample users
	users := []User{
		{
			Email:             "john.doe@example.com",
			Name:              "John Doe",
			ProfilePictureURL: "https://i.pravatar.cc/150?img=1",
		},
		{
			Email:             "jane.smith@example.com",
			Name:              "Jane Smith",
			ProfilePictureURL: "https://i.pravatar.cc/150?img=2",
		},
		{
			Email:             "bob.wilson@example.com",
			Name:              "Bob Wilson",
			ProfilePictureURL: "https://i.pravatar.cc/150?img=3",
		},
	}

	if err := db.Create(&users).Error; err != nil {
		return err
	}

	// Create sample products
	products := []Product{
		{
			Name:        "Laptop Pro",
			Description: "High-performance laptop for professionals",
			Price:       1299.99,
			Stock:       15,
			ImageURL:    "https://images.unsplash.com/photo-1496181133206-80ce9b88a853?w=400",
		},
		{
			Name:        "Wireless Mouse",
			Description: "Ergonomic wireless mouse with precision tracking",
			Price:       29.99,
			Stock:       50,
			ImageURL:    "https://images.unsplash.com/photo-1527864550417-7fd91fc51a46?w=400",
		},
		{
			Name:        "Mechanical Keyboard",
			Description: "RGB mechanical keyboard with tactile switches",
			Price:       89.99,
			Stock:       30,
			ImageURL:    "https://images.unsplash.com/photo-1587829741301-dc798b83add3?w=400",
		},
		{
			Name:        "USB-C Hub",
			Description: "7-in-1 USB-C hub with HDMI and card reader",
			Price:       49.99,
			Stock:       25,
			ImageURL:    "https://images.unsplash.com/photo-1625948515291-69613efd103f?w=400",
		},
	}

	if err := db.Create(&products).Error; err != nil {
		return err
	}

	// Create sample appointments
	now := time.Now()
	appointments := []Appointment{
		{
			UserID:      users[0].ID,
			Title:       "Product Demo",
			Description: "Demonstration of new product features",
			StartTime:   now.Add(24 * time.Hour),
			EndTime:     now.Add(25 * time.Hour),
			Status:      "scheduled",
		},
		{
			UserID:      users[1].ID,
			Title:       "Sales Meeting",
			Description: "Quarterly sales review meeting",
			StartTime:   now.Add(48 * time.Hour),
			EndTime:     now.Add(50 * time.Hour),
			Status:      "scheduled",
		},
		{
			UserID:      users[0].ID,
			Title:       "Training Session",
			Description: "New employee training",
			StartTime:   now.Add(-24 * time.Hour),
			EndTime:     now.Add(-22 * time.Hour),
			Status:      "completed",
		},
	}

	if err := db.Create(&appointments).Error; err != nil {
		return err
	}

	return nil
}

//go:build js && wasm

package database

import (
	"github.com/ncruces/go-sqlite3/gormlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const PasswordCost = bcrypt.MinCost
const BrowserDemo = true

func openDatabase(_ string) (*gorm.DB, error) {
	db, err := gorm.Open(gormlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Error)})
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	// One connection owns the in-memory database; SQL temporaries stay in RAM.
	pool.SetMaxOpenConns(1)
	pool.SetMaxIdleConns(1)
	if err := db.Exec("PRAGMA temp_store=MEMORY").Error; err != nil {
		pool.Close()
		return nil, err
	}
	if err := db.Exec("PRAGMA foreign_keys=ON").Error; err != nil {
		pool.Close()
		return nil, err
	}
	return db, nil
}

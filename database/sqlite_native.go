//go:build !(js && wasm)

package database

import (
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const PasswordCost = bcrypt.DefaultCost
const BrowserDemo = false

func openDatabase(dbPath string) (*gorm.DB, error) {
	return gorm.Open(sqlite.Open(dbPath+"?_foreign_keys=on"), &gorm.Config{})
}

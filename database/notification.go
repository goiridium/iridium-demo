package database

import "github.com/iridiumgo/iridium/core/notification"

// DatabaseNotification is the store's persisted-notification model. Embedding
// notification.Record supplies the fields and methods the inbox requires while
// keeping the concrete type (and table) local to this application.
type DatabaseNotification struct {
	notification.Record
}

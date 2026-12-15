package database

import (
	"context"
	"time"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/network/sse"
)

// ActivityFEID prefixes every live table showing the activity log. Recording an
// entry pushes a refresh to tables whose FEID starts with it.
const ActivityFEID = "activity"

// ActivityKinds lists the log's categories with their display labels.
var ActivityKinds = []struct{ Key, Label string }{
	{"order", "Orders"},
	{"shipping", "Shipping"},
	{"stock", "Stock"},
	{"catalogue", "Catalogue"},
	{"team", "Team"},
}

// OnActivity, when set, also receives each new entry; the native server
// writes them to its log file.
var OnActivity func(Activity)

// LogActivity appends an entry to the store's activity log. Open log tables
// refresh over SSE, so a second browser tab sees the entry arrive.
func LogActivity(ctx context.Context, actor, kind, message, url string) {
	entry := Activity{At: time.Now(), Actor: actor, Kind: kind, Message: message, URL: url}
	if DB.WithContext(ctx).
		Create(&entry).Error != nil {
		return
	}
	if OnActivity != nil {
		OnActivity(entry)
	}
	// ctx carries the app's broker: a request's, or app.Context's in the
	// background.
	sse.From(ctx).
		UpdateByFEIDPrefix(ActivityFEID)
}

// ActorName names the signed-in user for the activity log.
func ActorName(ctx interface{ User() (user.IUser, bool) }) string {
	if iu, ok := ctx.User(); ok {
		if account, ok := iu.(*User); ok {
			return account.Name
		}
	}
	return "Someone"
}

// ActivityForDay loads one calendar day of the log, newest first. The log page
// reads a day at a time, as an app might read one day's log file.
func ActivityForDay(ctx context.Context, day time.Time) ([]Activity, error) {
	start := midnight(day)
	var entries []Activity
	err := DB.WithContext(ctx).
		Where("at >= ? AND at < ?", start, start.AddDate(0, 0, 1)).
		Order("at DESC, id DESC").
		Find(&entries).Error
	return entries, err
}

// ActivityRetention is how long the log keeps entries.
const ActivityRetention = 60 * 24 * time.Hour

// ActivityDays lists the local days that have log entries, oldest first. Each
// day is one indexed lookup, so the cost doesn't grow with the log.
func ActivityDays(ctx context.Context) []time.Time {
	var first []Activity
	if DB.WithContext(ctx).
		Order("at ASC").
		Limit(1).
		Find(&first).Error != nil || len(first) == 0 {
		return nil
	}
	today := midnight(time.Now())
	day := midnight(first[0].At.Local())
	if oldest := midnight(today.Add(-ActivityRetention)); day.Before(oldest) {
		day = oldest
	}
	var days []time.Time
	for ; !day.After(today); day = day.AddDate(0, 0, 1) {
		var hit []uint
		DB.WithContext(ctx).
			Model(&Activity{}).
			Where("at >= ? AND at < ?", day, day.AddDate(0, 0, 1)).
			Limit(1).
			Pluck("id", &hit)
		if len(hit) > 0 {
			days = append(days, day)
		}
	}
	return days
}

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

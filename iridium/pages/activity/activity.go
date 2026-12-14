//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Activity -source=./database/database.go

package activity

import (
	"fmt"
	"sync"
	"time"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget/stats"
	"gorm.io/gorm"
)

const dayFormat = "2006-01-02"

// NewActivityPage reads the log one day at a time. The day picker is a table
// filter, and the table's DriverFn uses its value to choose what to load, as an
// app would open one day's log file. New entries arrive live over SSE.
func NewActivityPage() pages.IPanelPage {
	return PanelTablePage("activity", LogTable()).
		Title("Activity log").
		NavLabel("Activity log").
		Description("Everything that happens in the store. Pick a day to load its log; today's updates live.").
		NavGroup("Operations").
		NavIcon(icons.ScrollText).
		NavOrder(3).
		HeaderComponents(preview.Button("activity")).
		HeaderWidgets(todayStats()).
		ContentSize(enum.PageSize12Xl)
}

func LogTable() *ActivityTable {
	return Table().
		ID(database.ActivityFEID).
		Live().
		// A day can hold hundreds of entries: rows load as you scroll, and the
		// bar below counts them.
		InfiniteScroll().
		InfiniteScrollingBottomBar().
		PerPage(25, 50, 100).
		EmptyMessage("Nothing was logged on this day.").
		TitleFn(func(ctx *ctxdriver.Table) (string, error) {
			day := selectedDay(ctx.TableRequest.FilterValue("Date"))
			if sameDay(day, time.Now()) {
				return "Today", nil
			}
			return day.Format("Monday, January 2"), nil
		}).
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[database.Activity], error) {
			entries, err := database.ActivityForDay(ctx.Request.Context(), selectedDay(ctx.TableRequest.FilterValue("Date")))
			if err != nil {
				return nil, err
			}
			return slicedriver.New(&entries, &sync.RWMutex{}).
				// The date chose the source, so the rows themselves all match it.
				WithFilter("Date", func(*database.Activity, driver.Filter) bool { return true }).
				WithFilter("Kind", func(a *database.Activity, f driver.Filter) bool {
					return f.Get() == "" || a.Kind == f.Get()
				}), nil
		}).
		ClickURLFn(func(ctx *ctxdriver.TableRow[database.Activity]) (string, error) {
			return ctx.Model.URL, nil
		}).
		Columns(
			TextColumn("At").
				Label("Time").
				Sortable().
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Activity]) (string, error) {
					return ctx.Model.At.Local().Format("15:04"), nil
				}),
			TextColumn("Actor").
				Label("Who").
				Searchable().
				Sortable(),
			BadgeColumn("Kind").
				Label("Area").
				StateFn(func(v string, _ *ctxdriver.TableCell[database.Activity]) (string, error) {
					for _, k := range database.ActivityKinds {
						if k.Key == v {
							return k.Label, nil
						}
					}
					return v, nil
				}).
				CustomColorFn(func(ctx *ctxdriver.TableCell[database.Activity]) (string, error) {
					return kindColours[ctx.Model.Kind], nil
				}),
			TextColumn("Message").
				Label("What happened").
				Searchable(),
		).
		Filters(
			TimeFilter("Date").
				Label("Day").
				Pinned().
				HideFromActiveFilters().
				PrefixIcon(icons.CalendarDays).
				DefaultValueFn(func(*ctxdriver.Column) (string, error) { return time.Now().Format(dayFormat), nil }).
				MaxDateFn(func(*ctxdriver.Column) (*time.Time, error) { now := time.Now(); return &now, nil }).
				// Only days with entries can be picked, and today is always offered.
				WhitelistDatesFn(func(ctx *ctxdriver.Column) ([]time.Time, error) {
					return append(database.ActivityDays(ctx.Request.Context()), time.Now()), nil
				}),
			TabFilter("Kind").
				AboveTable().
				Tabs(kindTabs()),
		)
}

var kindColours = map[string]string{
	"order":     "#2563eb",
	"shipping":  "#0d9488",
	"stock":     "#d97706",
	"catalogue": "#7c3aed",
	"team":      "#64748b",
}

func kindTabs() []Pair {
	tabs := make([]Pair, 0, len(database.ActivityKinds))
	for _, k := range database.ActivityKinds {
		tabs = append(tabs, Pair{Key: k.Key, Value: k.Label})
	}
	return tabs
}

// selectedDay parses the picker's value, falling back to today.
func selectedDay(value string, ok bool) time.Time {
	if ok && len(value) >= len(dayFormat) {
		if day, err := time.ParseInLocation(dayFormat, value[:len(dayFormat)], time.Local); err == nil {
			return day
		}
	}
	return time.Now()
}

func sameDay(a, b time.Time) bool {
	return a.Format(dayFormat) == b.Format(dayFormat)
}

func todayStats() *stats.StatsWidgetResolvable {
	count := func(ctx *ctxwidget.Widget, kind string) string {
		now := time.Now()
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
		var n int64
		query := database.DB.WithContext(ctx.Request.Context()).
			Model(&database.Activity{}).
			Where("at >= ?", start)
		if kind != "" {
			query = query.Where("kind = ?", kind)
		}
		query.Count(&n)
		return fmt.Sprint(n)
	}
	return StatWidget("today").
		Stats(
			Stat("Entries logged today").
				Title("Today").
				Icon(icons.ScrollText).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) { return count(ctx, ""), nil }),
			Stat("Orders placed or changed").
				Title("Orders").
				Icon(icons.ShoppingCart).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) { return count(ctx, "order"), nil }),
			Stat("Packed and shipped").
				Title("Shipping").
				Icon(icons.Truck).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) { return count(ctx, "shipping"), nil }),
			Stat("Deliveries and restocks").
				Title("Stock").
				Icon(icons.Boxes).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) { return count(ctx, "stock"), nil }),
		)
}

// LatestTable is a compact, live list of the newest entries for the
// dashboard. Its FEID shares the log's prefix, so new entries refresh it too.
func LatestTable() *ActivityTable {
	return Table(gormdriver.NewWithDB[database.Activity](database.DB).
		WithGlobalQuery(func(q *gorm.DB) *gorm.DB { return q.Order("at DESC, id DESC") })).
		ID(database.ActivityFEID+"-latest").
		Live().
		PerPage(6).
		ClickURLFn(func(ctx *ctxdriver.TableRow[database.Activity]) (string, error) {
			return ctx.Model.URL, nil
		}).
		Columns(
			TextColumn("At").
				Label("When").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Activity]) (string, error) {
					return ctx.Model.At.Local().Format("Jan 2, 15:04"), nil
				}),
			TextColumn("Actor").
				Label("Who"),
			TextColumn("Message").
				Label("What happened"),
		)
}

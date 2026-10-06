package widgets

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/widget/stats"
)

func NewStatWidget() *stats.StatsWidgetResolvable {
	// Resolve values for each request so saved changes appear when the dashboard is revisited.
	return stats.NewStatsWidgetResolvable("dashboard-stats").Stats(
		stats.NewStatResolvable("").Title("Users").Icon(icons.UsersRound).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var count int64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.User{}).Count(&count).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprint(count)
			}),
		stats.NewStatResolvable("").Title("Scheduled Appointments").Icon(icons.CalendarClock).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var count int64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Appointment{}).Where("status = ?", "scheduled").Count(&count).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprint(count)
			}),
		stats.NewStatResolvable("").Title("Total Inventory Value").Icon(icons.DollarSign).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var value float64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Product{}).Select("COALESCE(SUM(price * stock), 0)").Scan(&value).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprintf("$%.2f CAD", value)
			}),
	)
}

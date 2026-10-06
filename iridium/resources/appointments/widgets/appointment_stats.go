package widgets

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/widget/stats"
)

func NewAppointmentStats() *stats.StatsWidgetResolvable {
	return stats.NewStatsWidgetResolvable("appointment-stats").Stats(
		stats.NewStatResolvable("").Title("Appointments").Icon(icons.Calendar).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var count int64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Appointment{}).Count(&count).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprint(count)
			}),
		stats.NewStatResolvable("").Title("Scheduled").Icon(icons.CalendarClock).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var count int64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Appointment{}).Where("status = ?", "scheduled").Count(&count).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprint(count)
			}),
		stats.NewStatResolvable("").Title("Completed").Icon(icons.Check).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var count int64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Appointment{}).Where("status = ?", "completed").Count(&count).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprint(count)
			}),
	)
}

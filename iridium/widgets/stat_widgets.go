package widgets

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/widget/stats"
)

func NewStatWidget() *stats.StatsWidgetResolvable {
	var userCount, appointmentCount int64
	var totalValue float64
	database.DB.Model(&database.User{}).Count(&userCount)
	database.DB.Model(&database.Appointment{}).
		Where("status = ?", "scheduled").
		Count(&appointmentCount)

	database.DB.
		Model(&database.Product{}).
		Select("SUM(price * stock)").
		Scan(&totalValue)

	widget := stats.NewStatsWidgetResolvable("/stats").
		SetStats(
			*stats.NewStatResolvable("").
				SetTitle("Users").
				SetDescription(
					fmt.Sprintf(
						"%d", userCount,
					),
				).
				SetIcon(icons.UsersRound),
			*stats.NewStatResolvable("").
				SetTitle("Scheduled Appointments").
				SetDescription(
					fmt.Sprintf(
						"%d", appointmentCount,
					),
				).
				SetIcon(icons.CalendarClock),
			*stats.NewStatResolvable("").
				SetTitle("Total Inventory Value").
				SetDescription(
					fmt.Sprintf(
						"$%.2f CAD", totalValue,
					),
				).
				SetIcon(icons.DollarSign),
		)
	return widget
}

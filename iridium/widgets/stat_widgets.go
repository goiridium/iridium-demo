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
		Stats(
			stats.NewStatResolvable("").
				Title("Users").
				Description(
					fmt.Sprintf(
						"%d", userCount,
					),
				).
				Icon(icons.UsersRound),
			stats.NewStatResolvable("").
				Title("Scheduled Appointments").
				Description(
					fmt.Sprintf(
						"%d", appointmentCount,
					),
				).
				Icon(icons.CalendarClock),
			stats.NewStatResolvable("").
				Title("Total Inventory Value").
				Description(
					fmt.Sprintf(
						"$%.2f CAD", totalValue,
					),
				).
				Icon(icons.DollarSign),
		)
	return widget
}

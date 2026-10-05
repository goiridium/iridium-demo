package widgets

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/widget/stats"
)

func NewUserStats() *stats.StatsWidgetResolvable {
	var userCount, deletedUsers int64

	database.DB.Model(&database.User{}).Count(&userCount)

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
				Title("Deleted Users").
				Description(
					fmt.Sprintf(
						"%d", deletedUsers,
					),
				).
				Icon(icons.CalendarClock),
		)
	return widget
}

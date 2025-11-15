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
				SetTitle("Deleted Users").
				SetDescription(
					fmt.Sprintf(
						"%d", deletedUsers,
					),
				).
				SetIcon(icons.CalendarClock),
		)
	return widget
}

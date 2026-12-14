package widgets

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/widget/stats"
)

func NewUserStats() *stats.StatsWidgetResolvable {
	return stats.New("user-stats").
		Stats(
			stats.NewStat("").
				Title("Users").
				Icon(icons.UsersRound).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.User{}).
						Count(&count).Error; err != nil {
						return "Unavailable", nil
					}
					return fmt.Sprint(count), nil
				}),
			stats.NewStat("").
				Title("Administrators").
				Icon(icons.ShieldCheck).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.User{}).
						Where("roles LIKE ?", `%"admin"%`).
						Count(&count).Error; err != nil {
						return "Unavailable", nil
					}
					return fmt.Sprint(count), nil
				}),
		)
}

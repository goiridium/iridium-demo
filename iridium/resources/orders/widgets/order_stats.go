package widgets

import (
	"fmt"

	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
)

func NewOrderStats() *stats.StatsWidgetResolvable {
	return stats.New("order-stats").
		Stats(
			stats.NewStat("").
				Title("Open orders").
				Icon(icons.ShoppingCart).
				DescriptionFn(func(ctx *ctxWidget.Widget) string {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Order{}).
						Where("status IN ?", []string{"pending", "processing"}).
						Count(&count).Error; err != nil {
						return "Unavailable"
					}
					return fmt.Sprint(count)
				}),
			stats.NewStat("").
				Title("Priority").
				Icon(icons.CircleAlert).
				DescriptionFn(func(ctx *ctxWidget.Widget) string {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Order{}).
						Where("priority = ? AND status IN ?", true, []string{"pending", "processing"}).
						Count(&count).Error; err != nil {
						return "Unavailable"
					}
					return fmt.Sprint(count)
				}),
			stats.NewStat("").
				Title("Revenue (completed)").
				Icon(icons.Banknote).
				DescriptionFn(func(ctx *ctxWidget.Widget) string {
					var total float64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Order{}).
						Where("status = ?", "completed").
						Select("COALESCE(SUM(total), 0)").
						Scan(&total).Error; err != nil {
						return "Unavailable"
					}
					return fmt.Sprintf("$%.2f CAD", total)
				}),
		)
}

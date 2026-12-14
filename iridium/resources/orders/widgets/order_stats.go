package widgets

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/widget/stats"
)

func NewOrderStats() *stats.StatsWidgetResolvable {
	return stats.New("order-stats").
		Stats(
			stats.NewStat("").
				Title("Open orders").
				Icon(icons.ShoppingCart).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Order{}).
						Where("status IN ?", []string{"pending", "processing"}).
						Count(&count).Error; err != nil {
						return "Unavailable", nil
					}
					return fmt.Sprint(count), nil
				}),
			stats.NewStat("").
				Title("Priority").
				Icon(icons.CircleAlert).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Order{}).
						Where("priority = ? AND status IN ?", true, []string{"pending", "processing"}).
						Count(&count).Error; err != nil {
						return "Unavailable", nil
					}
					return fmt.Sprint(count), nil
				}),
			stats.NewStat("").
				Title("Revenue (completed)").
				Icon(icons.Banknote).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
					var total float64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Order{}).
						Where("status = ?", "completed").
						Select("COALESCE(SUM(total), 0)").
						Scan(&total).Error; err != nil {
						return "Unavailable", nil
					}
					return fmt.Sprintf("$%.2f CAD", total), nil
				}),
		)
}

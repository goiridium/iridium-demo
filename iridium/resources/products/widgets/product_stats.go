package widgets

import (
	"fmt"

	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
)

func NewProductStats() *stats.StatsWidgetResolvable {
	return stats.New("product-stats").
		Stats(
			stats.NewStat("").
				Title("Products").
				Icon(icons.Package).
				DescriptionFn(func(ctx *ctxWidget.Widget) string {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Product{}).
						Count(&count).Error; err != nil {
						return "Unavailable"
					}
					return fmt.Sprint(count)
				}),
			stats.NewStat("").
				Title("Low stock").
				Icon(icons.CircleAlert).
				DescriptionFn(func(ctx *ctxWidget.Widget) string {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Product{}).
						Where("stock < ?", 25).
						Count(&count).Error; err != nil {
						return "Unavailable"
					}
					return fmt.Sprint(count)
				}),
			stats.NewStat("").
				Title("Featured").
				Icon(icons.Star).
				DescriptionFn(func(ctx *ctxWidget.Widget) string {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Product{}).
						Where("featured = ?", true).
						Count(&count).Error; err != nil {
						return "Unavailable"
					}
					return fmt.Sprint(count)
				}),
		)
}

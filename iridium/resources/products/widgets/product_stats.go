package widgets

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/widget/stats"
)

func NewProductStats() *stats.StatsWidgetResolvable {
	return stats.NewStatsWidgetResolvable("product-stats").Stats(
		stats.NewStatResolvable("").Title("Products").Icon(icons.Package).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var count int64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Product{}).Count(&count).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprint(count)
			}),
		stats.NewStatResolvable("").Title("Low stock").Icon(icons.CircleAlert).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var count int64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Product{}).Where("stock < ?", 25).Count(&count).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprint(count)
			}),
		stats.NewStatResolvable("").Title("Featured").Icon(icons.Star).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var count int64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Product{}).Where("featured = ?", true).Count(&count).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprint(count)
			}),
	)
}

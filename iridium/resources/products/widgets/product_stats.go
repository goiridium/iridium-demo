package widgets

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/widget/stats"
)

func NewProductStats() *stats.StatsWidgetResolvable {
	return stats.New("product-stats").
		Stats(
			stats.NewStat("").
				Title("Products").
				Icon(icons.Package).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Product{}).
						Count(&count).Error; err != nil {
						return "Unavailable", nil
					}
					return fmt.Sprint(count), nil
				}),
			stats.NewStat("").
				Title("Low stock").
				Icon(icons.CircleAlert).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Product{}).
						Where("stock < ?", 25).
						Count(&count).Error; err != nil {
						return "Unavailable", nil
					}
					return fmt.Sprint(count), nil
				}),
			stats.NewStat("").
				Title("Featured").
				Icon(icons.Star).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Product{}).
						Where("featured = ?", true).
						Count(&count).Error; err != nil {
						return "Unavailable", nil
					}
					return fmt.Sprint(count), nil
				}),
		)
}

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
		stats.NewStatResolvable("").Title("Products").Icon(icons.Box).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var count int64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Product{}).Count(&count).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprint(count)
			}),
		stats.NewStatResolvable("").Title("Low Stock").Icon(icons.ShoppingBag).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var count int64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Product{}).Where("stock < ?", 25).Count(&count).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprint(count)
			}),
		stats.NewStatResolvable("").Title("Inventory Value").Icon(icons.DollarSign).
			DescriptionFn(func(ctx *ctxWidget.Widget) string {
				var value float64
				if err := database.DB.WithContext(ctx.Request.Context()).Model(&database.Product{}).Select("COALESCE(SUM(price * stock), 0)").Scan(&value).Error; err != nil {
					return "Unavailable"
				}
				return fmt.Sprintf("$%.2f CAD", value)
			}),
	)
}

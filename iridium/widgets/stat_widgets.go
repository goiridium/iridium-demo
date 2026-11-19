package widgets

import (
	"fmt"

	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
)

func NewStatWidget() *stats.StatsWidgetResolvable {
	// Resolve values for each request so saved changes appear when the dashboard is revisited.
	return stats.New("dashboard-stats").
		Stats(
			stats.NewStat("").
				Title("Customers").
				Icon(icons.Contact).
				DescriptionFn(func(ctx *ctxWidget.Widget) string {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Customer{}).
						Count(&count).Error; err != nil {
						return "Unavailable"
					}
					return fmt.Sprint(count)
				}),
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
				Title("Low stock products").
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
				Title("Inventory value").
				Icon(icons.Banknote).
				DescriptionFn(func(ctx *ctxWidget.Widget) string {
					var value float64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Product{}).
						Select("COALESCE(SUM(price * stock), 0)").
						Scan(&value).Error; err != nil {
						return "Unavailable"
					}
					return fmt.Sprintf("$%.2f CAD", value)
				}),
		)
}

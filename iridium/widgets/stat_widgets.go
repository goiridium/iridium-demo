package widgets

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/widget/stats"
)

func NewStatWidget() *stats.StatsWidgetResolvable {
	// Resolve values for each request so saved changes appear when the dashboard is revisited.
	return stats.New("dashboard-stats").
		Stats(
			stats.NewStat("").
				Title("Customers").
				Icon(icons.Contact).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Customer{}).
						Count(&count).Error; err != nil {
						return "Unavailable", nil
					}
					return fmt.Sprint(count), nil
				}),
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
				Title("Low stock products").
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
				Title("Inventory value").
				Icon(icons.Banknote).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
					var value float64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Product{}).
						Select("COALESCE(SUM(price * stock), 0)").
						Scan(&value).Error; err != nil {
						return "Unavailable", nil
					}
					return fmt.Sprintf("$%.2f CAD", value), nil
				}),
		)
}

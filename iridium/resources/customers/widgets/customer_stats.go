package widgets

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/widget/stats"
)

func NewCustomerStats() *stats.StatsWidgetResolvable {
	return stats.New("customer-stats").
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
				Title("Gold tier").
				Icon(icons.Award).
				DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
					var count int64
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Customer{}).
						Where("tier = ?", "gold").
						Count(&count).Error; err != nil {
						return "Unavailable", nil
					}
					return fmt.Sprint(count), nil
				}),
		)
}

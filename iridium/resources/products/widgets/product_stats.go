package widgets

import (
	"fmt"

	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/widget/stats"
)

func NewProductStats() *stats.StatsWidgetResolvable {
	var count int64
	database.DB.Model(&databaseModels.Product{}).Count(&count)

	var totalStock int64
	database.DB.Model(&databaseModels.Product{}).Select("COALESCE(SUM(stock), 0)").Row().Scan(&totalStock)

	var totalPrice float64
	database.DB.Model(&databaseModels.Product{}).Select("COALESCE(SUM(price), 0)").Row().Scan(&totalPrice)

	widget := stats.NewStatsWidgetResolvable("/stats").
		SetStats(
			*stats.NewStatResolvable("product_count").SetTitle("Product Count").SetDescription(
				fmt.Sprintf(
					"%d", count,
				),
			).SetIcon(icons.Sigma),
			*stats.NewStatResolvable("total_stock").SetTitle("Total In Stock").SetDescription(
				fmt.Sprintf(
					"%d", totalStock,
				),
			).SetIcon(icons.BriefcaseConveyorBelt),
			*stats.NewStatResolvable("total_price").SetTitle("Sum of Prices").SetDescription(
				fmt.Sprintf(
					"$%.2f", totalPrice,
				),
			).SetIcon(icons.DollarSign),
		)
	return widget
}

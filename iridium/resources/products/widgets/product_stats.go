package widgets

import (
	"fmt"

	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/widget/stats"
)

func NewProductStats() *stats.StatsWidgetResolvable {
	var count int64
	databaseModels.DB.Model(&databaseModels.Product{}).Count(&count)

	var totalStock int64
	databaseModels.DB.Model(&databaseModels.Product{}).Select("COALESCE(SUM(stock), 0)").Row().Scan(&totalStock)

	var totalPrice float64
	databaseModels.DB.Model(&databaseModels.Product{}).Select("COALESCE(SUM(price), 0)").Row().Scan(&totalPrice)

	widget := stats.NewStatsWidgetResolvable("/stats").
		Stats(
			stats.NewStatResolvable("product_count").Title("Product Count").Description(
				fmt.Sprintf(
					"%d", count,
				),
			).Icon(icons.Sigma),
			stats.NewStatResolvable("total_stock").Title("Total In Stock").Description(
				fmt.Sprintf(
					"%d", totalStock,
				),
			).Icon(icons.BriefcaseConveyorBelt),
			stats.NewStatResolvable("total_price").Title("Sum of Prices").Description(
				fmt.Sprintf(
					"$%.2f", totalPrice,
				),
			).Icon(icons.DollarSign),
		)
	return widget
}

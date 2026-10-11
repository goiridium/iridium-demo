package panels

import (
	"time"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/widget/chart"
)

// NewOrderStatusChart shows how many orders are at each stage of fulfilment.
func NewOrderStatusChart() *chart.ChartWidgetResolvable[*ctxWidget.Widget] {
	return chart.NewChartWidgetResolvable[*ctxWidget.Widget]("order-status").
		Label("Order pipeline").ChartType("bar").
		ChartDataFn(func(ctx *ctxWidget.Widget) map[string]any {
			statuses := []string{"pending", "processing", "shipped", "completed", "cancelled"}
			labels := []string{"Pending", "Processing", "Shipped", "Completed", "Cancelled"}
			counts := make([]int64, len(statuses))
			for i, status := range statuses {
				database.DB.WithContext(ctx.Request.Context()).Model(&database.Order{}).Where("status = ?", status).Count(&counts[i])
			}
			return map[string]any{
				"categories": labels,
				"series":     []map[string]any{{"name": "Orders", "data": counts}},
			}
		})
}

// NewCategoryChart is a bar of products per category.
func NewCategoryChart() *chart.ChartWidgetResolvable[*ctxWidget.Widget] {
	return chart.NewChartWidgetResolvable[*ctxWidget.Widget]("products-by-category").
		Label("Products by category").ChartType("bar").
		ChartDataFn(func(ctx *ctxWidget.Widget) map[string]any {
			var rows []struct {
				Name  string
				Count int64
			}
			database.DB.WithContext(ctx.Request.Context()).
				Table("products").
				Select("categories.name as name, COUNT(products.id) as count").
				Joins("JOIN categories ON categories.id = products.category_id").
				Group("categories.name").Order("count DESC").
				Scan(&rows)
			labels := make([]string, 0, len(rows))
			counts := make([]int64, 0, len(rows))
			for _, r := range rows {
				labels = append(labels, r.Name)
				counts = append(counts, r.Count)
			}
			return map[string]any{
				"categories": labels,
				"series":     []map[string]any{{"name": "Products", "data": counts}},
			}
		})
}

// NewOrdersTrendChart is a line of orders placed per day over the last two weeks.
func NewOrdersTrendChart() *chart.ChartWidgetResolvable[*ctxWidget.Widget] {
	return chart.NewChartWidgetResolvable[*ctxWidget.Widget]("orders-trend").
		Label("Orders placed (14 days)").ChartType("line").
		ChartDataFn(func(ctx *ctxWidget.Widget) map[string]any {
			days := make([]string, 0, 14)
			counts := make([]int64, 0, 14)
			now := time.Now()
			for i := 13; i >= 0; i-- {
				day := now.AddDate(0, 0, -i)
				dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
				dayEnd := dayStart.AddDate(0, 0, 1)
				var count int64
				database.DB.WithContext(ctx.Request.Context()).Model(&database.Order{}).
					Where("created_at >= ? AND created_at < ?", dayStart, dayEnd).Count(&count)
				days = append(days, day.Format("Jan 2"))
				counts = append(counts, count)
			}
			return map[string]any{
				"categories": days,
				"series":     []map[string]any{{"name": "Orders", "data": counts}},
			}
		})
}

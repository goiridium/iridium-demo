package widgets

import (
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/widget/chart"
)

func NewUserChart() *chart.ChartWidgetResolvable[*ctxWidget.Widget] {
	return chart.NewChartWidgetResolvable[*ctxWidget.Widget]("monthly-activity").Label("Monthly Activity").ChartData(
		map[string]any{
			"series": []map[string]any{
				{
					"name": "Blog posts created",
					"data": []int{0, 10, 5, 2, 21, 32, 45, 74, 65, 45, 77, 89},
				},
			},
			"categories": []string{
				"Jan", "Feb", "Mar", "Apr", "May", "Jun",
				"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
			},
		}).ChartType("line")
}

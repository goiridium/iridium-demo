package widgets

import (
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/widget/chart"
)

func NewUserChart() *chart.ChartWidgetResolvable[*context.WidgetContext] {
	return chart.NewResolvableChartWidget[*context.WidgetContext]("whatever").SetData(
		map[string]any{
			"datasets": []map[string]any{
				{
					"label": "Blog posts created",
					"data":  []int{0, 10, 5, 2, 21, 32, 45, 74, 65, 45, 77, 89},
				},
			},
			"labels": []string{
				"Jan", "Feb", "Mar", "Apr", "May", "Jun",
				"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
			},
		}).SetType("line")
}

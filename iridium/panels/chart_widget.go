package panels

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/widget/chart"
)

func NewChart() *chart.ChartWidgetResolvable[*ctxWidget.Widget] {
	return chart.NewChartWidgetResolvable[*ctxWidget.Widget]("appointment-status").
		Label("Appointment Status").ChartType("bar").
		ChartDataFn(func(ctx *ctxWidget.Widget) map[string]any {
			statuses := []string{"scheduled", "completed", "cancelled"}
			counts := make([]int64, len(statuses))
			for i, status := range statuses {
				database.DB.WithContext(ctx.Request.Context()).Model(&database.Appointment{}).Where("status = ?", status).Count(&counts[i])
			}
			return map[string]any{"categories": []string{"Scheduled", "Completed", "Cancelled"}, "series": []map[string]any{{"name": "Appointments", "data": counts}}}
		})
}

package panels

import (
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/widget/chart"
)

func NewChart() *chart.ChartWidgetResolvable[*context.Widget] {
	return chart.NewResolvableChartWidget[*context.Widget]("joe").
		SetName("User Logins").
		SetType("line")
}

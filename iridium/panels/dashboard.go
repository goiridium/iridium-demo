package panels

import (
	"github.com/iridiumgo/iridium-demo/iridium/widgets"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/view/icon/icons"
)

func NewDashboard() IPanel.IPanelPage {
	testAction := actions.NewActionResolvable[*context.PanelPage]("hello").
		Label("View First Appointment").
		Callback(func(ctx *context.PanelPage) {
			ctx.HXRedirect("/appointments/1/view")
		}).
		Style(config.ButtonStyleDestructive).
		Icon(icons.Sigma)

	return panel.NewCustomPanelPage("Dashboard", "/{$}").
		Title("Dashboard").
		NavigationOrder(0).
		Description("This is the dashboard").
		NavigationGroup("Dashboard").
		NavigationIcon(icons.Anchor).
		HeaderActions(testAction).
		HeaderWidgets(
			widgets.NewStatWidget(),
			NewChart(),
		)

}

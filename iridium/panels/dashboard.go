package panels

import (
	"github.com/iridiumgo/iridium-demo/iridium/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewDashboard() page.IPanelPage {
	testAction := actions.NewActionResolvable[*context.PanelPageContext]("hello").
		Label("View First Appointment").
		Callback(func(ctx *context.PanelPageContext) {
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

package panels

import (
	"github.com/iridiumgo/iridium-demo/iridium/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewDashboard() panelPage.IPanelPage {
	testAction := page.NewHeaderActionResolvable[any]("first-appointment").
		Label("View First Appointment").
		Callback(func(ctx *ctxPanel.PanelPage) error {
			ctx.HXRedirect("/appointments/1/view")
			return nil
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

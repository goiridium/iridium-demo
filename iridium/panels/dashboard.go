package panels

import (
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-demo/iridium/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func NewDashboard() panelPage.IPanelPage {
	createAction := page.NewHeaderActionResolvable[any]("create-appointment").
		Label("Create Appointment").
		Callback(func(ctx *ctxPanel.PanelPage) error {
			ctx.HXRedirect("/appointments/create")
			return nil
		}).
		Icon(icons.Plus)

	return panel.NewCustomPanelPage("Dashboard", "/{$}").
		Title("Dashboard").
		NavigationOrder(0).
		Description("Explore a working Go application built with Iridium alpha 4.").
		NavigationGroup("Demo").
		NavigationIcon(icons.LayoutDashboard).
		HeaderActions(createAction).
		HeaderComponents(preview.Button("dashboard")).
		Content(demoGuide()).
		HeaderWidgets(
			widgets.NewStatWidget(),
			NewChart(),
		)
}

//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Aisle -source=./iridium/warehouse/layout.go

package warehouse

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/warehouse/bins"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/warehouse"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/routes"
)

// NewWarehouseNav is three levels deep: Warehouse, then a group for each
// hall, then a link for each aisle. Every link opens the same record page,
// whose route parameters choose the hall and the aisle.
func NewWarehouseNav() pages.IPanelNavGroup {
	aislePage := newAislePage()
	children := []pages.IPanelGroupChild{aislePage}
	warehouse.Mu.RLock()
	defer warehouse.Mu.RUnlock()
	for order, hall := range warehouse.Halls {
		links := make([]pages.IPanelGroupChild, 0, len(hall.Aisles))
		for _, aisle := range hall.Aisles {
			links = append(links,
				PanelNavLink(fmt.Sprintf("aisle-%d-%d", hall.ID, aisle.ID), fmt.Sprintf("/warehouse/halls/%d/aisles/%d", hall.ID, aisle.ID)).
					// The label follows renames saved from the aisle form.
					NavLabelFn(func(*ctxpanel.PanelPage) (string, error) { return aisleLabel(hall.ID, aisle.ID), nil }).
					NavOrder(int(aisle.ID)),
			)
		}
		children = append(children,
			PanelNavGroup(fmt.Sprintf("hall-%d", hall.ID)).
				NavLabel(hall.Name).
				NavOrder(order).
				NavigateToFirstChild().
				Children(links...),
		)
	}
	return PanelNavGroup("Warehouse").
		NavLabel("Warehouse").
		NavGroup("Operations").
		NavIcon(icons.MapPin).
		NavOrder(4).
		NavigateToFirstChild().
		Children(children...)
}

func aisleLabel(hallID int, aisleID uint) string {
	warehouse.Mu.RLock()
	defer warehouse.Mu.RUnlock()
	if h := warehouse.HallByID(hallID); h >= 0 {
		for _, a := range warehouse.Halls[h].Aisles {
			if a.ID == aisleID {
				if a.Closed {
					return a.Code + " · closed"
				}
				return a.Code + " · " + a.Name
			}
		}
	}
	return "Aisle"
}

func resolveDriver(ctx *ctxdriver.Resolve) (driver.IDriver[warehouse.Aisle], error) {
	hall, err := ctx.IntParam("hall", 1, 99)
	if err != nil {
		return nil, err
	}
	return warehouse.AisleDriver(hall)
}

func newAislePage() *pages.PanelFormRecordPage[warehouse.Aisle] {
	page := PanelFormRecordPage("aisle", aisleForm()).
		RecordParam("aisle").
		Route("/halls/{hall}/aisles/{aisle}").
		TabHidden().
		HeaderComponents(preview.Button("warehouse")).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[warehouse.Aisle]) (string, error) {
			hall, _ := ctx.IntParam("hall", 1, 99)
			return fmt.Sprintf("%s · Aisle %s", hallName(hall), ctx.Model.Code), nil
		}).
		DescriptionFn(func(ctx *ctxpanel.PanelPageRecord[warehouse.Aisle]) (string, error) {
			return "The layout is kept in memory, like a configuration file. Bins below show live stock.", nil
		}).
		FooterWidgets(bins.TableWidget("bins", bins.AisleBins()).
			Label("Bins")).
		ContentSize(enum.PageSize10Xl)

	// Previous and Next walk the hall's aisles by rewriting the route's aisle.
	// The page's URL is relative to the panel, so Redirect adds its prefix.
	step := func(offset int) func(ctx *ctxpanel.PanelPageRecord[warehouse.Aisle]) error {
		return func(ctx *ctxpanel.PanelPageRecord[warehouse.Aisle]) error {
			url, err := page.URL(ctx.Request, routes.Set("aisle", int(ctx.Model.ID)+offset))
			if err != nil {
				return err
			}
			ctx.Redirect(url)
			return nil
		}
	}
	hidden := func(offset int) func(ctx *ctxpanel.PanelPageRecord[warehouse.Aisle]) (bool, error) {
		return func(ctx *ctxpanel.PanelPageRecord[warehouse.Aisle]) (bool, error) {
			hall, _ := ctx.IntParam("hall", 1, 99)
			return ctx.Model == nil || !aisleExists(hall, int(ctx.Model.ID)+offset), nil
		}
	}
	previous := RecordAction("previous").
		DriverFn(resolveDriver).
		Label("Previous aisle").
		Ghost().
		Icon(icons.ArrowLeft).
		HiddenFn(hidden(-1)).
		Callback(step(-1))
	next := RecordAction("next").
		DriverFn(resolveDriver).
		Label("Next aisle").
		Ghost().
		Icon(icons.ArrowRight).
		HiddenFn(hidden(1)).
		Callback(step(1))
	page.HeaderActions(previous, next)
	return page
}

func hallName(id int) string {
	warehouse.Mu.RLock()
	defer warehouse.Mu.RUnlock()
	if h := warehouse.HallByID(id); h >= 0 {
		return warehouse.Halls[h].Name
	}
	return "Hall"
}

func aisleExists(hallID, aisleID int) bool {
	warehouse.Mu.RLock()
	defer warehouse.Mu.RUnlock()
	h := warehouse.HallByID(hallID)
	return h >= 0 && aisleID >= 1 && aisleID <= len(warehouse.Halls[h].Aisles)
}

func aisleForm() *AisleForm {
	return Form().
		DriverFn(resolveDriver).
		SubmitLabel("Save aisle").
		SchemaColumns(map[string]int{"xs": 1, "md": 3}).
		Schema(
			FormInput("Name").
				ColumnSpan(map[string]int{"xs": 1, "md": 2}).
				Required().
				MaxLength(60),
			FormInput("Code").
				ReadOnly().
				Description("Fixed by the racking."),
			FormSelect("Temperature").
				Required().
				Options([]collections.Pair[string, string]{{Key: "ambient", Value: "Ambient"}, {Key: "cool", Value: "Cool"}, {Key: "secure", Value: "Secure cage"}}),
			FormRange("PickPriority").
				Label("Pick priority").
				Min(1).
				Max(5).
				Step(1).
				Description("Pickers visit higher priorities first."),
			FormInput("BinCapacity").
				Label("Units per bin").
				Number().
				ModeNumeric().
				Required().
				MinValue(1).
				MaxValue(500),
			FormSwitch("Closed").
				Label("Closed for picking").
				Live().
				DescriptionFn(func(ctx *ctxform.Field[warehouse.Aisle]) (string, error) {
					if closed, _ := ctx.GetAs[bool]("Closed"); closed {
						return "⚠ Its products move to the hall's other aisles.", nil
					}
					return "Open: pickers use this aisle.", nil
				}),
			FormTextArea("Notes").
				ColumnSpanFull(),
		).
		Action(func(ctx *ctxform.FormSubmit[warehouse.Aisle]) error {
			aisle, err := ctx.Save()
			if err != nil {
				return err
			}
			notification.New("Aisle " + aisle.Code + " saved").
				Success().
				Send(ctx)
			database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "stock", fmt.Sprintf("Updated aisle %s (%s)", aisle.Code, aisle.Name), "")
			// The navigation shows aisle names and the bins move when an aisle closes.
			ctx.RefreshNavigation()
			ctx.Trigger("refresh-table", nil)
			return nil
		})
}

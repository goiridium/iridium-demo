//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Station -source=./iridium/floor/floor.go

package fulfilment

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/floor"
	"github.com/goiridium/iridium-demo/iridium/notify"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/resources/orders"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

// NewFloorPage shows the packing benches as they work. The table is Live: the
// floor pushes a refresh over SSE each time it moves, so nothing polls.
func NewFloorPage() pages.IPanelPage {
	return PanelTablePage("floor", BenchTable()).
		Title("Fulfilment floor").
		NavLabel("Fulfilment floor").
		Description("Six benches pick, pack and ship orders in processing. The tables update live.").
		NavGroup("Operations").
		NavIcon(icons.Warehouse).
		NavOrder(2).
		HeaderComponents(preview.Button("floor")).
		HeaderActions(
			Action("release").
				Label("Release next order").
				Icon(icons.PackageOpen).
				Callback(func(ctx *ctxpanel.PanelPage) error {
					var order database.Order
					if err := database.DB.WithContext(ctx.Request.Context()).
						Where("status = ?", "pending").
						Order("priority DESC, created_at ASC").
						First(&order).Error; err != nil {
						notification.New("No pending orders").
							Description("New web orders arrive every minute or so.").
							Info().
							Send(ctx)
						return nil
					}
					if err := database.DB.WithContext(ctx.Request.Context()).
						Model(&order).
						Update("status", "processing").Error; err != nil {
						return err
					}
					if id, ok := database.UserID(ctx); ok {
						notify.Watch(order.ID, id)
					}
					database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "order", "Released "+order.OrderNumber+" to the floor", fmt.Sprintf("/admin/orders/%d/view", order.ID))
					notify.OrdersChanged(ctx.Request.Context())
					notification.New(order.OrderNumber + " released to the floor").
						Description("You'll be notified when it ships.").
						Info().
						Send(ctx)
					return nil
				}),
			Action("pause").
				Icon(icons.Pause).
				Outline().
				LabelFn(func(*ctxpanel.PanelPage) (string, error) {
					if floor.Default.Paused() {
						return "Resume floor", nil
					}
					return "Pause floor", nil
				}).
				Callback(func(ctx *ctxpanel.PanelPage) error {
					paused := !floor.Default.Paused()
					floor.Default.SetPaused(ctx.Request.Context(), paused)
					state := "resumed"
					if paused {
						state = "paused"
					}
					notification.New("The floor is " + state).
						Info().
						Send(ctx)
					ctx.Reload()
					return nil
				}),
		).
		FooterWidgets(
			orders.TableWidget("queue", orders.FloorQueueTable(floor.Default.BenchFor)).
				Label("In processing"),
		).
		ContentSize(enum.PageSize12Xl)
}

// BenchTable reads the benches from memory through a slice driver.
func BenchTable() *StationTable {
	return Table().
		ID(floor.FEID).
		Live().
		DriverFn(func(*ctxdriver.TableResolve) (driver.IDriver[floor.Station], error) {
			stations := floor.Default.Snapshot()
			return slicedriver.New(&stations, &sync.RWMutex{}), nil
		}).
		PerPage(10).
		TitleIcon(icons.Warehouse).
		Title("Packing benches").
		TitleDescription("Priority orders are highlighted and move faster. Expedite a bench to rush its order.").
		RowBackgroundColorFn(func(ctx *ctxtable.TableRowAction[floor.Station]) (string, error) {
			if ctx.Model.Priority {
				return "color-mix(in oklab, #f59e0b 12%, transparent)", nil
			}
			return "", nil
		}).
		ClickURLFn(func(ctx *ctxdriver.TableRow[floor.Station]) (string, error) {
			if ctx.Model.OrderID == 0 {
				return "", nil
			}
			return fmt.Sprintf("/admin/orders/%d/view", ctx.Model.OrderID), nil
		}).
		Columns(
			TextColumn("Bench"),
			TextColumn("Picker"),
			TextColumn("Order").
				StateFn(func(v string, ctx *ctxdriver.TableCell[floor.Station]) (string, error) {
					if v == "" {
						return "—", nil
					}
					if ctx.Model.Priority {
						return v + " · priority", nil
					}
					return v, nil
				}),
			TextColumn("Customer"),
			TextColumn("Items").
				Label("Units"),
			BadgeColumn("Stage").
				CustomColorFn(func(ctx *ctxdriver.TableCell[floor.Station]) (string, error) {
					return map[string]string{floor.Idle: "#94a3b8", floor.Picking: "#2563eb", floor.Packing: "#7c3aed", floor.Labelling: "#0d9488"}[ctx.Model.Stage], nil
				}),
			CustomColumn("Progress").
				ComponentFn(func(ctx *ctxdriver.TableCell[floor.Station]) (templ.Component, error) {
					return progressBar(ctx.Model.Progress, ctx.Model.OrderID != 0), nil
				}),
			TextColumn("Since").
				Label("On bench").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[floor.Station]) (string, error) {
					if ctx.Model.OrderID == 0 {
						return "—", nil
					}
					return time.Since(ctx.Model.Since).Round(time.Second).String(), nil
				}),
		).
		RowActions(
			RowAction("expedite").
				Label("").
				Tooltip("Expedite: the bench finishes its current stage on the next step.").
				Ghost().
				Icon(icons.Zap).
				Attributes(templ.Attributes{"aria-label": "Expedite"}).
				HiddenFn(func(ctx *ctxtable.TableRowAction[floor.Station]) (bool, error) { return ctx.Model.OrderID == 0, nil }).
				Callback(func(ctx *ctxtable.TableRowAction[floor.Station]) error {
					floor.Default.Expedite(ctx.Model.ID)
					notification.New(ctx.Model.Bench + " is rushing " + ctx.Model.Order).
						Info().
						Send(ctx)
					return nil
				}),
		)
}

func progressBar(progress int, active bool) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if !active {
			_, err := io.WriteString(w, `<span class="demo-progress demo-progress-idle" aria-label="Idle"><span></span></span>`)
			return err
		}
		_, err := fmt.Fprintf(w, `<span class="demo-progress" role="progressbar" aria-valuenow="%d" aria-valuemin="0" aria-valuemax="100"><span style="width:%d%%"></span></span><span class="demo-progress-label">%d%%</span>`, progress, progress, progress)
		return err
	})
}

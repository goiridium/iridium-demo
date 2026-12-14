//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Bin -source=./iridium/warehouse/layout.go

package bins

import (
	"context"
	"fmt"
	"io"
	"sync"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/notify"
	"github.com/goiridium/iridium-demo/iridium/warehouse"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	badgeConfig "github.com/goiridium/iridium/core/table/column/columns/config"
)

// AisleBins lists the bins of the aisle in the route. It reads current stock
// and is Live, so receiving or restocking refreshes it in every open tab.
func AisleBins() *BinTable {
	return Table().
		ID(notify.StockFEID+"-bins").
		Live().
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[warehouse.Bin], error) {
			hall, err := ctx.IntParam("hall", 1, 99)
			if err != nil {
				return nil, err
			}
			aisle, err := ctx.IntParam("aisle", 1, 99)
			if err != nil {
				return nil, err
			}
			bins := warehouse.Bins(ctx.Request.Context(), hall, uint(aisle))
			return slicedriver.New(&bins, &sync.RWMutex{}), nil
		}).
		PerPage(10, 25).
		EmptyMessage("This aisle holds no stock. A closed aisle's products move to the hall's other aisles.").
		ClickURLFn(func(ctx *ctxdriver.TableRow[warehouse.Bin]) (string, error) {
			return fmt.Sprintf("/admin/products/%d/view", ctx.Model.ProductID), nil
		}).
		Columns(
			TextColumn("Code").
				Label("Bin").
				Sortable(),
			TextColumn("SKU").
				Searchable().
				Sortable(),
			TextColumn("Product").
				Searchable().
				Sortable(),
			CustomColumn("Units").
				Label("Fill").
				Sortable().
				ComponentFn(func(ctx *ctxdriver.TableCell[warehouse.Bin]) (templ.Component, error) {
					return fill(ctx.Model.Units, ctx.Model.Capacity), nil
				}),
			BadgeColumn("Capacity").
				Label("State").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[warehouse.Bin]) (string, error) {
					switch {
					case ctx.Model.Units < database.LowStockThreshold:
						return "Reorder", nil
					case ctx.Model.Units > ctx.Model.Capacity:
						return "Overflowing", nil
					default:
						return "OK", nil
					}
				}).
				VariantFn(func(ctx *ctxdriver.TableCell[warehouse.Bin]) (badgeConfig.BadgeVariant, error) {
					if ctx.Model.Units < database.LowStockThreshold || ctx.Model.Units > ctx.Model.Capacity {
						return badgeConfig.BadgeDestructive, nil
					}
					return badgeConfig.BadgeSecondary, nil
				}),
		)
}

func fill(units, capacity int) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		pct := 0
		if capacity > 0 {
			pct = min(100, units*100/capacity)
		}
		_, err := fmt.Fprintf(w, `<span class="demo-progress" role="progressbar" aria-valuenow="%d" aria-valuemin="0" aria-valuemax="100"><span style="width:%d%%"></span></span><span class="demo-progress-label">%d of %d</span>`, pct, pct, units, capacity)
		return err
	})
}

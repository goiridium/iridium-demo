package suppliers

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	gallery "github.com/goiridium/iridium-widget-gallery"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/display"
)

// SupplierDetails is the supplier page: display fields for the profile and
// a key-value display of the trading terms the edit page's key-value field
// keeps.
func SupplierDetails() *SupplierForm {
	return Form(gormdriver.New[database.Supplier](database.DB)).
		SchemaColumns(map[string]int{"xs": 1, "lg": 2}).
		Schema(
			FormCard("profile").
				Label("Supplier").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					DisplayText("Email").
						Label("Orders email").
						Copyable().
						URLFn(func(value string, _ *ctxform.Field[database.Supplier]) (string, error) { return "mailto:" + value, nil }),
					DisplayText("Country"),
					DisplayBadge("LeadTimeDays").
						Label("Lead time").
						FormatFn(func(value string, _ *ctxform.Field[database.Supplier]) (string, error) { return value + " days", nil }).
						IconFn(func(_ string, ctx *ctxform.Field[database.Supplier]) (*icon.Icon, error) {
							if supplierOf(ctx).LeadTimeDays > 21 {
								return icons.Hourglass, nil
							}
							return icons.Clock, nil
						}).
						VariantFn(func(_ string, ctx *ctxform.Field[database.Supplier]) (display.BadgeVariant, error) {
							if supplierOf(ctx).LeadTimeDays > 21 {
								return display.BadgeDestructive, nil
							}
							return display.BadgeSecondary, nil
						}),
					DisplayText("Rating").
						FormatFn(func(_ string, ctx *ctxform.Field[database.Supplier]) (string, error) {
							r := max(0, min(supplierOf(ctx).Rating, 5))
							return strings.Repeat("★", r) + strings.Repeat("☆", 5-r), nil
						}).
						Attributes(templ.Attributes{"class": "demo-stars-text"}),
					DisplayIcon("Preferred").
						Label("Preferred supplier"),
					DisplayColor("Color").
						Label("Label colour"),
					DisplayText("Notes").
						ColumnSpanFull().
						Placeholder("No notes."),
				),
			FormCard("terms").
				Label("Trading terms").
				Schema(
					DisplayKeyValue("Terms").
						Label("").
						KeyLabel("Term").
						ValueLabel("Agreed").
						Placeholder("No terms recorded. Add them on the edit page."),
				),
		)
}

func supplierOf(ctx *ctxform.Field[database.Supplier]) database.Supplier {
	if s, err := ctx.Record(); err == nil && s != nil {
		return *s
	}
	return database.Supplier{}
}

// SupplierMetrics are KPI tiles from the widget gallery: what this supplier
// provides and what has been received from it, with a sparkline of each
// delivery's value.
func SupplierMetrics() *gallery.Metrics {
	return gallery.NewMetrics("supplier-kpis").
		MetricsFn(func(ctx gallery.Ctx) []gallery.Metric {
			id, err := strconv.ParseUint(ctx.Request.PathValue("supplier"), 10, 64)
			if err != nil {
				return nil
			}
			db := database.DB.WithContext(ctx.Request.Context())
			var products int64
			db.Table("supplier_products").
				Where("supplier_id = ?", id).
				Count(&products)
			var deliveries []database.Delivery
			db.Where("supplier_id = ?", id).
				Order("created_at ASC").
				Find(&deliveries)
			var units int
			var value float64
			trend := make([]float64, 0, len(deliveries))
			for _, d := range deliveries {
				units += d.Units
				value += d.Value
				trend = append(trend, d.Value)
			}
			return []gallery.Metric{
				gallery.NewMetric("Products supplied", fmt.Sprint(products)).
					WithIcon(icons.Package),
				gallery.NewMetric("Deliveries", fmt.Sprint(len(deliveries))).
					WithIcon(icons.Truck),
				gallery.NewMetric("Units received", gallery.FormatNumber(float64(units), 0)).
					WithIcon(icons.Boxes),
				gallery.NewMetric("Value received", "$"+gallery.FormatNumber(value, 2)).
					WithIcon(icons.Banknote).
					WithTrend(trend...),
			}
		}).
		SpanFull()
}

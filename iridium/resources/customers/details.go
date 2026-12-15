package customers

import (
	"fmt"
	"strconv"
	"time"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/resources/orders"
	"github.com/goiridium/iridium-demo/uploads"
	"github.com/goiridium/iridium-icons/icon/icons"
	gallery "github.com/goiridium/iridium-widget-gallery"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
)

// CustomerDetails is the customer page, built from display fields: a round
// avatar, links that open the mail and phone apps, a coloured tier badge and
// a date, laid out in cards like any form.
func CustomerDetails() *CustomerForm {
	return Form(gormdriver.New[database.Customer](database.DB)).
		SchemaColumns(map[string]int{"xs": 1, "lg": 3}).
		Schema(
			FormCard("profile").
				Label("Profile").
				ColumnSpan(map[string]int{"xs": 1, "lg": 2}).
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					DisplayText("Email").
						Copyable().
						URLFn(func(value string, _ *ctxform.Field[database.Customer]) (string, error) { return "mailto:" + value, nil }),
					DisplayText("Phone").
						Placeholder("No phone number").
						URLFn(func(value string, _ *ctxform.Field[database.Customer]) (string, error) { return "tel:" + value, nil }),
					DisplayText("Company").
						Placeholder("Personal account"),
					DisplayBadge("Tier").
						Label("Loyalty tier").
						FormatFn(func(value string, _ *ctxform.Field[database.Customer]) (string, error) {
							return map[string]string{"bronze": "Bronze", "silver": "Silver", "gold": "Gold"}[value], nil
						}).
						ColorFn(func(value string, _ *ctxform.Field[database.Customer]) (string, error) {
							return orders.TierColours[value], nil
						}).
						Icon(icons.Award),
					DisplayText("CreatedAt").
						Label("Customer since").
						Date(),
					DisplayText("Notes").
						ColumnSpanFull().
						Placeholder("No notes."),
				),
			FormCard("avatar").
				Label("Avatar").
				Schema(
					DisplayImage("AvatarURL").
						Label("").
						Size("xl").
						Circular().
						StateFn(func(ctx *ctxform.Field[database.Customer]) (string, error) {
							c := customerOf(ctx)
							return uploads.Image("customers", c.AvatarURL, c.Artwork), nil
						}).
						AltFn(func(_ string, ctx *ctxform.Field[database.Customer]) (string, error) {
							return customerOf(ctx).Name, nil
						}),
				),
		)
}

func customerOf(ctx *ctxform.Field[database.Customer]) database.Customer {
	if c, err := ctx.Record(); err == nil && c != nil {
		return *c
	}
	return database.Customer{}
}

// CustomerMetrics are KPI tiles from the widget gallery for the customer in
// the route: what they have spent, how often they order and when they last
// did, with a sparkline of their order values.
func CustomerMetrics() *gallery.Metrics {
	return gallery.NewMetrics("customer-kpis").
		MetricsFn(func(ctx gallery.Ctx) []gallery.Metric {
			id, err := strconv.ParseUint(ctx.Request.PathValue("customer"), 10, 64)
			if err != nil {
				return nil
			}
			var placed []database.Order
			database.DB.WithContext(ctx.Request.Context()).
				Where("customer_id = ? AND status <> ?", id, "cancelled").
				Order("created_at ASC").
				Find(&placed)
			var spent float64
			trend := make([]float64, 0, len(placed))
			for _, o := range placed {
				spent += o.Total
				trend = append(trend, o.Total)
			}
			average, last := 0.0, "No orders yet"
			if n := len(placed); n > 0 {
				average = spent / float64(n)
				switch days := int(time.Since(placed[n-1].CreatedAt).Hours() / 24); days {
				case 0:
					last = "Today"
				case 1:
					last = "Yesterday"
				default:
					last = fmt.Sprintf("%d days ago", days)
				}
			}
			lastMetric := gallery.NewMetric("Last order", last).
				WithIcon(icons.CalendarClock)
			if n := len(placed); n > 0 {
				lastMetric = lastMetric.WithLink(fmt.Sprintf("/admin/orders/%d/view", placed[n-1].ID))
			}
			return []gallery.Metric{
				gallery.NewMetric("Lifetime spend", "$"+gallery.FormatNumber(spent, 2)).
					WithIcon(icons.Wallet).
					WithTrend(cumulative(trend)...),
				gallery.NewMetric("Orders", gallery.FormatNumber(float64(len(placed)), 0)).
					WithIcon(icons.ShoppingBag),
				gallery.NewMetric("Average order", "$"+gallery.FormatNumber(average, 2)).
					WithIcon(icons.Receipt).
					WithTrend(trend...),
				lastMetric,
			}
		}).
		SpanFull()
}

func cumulative(values []float64) []float64 {
	out := make([]float64, len(values))
	var sum float64
	for i, v := range values {
		sum += v
		out[i] = sum
	}
	return out
}

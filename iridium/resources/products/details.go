package products

import (
	"fmt"

	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/uploads"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
)

// ProductDetails is the product page: a form of display fields, so each
// value reads as what it is (money, a status badge, a colour swatch, a
// picture, a table of specifications) instead of a disabled input. It sits
// in cards like any form, and nothing on it can be saved.
func ProductDetails() *ProductForm {
	return Form(gormdriver.New[database.Product]()).
		SchemaColumns(map[string]int{"xs": 1, "lg": 3}).
		Schema(
			FormCard("product").
				Label("Product").
				Description("The catalogue entry a customer sees.").
				ColumnSpan(map[string]int{"xs": 1, "lg": 2}).
				SchemaColumns(map[string]int{"xs": 1, "sm": 2, "xl": 3}).
				Schema(
					DisplayText("Name").
						ColumnSpanFull(),
					DisplayText("SKU").
						Copyable().
						Tooltip("Click to copy"),
					// A dotted name shows the related category and loads it.
					DisplayBadge("Category.Name").
						Label("Category").
						ColorFn(func(_ string, ctx *ctxForm.Field[database.Product]) string {
							return productOf(ctx).Category.Color
						}).
						Placeholder("Uncategorised"),
					DisplayBadge("Status").
						FormatFn(func(value string, _ *ctxForm.Field[database.Product]) string {
							return map[string]string{"active": "Active", "archived": "Archived"}[value]
						}).
						IconFn(func(value string, _ *ctxForm.Field[database.Product]) *icon.Icon {
							if value == "archived" {
								return icons.Archive
							}
							return icons.CircleCheck
						}).
						VariantFn(func(value string, _ *ctxForm.Field[database.Product]) display.BadgeVariant {
							if value == "archived" {
								return display.BadgeOutline
							}
							return display.BadgePrimary
						}),
					DisplayIcon("Featured").
						Label("Featured").
						Tooltip("Featured products are highlighted across the storefront."),
					DisplayColor("Color").
						Label("Accent colour").
						Copyable(),
					DisplayText("CreatedAt").
						Label("In the catalogue since").
						Date(),
					DisplayText("Description").
						ColumnSpanFull().
						Placeholder("No description yet."),
				),
			FormCard("picture").
				Label("Picture").
				Schema(
					// State shows a computed value: the uploaded photo, or the
					// bundled artwork until one is uploaded.
					DisplayImage("ImageURL").
						Label("").
						Size("xl").
						StateFn(func(ctx *ctxForm.Field[database.Product]) string {
							p := productOf(ctx)
							return uploads.Image("products", p.ImageURL, p.Artwork)
						}).
						AltFn(func(_ string, ctx *ctxForm.Field[database.Product]) string {
							return productOf(ctx).Name
						}),
				),
			FormCard("pricing").
				Label("Pricing & stock").
				ColumnSpanFull().
				SchemaColumns(map[string]int{"xs": 1, "sm": 2, "lg": 3, "xl": 6}).
				Schema(
					DisplayText("Price").
						Money("CAD"),
					DisplayBadge("DiscountPct").
						Label("Offer").
						FormatFn(func(value string, ctx *ctxForm.Field[database.Product]) string {
							if productOf(ctx).DiscountPct == 0 {
								return "Full price"
							}
							return value + "% off"
						}).
						VariantFn(func(_ string, ctx *ctxForm.Field[database.Product]) display.BadgeVariant {
							if productOf(ctx).DiscountPct == 0 {
								return display.BadgeOutline
							}
							return display.BadgeSecondary
						}),
					DisplayText("SalePrice").
						Label("Sells for").
						Money("CAD").
						StateFn(func(ctx *ctxForm.Field[database.Product]) string {
							return fmt.Sprint(productOf(ctx).
								SalePrice())
						}),
					DisplayText("Cost").
						Label("Unit cost").
						Money("CAD").
						Tooltip("Set by the last delivery received."),
					DisplayBadge("Margin").
						StateFn(func(ctx *ctxForm.Field[database.Product]) string {
							p := productOf(ctx)
							if p.Cost == 0 {
								return ""
							}
							return fmt.Sprintf("%.0f%%", p.MarginPct())
						}).
						Placeholder("Add a cost").
						VariantFn(func(_ string, ctx *ctxForm.Field[database.Product]) display.BadgeVariant {
							if productOf(ctx).
								MarginPct() < 20 {
								return display.BadgeDestructive
							}
							return display.BadgeSecondary
						}).
						IconFn(func(_ string, ctx *ctxForm.Field[database.Product]) *icon.Icon {
							if productOf(ctx).
								MarginPct() < 20 {
								return icons.TrendingDown
							}
							return icons.TrendingUp
						}),
					DisplayBadge("Stock").
						FormatFn(func(value string, ctx *ctxForm.Field[database.Product]) string {
							stock := productOf(ctx).Stock
							switch {
							case stock == 0:
								return "Out of stock"
							case stock < database.LowStockThreshold:
								return fmt.Sprintf("%d · reorder", stock)
							}
							return value + " on hand"
						}).
						VariantFn(func(_ string, ctx *ctxForm.Field[database.Product]) display.BadgeVariant {
							if productOf(ctx).Stock < database.LowStockThreshold {
								return display.BadgeDestructive
							}
							return display.BadgeOutline
						}),
				),
			FormCard("specs").
				Label("Specifications").
				Description("A key-value field on the edit page; a key-value display here.").
				ColumnSpanFull().
				Schema(
					DisplayKeyValue("Specs").
						Label("").
						KeyLabel("Specification").
						ValueLabel("Detail").
						Placeholder("No specifications yet. Add them on the edit page."),
				),
		)
}

// productOf is the record the page shows. Display fields render from the
// saved record, so its other values are at hand for formatting.
func productOf(ctx *ctxForm.Field[database.Product]) database.Product {
	if p, err := ctx.Record(); err == nil && p != nil {
		return *p
	}
	return database.Product{}
}

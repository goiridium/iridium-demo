package products

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/uploads"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/display"
)

// ProductDetails is the product page: a form of display fields, so each
// value reads as what it is (money, a status badge, a colour swatch, a
// picture, a table of specifications) instead of a disabled input. It sits
// in cards like any form, and nothing on it can be saved.
func ProductDetails() *ProductForm {
	return Form(gormdriver.New[database.Product](database.DB)).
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
						ColorFn(func(_ string, ctx *ctxform.Field[database.Product]) (string, error) {
							return productOf(ctx).Category.Color, nil
						}).
						Placeholder("Uncategorised"),
					DisplayBadge("Status").
						FormatFn(func(value string, _ *ctxform.Field[database.Product]) (string, error) {
							return map[string]string{"active": "Active", "archived": "Archived"}[value], nil
						}).
						IconFn(func(value string, _ *ctxform.Field[database.Product]) (*icon.Icon, error) {
							if value == "archived" {
								return icons.Archive, nil
							}
							return icons.CircleCheck, nil
						}).
						VariantFn(func(value string, _ *ctxform.Field[database.Product]) (display.BadgeVariant, error) {
							if value == "archived" {
								return display.BadgeOutline, nil
							}
							return display.BadgePrimary, nil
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
						StateFn(func(ctx *ctxform.Field[database.Product]) (string, error) {
							p := productOf(ctx)
							return uploads.Image("products", p.ImageURL, p.Artwork), nil
						}).
						AltFn(func(_ string, ctx *ctxform.Field[database.Product]) (string, error) {
							return productOf(ctx).Name, nil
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
						FormatFn(func(value string, ctx *ctxform.Field[database.Product]) (string, error) {
							if productOf(ctx).DiscountPct == 0 {
								return "Full price", nil
							}
							return value + "% off", nil
						}).
						VariantFn(func(_ string, ctx *ctxform.Field[database.Product]) (display.BadgeVariant, error) {
							if productOf(ctx).DiscountPct == 0 {
								return display.BadgeOutline, nil
							}
							return display.BadgeSecondary, nil
						}),
					DisplayText("SalePrice").
						Label("Sells for").
						Money("CAD").
						StateFn(func(ctx *ctxform.Field[database.Product]) (string, error) {
							return fmt.Sprint(productOf(ctx).
								SalePrice()), nil
						}),
					DisplayText("Cost").
						Label("Unit cost").
						Money("CAD").
						Tooltip("Set by the last delivery received."),
					DisplayBadge("Margin").
						StateFn(func(ctx *ctxform.Field[database.Product]) (string, error) {
							p := productOf(ctx)
							if p.Cost == 0 {
								return "", nil
							}
							return fmt.Sprintf("%.0f%%", p.MarginPct()), nil
						}).
						Placeholder("Add a cost").
						VariantFn(func(_ string, ctx *ctxform.Field[database.Product]) (display.BadgeVariant, error) {
							if productOf(ctx).
								MarginPct() < 20 {
								return display.BadgeDestructive, nil
							}
							return display.BadgeSecondary, nil
						}).
						IconFn(func(_ string, ctx *ctxform.Field[database.Product]) (*icon.Icon, error) {
							if productOf(ctx).
								MarginPct() < 20 {
								return icons.TrendingDown, nil
							}
							return icons.TrendingUp, nil
						}),
					DisplayBadge("Stock").
						FormatFn(func(value string, ctx *ctxform.Field[database.Product]) (string, error) {
							stock := productOf(ctx).Stock
							switch {
							case stock == 0:
								return "Out of stock", nil
							case stock < database.LowStockThreshold:
								return fmt.Sprintf("%d · reorder", stock), nil
							}
							return value + " on hand", nil
						}).
						VariantFn(func(_ string, ctx *ctxform.Field[database.Product]) (display.BadgeVariant, error) {
							if productOf(ctx).Stock < database.LowStockThreshold {
								return display.BadgeDestructive, nil
							}
							return display.BadgeOutline, nil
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
func productOf(ctx *ctxform.Field[database.Product]) database.Product {
	if p, err := ctx.Record(); err == nil && p != nil {
		return *p
	}
	return database.Product{}
}

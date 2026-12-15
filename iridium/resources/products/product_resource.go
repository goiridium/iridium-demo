//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Product -source=./database/database.go

package products

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/notify"
	"github.com/goiridium/iridium-demo/iridium/widgets"
	"github.com/goiridium/iridium-demo/uploads"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	buttonConfig "github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/rules"
	badgeConfig "github.com/goiridium/iridium/core/table/column/columns/config"
	"gorm.io/gorm"
)

func GetProductResource() ProductResource {
	r := Resource("Products").
		NavIcon(icons.Package).
		NavGroup("Store").
		NavOrder(2)
	r.Pages(
		NewListPage(),
		NewViewPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func GetProductTable() *ProductTable {
	tableDriver := gormdriver.New[database.Product](database.DB).
		WithFilter("price_greater_than", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			return query.Where("price > ?", filter.Get())
		}).
		WithFilter("low_stock", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if filter.Get() != "true" {
				return query
			}
			return query.Where("stock < ?", database.LowStockThreshold)
		}).
		WithFilter("featured", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if filter.Get() != "true" {
				return query
			}
			return query.Where("featured = ?", true)
		}).
		WithFilter("category_id", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if filter.Get() == "" {
				return query
			}
			return query.Where("category_id = ?", filter.Get())
		}).
		WithFilter("status", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			switch filter.Get() {
			case "active", "archived":
				return query.Where("status = ?", filter.Get())
			default:
				return query
			}
		})
	return Table(tableDriver).
		PerPage(10, 25, 50).
		ActiveSortingLabels().
		// A row click opens the full form in a modal over the table; View opens
		// the product's page, which links to the full edit page.
		ClickModalTitle("Edit product").
		ClickModalXL().
		ClickModalForm(productModalForm("updated")).
		Columns(
			ImageColumn("ImageURL").
				Label("Photo").
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Product]) (string, error) {
					return uploads.Image("products", value, ctx.Model.Artwork), nil
				}),
			TextColumn("SKU").
				Searchable().
				Sortable().
				Toggleable(),
			TextColumn("Name").
				Searchable().
				Sortable().
				Resizable(),
			BadgeColumn("DiscountPct").
				Label("Offer").
				Variant(badgeConfig.BadgeSecondary).
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Product]) (string, error) {
					if ctx.Model.DiscountPct == 0 {
						return "—", nil
					}
					return fmt.Sprintf("%.0f%% off", ctx.Model.DiscountPct), nil
				}),
			SelectColumn("Status").
				Label("Status").
				Options([]collections.Pair[string, string]{
					{Key: "active", Value: "Active"},
					{Key: "archived", Value: "Archived"},
				}).
				Required().
				AuthorizeUsing(func(ctx *ctxtable.InlineEdit[database.Product]) bool {
					_, ok := ctx.User()
					return ok
				}).
				UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[database.Product]) error {
					ctx.Model.Status = state
					_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
					return err
				}),
			stockBadge(),
			TextColumn("Price").
				Label("Price (CAD)").
				Sortable().
				Toggleable().
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Product]) (string, error) {
					return fmt.Sprintf("$%.2f", ctx.Model.Price), nil
				}),
			BadgeColumn("Cost").
				Label("Margin").
				Toggleable().
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Product]) (string, error) {
					if ctx.Model.Cost == 0 {
						return "—", nil
					}
					return fmt.Sprintf("%.0f%%", ctx.Model.MarginPct()), nil
				}).
				VariantFn(func(ctx *ctxdriver.TableCell[database.Product]) (badgeConfig.BadgeVariant, error) {
					if ctx.Model.Cost > 0 && ctx.Model.MarginPct() < 20 {
						return badgeConfig.BadgeDestructive, nil
					}
					return badgeConfig.BadgeSecondary, nil
				}).
				CellTooltipFn(func(ctx *ctxdriver.TableCell[database.Product]) (string, error) {
					return fmt.Sprintf("Sells for $%.2f, costs $%.2f", ctx.Model.SalePrice(), ctx.Model.Cost), nil
				}),
			IconColumn("Featured").
				Label("").
				IconFn(func(ctx *ctxdriver.TableCell[database.Product]) (*icon.Icon, error) {
					if ctx.Model.Featured {
						return icons.Star, nil
					}
					return nil, nil
				}).
				CellTooltipFn(func(ctx *ctxdriver.TableCell[database.Product]) (string, error) {
					if ctx.Model.Featured {
						return "Featured", nil
					}
					return "", nil
				}),
			CustomColumn("Category").
				Label("Category").
				Toggleable().
				ComponentFn(func(ctx *ctxdriver.TableCell[database.Product]) (templ.Component, error) {
					return categoryChip(ctx.Request.Context(), ctx.Model.CategoryID), nil
				}),
		).
		Filters(
			TabFilter("status").
				AboveTable().
				Tabs([]collections.Pair[string, string]{
					{Key: "active", Value: "Active"},
					{Key: "archived", Value: "Archived"},
				}),
			SelectFilter("category_id").
				Label("Category").
				Searchable().
				OptionsFn(func(ctx *ctxdriver.Column) ([]collections.Pair[string, string], error) {
					return database.CategoryPairs(ctx.Request.Context()), nil
				}),
			SwitchFilter("featured").
				Label("Featured"),
			SwitchFilter("low_stock").
				Label("Low stock (under 25)").
				Pinned().
				Inline(),
			TextFilter("price_greater_than").
				Label("Price above (CAD)").
				Inline(),
		).
		RowActions(
			RowAction("quick-edit").
				Label("").
				Tooltip("Quick edit").
				Ghost().
				Attributes(templ.Attributes{"aria-label": "Quick edit"}).
				Icon(icons.SlidersHorizontal).
				ModalTitle("Quick edit product").
				ModalMD().
				ModalForm(QuickProductForm()),
			RowAction("restock").
				Label("").
				Tooltip("Restock 10").
				Ghost().
				Attributes(templ.Attributes{"aria-label": "Restock 10"}).
				Icon(icons.Plus).
				Callback(func(ctx *ctxtable.TableRowAction[database.Product]) error {
					ctx.Model.Stock += 10
					if _, err := gormdriver.New[database.Product](database.DB).
						Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.Trigger("refresh-table", nil)
					notify.StockChanged(ctx.Request.Context())
					notification.New("Restocked " + ctx.Model.Name).
						Description(fmt.Sprintf("Added 10 units. Stock is now %d.", ctx.Model.Stock)).
						Type(notification.Success).
						Send(ctx)
					return nil
				}),
			RowAction("feature").
				Label("").
				Tooltip("Toggle featured").
				Ghost().
				Attributes(templ.Attributes{"aria-label": "Toggle featured"}).
				Icon(icons.Star).
				Callback(func(ctx *ctxtable.TableRowAction[database.Product]) error {
					ctx.Model.Featured = !ctx.Model.Featured
					if _, err := gormdriver.New[database.Product](database.DB).
						Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.Trigger("refresh-table", nil)
					state := "unfeatured"
					if ctx.Model.Featured {
						state = "featured"
					}
					notification.New(ctx.Model.Name + " is now " + state).
						Type(notification.Info).
						Send(ctx)
					return nil
				}),
			RowAction("view").
				Label("").
				Tooltip("View").
				Ghost().
				Attributes(templ.Attributes{"aria-label": "View"}).
				Icon(icons.Eye).
				Callback(func(ctx *ctxtable.TableRowAction[database.Product]) error {
					ctx.Redirect(fmt.Sprintf("/products/%d/view", ctx.Model.ID))
					return nil
				}),
		).
		BulkActions(
			BulkAction("inventory-value").
				Label("Selected inventory value").
				Icon(icons.DollarSign).
				Style(buttonConfig.ButtonStyleOutline).
				Callback(func(ctx *ctxtable.TableBulkAction[database.Product]) error {
					var value float64
					for _, model := range ctx.Models {
						value += model.Price * float64(model.Stock)
					}
					notification.New(fmt.Sprintf("$%.2f CAD in selected inventory", value)).
						Description(fmt.Sprintf("Stock value across %d selected products.", len(ctx.Models))).
						Type(notification.Info).
						Send(ctx)
					return nil
				}),
			BulkAction("archive").
				Label("Archive selected").
				Icon(icons.Archive).
				Authorize(auth.AllowWhen(func(ctx *ctxtable.TableBulkAction[database.Product]) bool { return database.IsAdminContext(ctx) })).
				RequiresConfirmation().
				ConfirmationTitle("Archive selected products?").
				ConfirmationMessage("These products can be restored using the status column.").
				Style(buttonConfig.ButtonStyleOutline).
				HiddenFn(func(ctx *ctxtable.Table[database.Product]) (bool, error) {
					return !database.IsAdminContext(ctx), nil
				}).
				Callback(func(ctx *ctxtable.TableBulkAction[database.Product]) error {
					var count int
					for _, model := range ctx.Models {
						if model.Status == "active" {
							model.Status = "archived"
							if _, err := gormdriver.New[database.Product](database.DB).
								Update(ctx.Request.Context(), &model); err != nil {
								return err
							}
							count++
						}
					}
					notification.New(fmt.Sprintf("Archived %d products", count)).
						Type(notification.Success).
						Send(ctx)
					ctx.Trigger("refresh-table", nil)
					return nil
				}),
		)
}

// GetProductForm checks itself as you type: the SKU is validated and checked
// for duplicates, picking a category suggests one, and the margin panel and
// stock hint follow the price, cost, discount and stock fields. Saving below
// cost asks for confirmation.
func GetProductForm() *ProductForm {
	driver := gormdriver.New[database.Product](database.DB)
	return Form(driver).
		WarnOnUnsavedChanges().
		RequiresConfirmationFn(func(ctx *ctxform.FormSubmit[database.Product]) (bool, error) {
			model, err := ctx.FormModel()
			return err == nil && model.Price > 0 && model.MarginPct() < 0, nil
		}).
		ConfirmationTitle("Sell below cost?").
		ConfirmationMessageFn(func(ctx *ctxform.FormSubmit[database.Product]) (string, error) {
			model, err := ctx.FormModel()
			if err != nil {
				return "", nil
			}
			return fmt.Sprintf("After its %.0f%% discount, %s sells for $%.2f, below its $%.2f unit cost.\nEvery sale loses $%.2f.",
				model.DiscountPct, model.Name, model.SalePrice(), model.Cost, model.Cost-model.SalePrice()), nil
		}).
		SchemaColumnsFixed(1).
		Schema(
			FormCard("details").
				Label("Product details").
				Description("The catalogue entry a customer sees.").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					FormInput("Name").
						ColumnSpanFixed(1).
						Label("Name").
						Required().
						MaxLength(128).
						PrefixIcon(icons.Box),
					FormSelect("CategoryID").
						ColumnSpanFixed(1).
						Label("Category").
						Required().
						Searchable().
						OptionsFn(func(ctx *ctxform.Field[database.Product]) ([]collections.Pair[string, string], error) {
							return database.CategoryPairs(ctx.Request.Context()), nil
						}).
						Live().
						// Suggest the next SKU for the category while the SKU is empty.
						AfterStateUpdated(func(state string, ctx *ctxform.Field[database.Product]) (string, error) {
							if sku, _ := ctx.Get("SKU"); sku == "" && state != "" {
								if next := nextSKU(ctx.Request.Context(), state); next != "" {
									return state, ctx.Set("SKU", next)
								}
							}
							return state, nil
						}),
					FormInput("SKU").
						ColumnSpanFixed(1).
						Label("SKU").
						Required().
						Pattern(`^[A-Z]{3}-[0-9]{3,5}$`).
						Live().
						PrefixIcon(icons.Hash).
						Description("Such as CMP-042. A category suggests one.").
						ValidateFn(func(ctx *ctxform.Field[database.Product]) error {
							sku, _ := ctx.Get("SKU")
							var others []database.Product
							query := database.DB.WithContext(ctx.Request.Context()).
								Where("sku = ?", sku)
							if id := ctx.GetRecordID(); id != "" {
								query = query.Where("id <> ?", id)
							}
							if query.Limit(1).
								Find(&others); len(others) > 0 {
								return rules.NewValidationError(fmt.Sprintf("%s already uses this SKU.", others[0].Name))
							}
							return nil
						}),
					FormRadio("Status").
						ColumnSpanFixed(1).
						Label("Status").
						DefaultValue("active").
						Options([]collections.Pair[string, string]{
							{Key: "active", Value: "Active"},
							{Key: "archived", Value: "Archived"},
						}),
					FormTextArea("Description").
						ColumnSpanFull().
						Label("Description").
						Resizable(),
				),
			FormCard("pricing").
				Label("Pricing & stock").
				Description("The margin panel updates as you type.").
				SchemaColumns(map[string]int{"xs": 1, "md": 3}).
				Schema(
					FormInput("Price").
						ColumnSpanFixed(1).
						Float().
						ModeDecimal().
						Required().
						MinValue(0).
						Label("Price (CAD)").
						Live().
						PrefixIcon(icons.DollarSign),
					FormInput("Cost").
						ColumnSpanFixed(1).
						Float().
						ModeDecimal().
						MinValue(0).
						Label("Unit cost (CAD)").
						Description("Set by deliveries.").
						Live().
						PrefixIcon(icons.Banknote),
					FormRange("DiscountPct").
						ColumnSpanFixed(1).
						Label("Discount %").
						Min(0).
						Max(75).
						Step(5).
						Live(),
					FormInput("Stock").
						ColumnSpanFixed(1).
						Number().
						ModeNumeric().
						Required().
						MinValue(0).
						Label("Stock").
						Live().
						PrefixIcon(icons.ShoppingBag).
						DescriptionFn(func(ctx *ctxform.Field[database.Product]) (string, error) {
							stock, err := ctx.GetAs[int]("Stock")
							switch {
							case err != nil:
								return "Units on hand.", nil
							case stock == 0:
								return "⚠ Out of stock.", nil
							case stock < database.LowStockThreshold:
								return fmt.Sprintf("⚠ Below reorder point (%d).", database.LowStockThreshold), nil
							default:
								return "Units on hand.", nil
							}
						}),
					FormCustom("margin").
						ColumnSpan(map[string]int{"xs": 1, "md": 2}).
						ReadOnly().
						ComponentFn(marginPanel),
				),
			FormCard("presentation").
				Label("Presentation").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					FormColorPicker("Color").
						ColumnSpanFixed(1).
						Label("Accent colour"),
					FormSwitch("Featured").
						ColumnSpanFixed(1).
						Label("Featured product").
						Description("Featured items are highlighted across the storefront."),
					FormFileUpload("ImageURL", uploads.Driver()).
						Path("products").
						MaxSizeBytes(uploads.MaxFileBytes).
						AllowedMIMETypes([]string{"image/png", "image/jpeg", "image/webp"}).
						Label("Image").
						ColumnSpanFull(),
				),
			// A key-value field: ordered pairs saved as JSON in one column.
			// Every row needs a key, and a key can't repeat.
			FormCard("specs").
				Label("Specifications").
				Description("Shown on the product page as a table. Drag a row to reorder.").
				Schema(
					FormKeyValue("Specs").
						Label("").
						KeyLabel("Specification").
						ValueLabel("Detail").
						KeyPlaceholder("e.g. Weight").
						ValuePlaceholder("e.g. 1.6 kg").
						AddLabel("Add a specification").
						Reorderable().
						MaxCount(12).
						KeyRules(rules.MaxLength(40)).
						ValueRules(rules.MaxLength(120)),
				),
		)
}

// marginPanel reads the live draft and explains what the price earns.
func marginPanel(field *ctxform.Field[database.Product]) (templ.Component, error) {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		price, _ := field.GetAs[float64]("Price")
		cost, _ := field.GetAs[float64]("Cost")
		discount, _ := field.GetAs[float64]("DiscountPct")
		p := database.Product{Price: price, Cost: cost, DiscountPct: discount}
		if price <= 0 {
			_, err := io.WriteString(w, `<div class="demo-callout"><p class="demo-eyebrow">MARGIN</p><p>Enter a price to see the margin.</p></div>`)
			return err
		}
		margin := p.MarginPct()
		tone, verdict := "demo-callout-ok", "Healthy margin."
		switch {
		case cost == 0:
			tone, verdict = "", "Add the unit cost to check the margin."
		case margin < 0:
			tone, verdict = "demo-callout-bad", fmt.Sprintf("Selling below cost: each sale loses $%.2f. Saving will ask you to confirm.", cost-p.SalePrice())
		case margin < 20:
			tone, verdict = "demo-callout-warn", "Thin margin. Consider a smaller discount."
		}
		profit := fmt.Sprintf("$%.2f", p.SalePrice()-cost)
		if p.SalePrice() < cost {
			profit = fmt.Sprintf("−$%.2f", cost-p.SalePrice())
		}
		_, err := fmt.Fprintf(w, `<div class="demo-callout %s" role="status"><p class="demo-eyebrow">MARGIN</p><dl><div><dt>Sale price</dt><dd>$%.2f</dd></div><div><dt>Profit / unit</dt><dd>%s</dd></div><div><dt>Margin</dt><dd>%.0f%%</dd></div></dl><p>%s</p></div>`,
			tone, p.SalePrice(), profit, margin, templ.EscapeString(verdict))
		return err
	}), nil
}

// nextSKU suggests the next free SKU in a category's series.
func nextSKU(ctx context.Context, categoryID string) string {
	var category database.Category
	if database.DB.WithContext(ctx).
		First(&category, categoryID).Error != nil {
		return ""
	}
	prefix := database.SKUPrefix(category)
	var skus []string
	database.DB.WithContext(ctx).
		Model(&database.Product{}).
		Where("sku LIKE ?", prefix+"-%").
		Pluck("sku", &skus)
	highest := 0
	for _, sku := range skus {
		if n, err := strconv.Atoi(strings.TrimPrefix(sku, prefix+"-")); err == nil && n > highest {
			highest = n
		}
	}
	return fmt.Sprintf("%s-%03d", prefix, highest+1)
}

// categoryChip renders a small coloured dot next to the category name.
func categoryChip(ctx context.Context, categoryID uint) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		var category database.Category
		if categoryID == 0 || database.DB.WithContext(ctx).
			First(&category, categoryID).Error != nil {
			_, err := io.WriteString(w, `<span class="text-muted">—</span>`)
			return err
		}
		if _, err := io.WriteString(w, `<span class="demo-category-chip">`); err != nil {
			return err
		}
		if err := widgets.ColorDot(category.Color).Render(ctx, w); err != nil {
			return err
		}
		_, err := fmt.Fprintf(w, `%s</span>`, templ.EscapeString(category.Name))
		return err
	})
}

// The modal shares the product driver and saves only its declared fields.
func QuickProductForm() *ProductForm {
	return Form(gormdriver.New[database.Product](database.DB)).
		SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
		Schema(
			FormInput("Name").
				Required().
				MaxLength(128).
				ColumnSpanFull(),
			FormInput("Price").
				Label("Price (CAD)").
				Float().
				ModeDecimal().
				Required().
				MinValue(0),
			FormInput("Stock").
				Number().
				ModeNumeric().
				Required().
				MinValue(0),
		).
		Action(func(ctx *ctxform.FormSubmit[database.Product]) error {
			if _, err := ctx.Save(); err != nil {
				return err
			}
			ctx.Trigger("refresh-table", nil)
			notification.New("Product updated").
				Type(notification.Success).
				Send(ctx)
			return nil
		})
}

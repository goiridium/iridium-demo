//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Product -source=./database/database.go
package products

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/uploads"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	buttonConfig "github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/notification"
	"gorm.io/gorm"
)

func GetProductResource() ProductResource {
	driver := gormdriver.Get[database.Product]()
	r := Resource("Products").
		Driver(driver).
		NavigationIcon(icons.Box).
		NavigationGroup("Demo").
		NavigationOrder(2)
	r.Pages(
		NewListPage(),
		NewViewPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func GetProductTable() *ProductTable {
	tableDriver := gormdriver.Get[database.Product]().
		WithFilter("price_greater_than", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			return query.Where("price > ?", filter.Get())
		}).
		WithFilter("low_stock", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if filter.Get() != "true" {
				return query
			}
			return query.Where("stock < ?", 25)
		})
	return Table(tableDriver).PerPage([]uint{10, 25, 50}).
		ClickURLFn(func(ctx *ctxDriver.TableRow[database.Product]) string {
			return fmt.Sprintf("/admin/products/%d/view", ctx.Model.ID)
		}).
		Columns(
			ImageColumn("ImageURL").Label("Image").StateFn(func(value string, ctx *ctxDriver.TableCell[database.Product]) string {
				return uploads.URL("products", value)
			}),
			TextColumn("Name").Searchable().Sortable(),
			TextColumn("Stock").Sortable(),
			TextColumn("Price").Label("Price (CAD)").Sortable().
				StateFn(func(value string, ctx *ctxDriver.TableCell[database.Product]) string {
					return fmt.Sprintf("$%.2f", ctx.Model.Price)
				}),
		).
		Filters(
			SwitchFilter("low_stock").Label("Low stock (under 25)").Pinned(),
			TextFilter("price_greater_than").Label("Price above (CAD)").Inline(),
		).
		RowActions(
			RowAction("restock").Label("Restock 10").Icon(icons.Plus).
				Callback(func(ctx *ctxTable.TableRowAction[database.Product]) error {
					ctx.Model.Stock += 10
					if _, err := gormdriver.Get[database.Product]().Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.RefreshTable()
					notification.New("Restocked " + ctx.Model.Name).
						Description(fmt.Sprintf("Added 10 units. Stock is now %d.", ctx.Model.Stock)).
						Type(notification.Success).Send(ctx)
					return nil
				}),
			RowAction("edit").Label("Edit").Icon(icons.Pencil).
				Callback(func(ctx *ctxTable.TableRowAction[database.Product]) error {
					ctx.HXRedirect(fmt.Sprintf("/products/%d/edit", ctx.Model.ID))
					return nil
				}),
		).
		BulkActions(
			BulkAction("inventory-value").Label("Selected inventory value").Icon(icons.DollarSign).
				Style(buttonConfig.ButtonStyleOutline).
				Callback(func(ctx *ctxTable.TableBulkAction[database.Product]) error {
					var value float64
					for _, model := range ctx.Models {
						value += model.Price * float64(model.Stock)
					}
					notification.New(fmt.Sprintf("$%.2f CAD in selected inventory", value)).
						Description(fmt.Sprintf("Stock value across %d selected products.", len(ctx.Models))).
						Type(notification.Info).Send(ctx)
					return nil
				}),
		)
}

func GetProductForm() *ProductForm {
	driver := gormdriver.Get[database.Product]()
	return Form(driver).
		Schema(
			FormGrid("info").
				SchemaColumnsFixed(2).
				Schema(
					FormInput("Name").
						ColumnSpanFixed(1).
						Label("Name").
						Required().MaxLength(128).
						PrefixIcon(icons.Box),
					FormTextArea("Description").
						Label("Description").
						ColumnSpanFull().
						Resizable(),
					FormInput("Price").
						ColumnSpanFixed(1).
						Number().
						Required().MinValue(0).
						ModeDecimal().
						Label("Price (CAD)").
						PrefixIcon(icons.DollarSign),
					FormInput("Stock").
						ColumnSpanFixed(1).
						Number().
						Required().MinValue(0).
						ModeNumeric().
						Label("Stock").
						PrefixIcon(icons.ShoppingBag),
					FormFileUpload("ImageURL", uploads.Driver()).Path("products").MaxSizeBytes(uploads.MaxFileBytes).AllowedMIMETypes([]string{"image/png", "image/jpeg", "image/webp"}).
						Label("Image").
						ColumnSpanFull(),
				),
		)
}

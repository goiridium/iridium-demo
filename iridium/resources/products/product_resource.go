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
		NavigationGroup("Resources")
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
		WithFilter("price_greater_than", func(query *gorm.DB, f driver.Filter) *gorm.DB {
			return query.Where("price > ?", f.Get())
		})
	return Table(tableDriver).PerPage([]uint{10, 25, 50}).
		ClickURLFn(func(ctx *ctxDriver.TableRow[database.Product]) string {
			return "/admin/products/" + fmt.Sprint(ctx.Model.ID) + "/view"
		}).
		Columns(
			ImageColumn("ImageURL").StateFn(func(value string, ctx *ctxDriver.TableCell[database.Product]) string {
				return uploads.URL("products", value)
			}),
			TextColumn("Name").Searchable().Sortable(),
			TextColumn("Stock").Sortable(),
			TextColumn("Price").Sortable(),
		).
		Filters(
			TextFilter("price_greater_than").
				Label("Price Greater Than").
				Pinned().
				Inline(),
		).RowActions(
		RowAction("notify").
			Icon(icons.Mail).
			Label("Notify").
			Callback(func(ctx *ctxTable.TableRowAction[database.Product]) error {
				notification.New(
					fmt.Sprintf("The price of this product is: %f", ctx.Model.Price),
				).
					Position(notification.TopRight).
					Type(notification.Info).
					Description("This is in CAD dollars").
					Send(ctx)
				return nil
			}),

		RowAction("joe").
			Icon(icons.Mail).
			Label("Other Action").
			Callback(func(ctx *ctxTable.TableRowAction[database.Product]) error {
				notification.New(
					fmt.Sprintf("The price of this product is: %f", ctx.Model.Price),
				).
					Position(notification.TopRight).
					Type(notification.Info).
					Description("This is in CAD dollars").
					Send(ctx)
				return nil
			}),
	).BulkActions(
		BulkAction("sum").
			Label("Sum Selections").
			Icon(icons.Plus).
			Style(buttonConfig.ButtonStyleDestructive).
			Callback(func(ctx *ctxTable.TableBulkAction[database.Product]) error {
				var total float64 = 0
				for _, model := range ctx.Models {
					total += model.Price
				}
				notification.New(
					fmt.Sprintf("The sum of these products is: %f", total),
				).
					Type(notification.Success).
					Position(notification.BottomLeft).
					Description("This is in CAD dollars").
					Send(ctx)
				return nil
			}),
	).GroupedActions(
		GroupedActions().
			MenuTitle("Hello").
			MenuActions(
				MenuAction("hello").
					Label("Edit").
					Icon(icons.Pencil).
					ShortcutFn(func(ctx *ctxTable.TableRowAction[database.Product]) string {
						return fmt.Sprintf("CMD+K+%d", ctx.RowIndex)
					}).
					Callback(func(ctx *ctxTable.TableRowAction[database.Product]) error {
						ctx.HXRedirect("/products/" + fmt.Sprint(ctx.Model.ID) + "/edit")
						return nil
					}),
			),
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
						PrefixIcon(icons.User),
					FormTextArea("Description").
						Label("Description").
						ColumnSpanFull().
						Resizable(),
					FormInput("Price").
						ColumnSpanFixed(1).
						Number().
						Required().MinValue(0).
						ModeDecimal().
						Label("Price").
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

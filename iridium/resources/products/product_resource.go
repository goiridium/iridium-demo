//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Product -source=./database/database.go
package products

import (
	"fmt"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/filter"
	"gorm.io/gorm"
)

func GetProductResource() ProductResource {
	gormDriver := drivers.NewGormDriver[database.Product](database.DB)
	r := Resource("Products").
		Driver(gormDriver).
		Icon(icons.Box).
		NavGroup("Resources")
	r.Pages(
		NewViewPage(),
		NewListPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func GetProductTable() *ProductTable {
	return Table("products").
		Driver(drivers.NewGormDriver[database.Product](database.DB)).
		ClickUrlFn(func(ctx *context.TableRowContext[database.Product]) string {
			return "/admin/products/" + fmt.Sprint(ctx.Model.ID) + "/view"
		}).
		Columns(
			ImageColumn("ImageURL"),
			TextColumn("Name"),
			TextColumn("Stock"),
			TextColumn("Price"),
		).
		InfiniteScroll().
		Filters(
			filter.NewTextFilterConcrete[database.Product]("price_greater_than").
				Label("Price Greater Than").
				Pinned().
				Inline().
				GormQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
					query.Where("price > ?", ctx.Value)
				}),
		).RowActions(
		action.NewRowActionResolvable[database.Product]("notify").
			Icon(icons.Mail).
			Label("Notify").
			Callback(func(ctx *context.TableRowActionContext[database.Product]) {
				notification.NewNotification(
					fmt.Sprintf("The price of this product is: %f", ctx.Model.Price),
				).
					Position(notification.TopRight).
					Type(notification.Info).
					Description("This is in CAD dollars").
					Send(ctx.Writer)
			}),

		action.NewRowActionResolvable[database.Product]("joe").
			Icon(icons.Mail).
			Label("Other Action").
			Callback(func(ctx *context.TableRowActionContext[database.Product]) {
				notification.NewNotification(
					fmt.Sprintf("The price of this product is: %f", ctx.Model.Price),
				).
					Position(notification.TopRight).
					Type(notification.Info).
					Description("This is in CAD dollars").
					Send(ctx.Writer)
			}),
	).BulkActions(
		action.NewBulkActionResolvable[database.Product]("sum").
			Label("Sum Selections").
			Icon(icons.Plus).
			Style(config.ButtonStyleDestructive).
			Callback(func(ctx *context.TableBulkActionContext[database.Product]) {
				var total float64 = 0
				for _, model := range ctx.Models {
					total += model.Price
				}
				notification.NewNotification(
					fmt.Sprintf("The sum of these products is: %f", total),
				).
					Type(notification.Success).
					Position(notification.BottomLeft).
					Description("This is in CAD dollars").
					Send(ctx.Writer)
			}),
	).GroupedActions(
		action.NewRowGroupedActionsResolvable[database.Product]().
			MenuTitle("Hello").
			MenuActions(
				menu.NewResolvableMenuAction[*context.TableRowActionContext[database.Product]]("hello").
					Label("Edit").
					Icon(icons.Pencil).
					ShortCutFn(func(ctx *context.TableRowActionContext[database.Product]) string {
						return fmt.Sprintf("CMD+K+%d", ctx.RowIndex)
					}).
					Callback(func(ctx *context.TableRowActionContext[database.Product]) {
						ctx.HXRedirect("/admin/products/" + fmt.Sprint(ctx.Model.ID) + "/edit")
					}),
			),
	)
}

func GetProductForm() *form.FormDefinition[database.Product] {
	return Form("product").
		Driver(drivers.NewGormDriver[database.Product](database.DB)).
		Schema(
			FormGrid("info").
				SchemaColumnsFixed(2).
				Schema(
					FormInput("name").
						ColumnSpanFixed(1).
						Label("Name").
						PrefixIcon(icons.User),
					FormTextArea("description").
						Label("Description").
						ColumnSpanFull().
						Resizeable(),
					FormInput("price").
						ColumnSpanFixed(1).
						Number().
						ModeDecimal().
						Label("Price").
						PrefixIcon(icons.DollarSign),
					FormInput("stock").
						ColumnSpanFixed(1).
						Number().
						ModeNumeric().
						Label("Stock").
						PrefixIcon(icons.ShoppingBag),
					FormFileUpload("imageUrl").
						Label("Image").
						ColumnSpanFull(),
					FormDateTime("createdAt").
						Label("Created At").
						ColumnSpanFixed(1).
						ReadOnly(),
					FormDateTime("updatedAt").
						Label("Updated At").
						ColumnSpanFixed(1).
						ReadOnly(),
				),
		)
}

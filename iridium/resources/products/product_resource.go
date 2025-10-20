//go:generate go run github.com/iridiumgo/iridium/cmd/generate/resource -type=Product -source=./database/database.go
package products

import (
	"fmt"

	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/resources/products/widgets"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/filter"
	"gorm.io/gorm"
)

func GetProductResource() ProductResource {
	gormDriver := drivers.NewGormDriver[databaseModels.Product](database.DB)
	r := Resource("Products").
		Driver(gormDriver).
		Icon(icons.Box).
		Table(GetProductTable()).
		Form(GetProductForm()).
		NavGroup("Resources")
	r.Pages(
		r.NewListPage().
			SubNavigable().
			Icon(icons.Boxes).
			Title("Products").
			Description("Products on offer").
			HeaderWidgets(
				widgets.NewProductStats(),
			).
			HeaderActions(),
		r.NewViewPage().
			Title("User").
			HeaderWidgets().
			HeaderActions(),
	)
	return r
}

func GetProductTable() ProductTable {
	return *Table("products").
		Driver(drivers.NewGormDriver[databaseModels.Product](database.DB)).
		ClickUrlFn(func(ctx *context.TableRowContext[databaseModels.Product]) string {
			return "/admin/products/" + fmt.Sprint(ctx.Model.ID) + "/view"
		}).
		Columns(
			ImageColumn("ImageURL"),
			TextColumn("Name"),
			TextColumn("Stock"),
			TextColumn("Price"),
		).
		Filters(
			filter.NewTextFilterConcrete[databaseModels.Product]("price_greater_than").
				Label("Price Greater Than").
				Pinned().
				Inline().
				GormQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
					query.Where("price > ?", ctx.Value)
				}),
		).Actions(
		action.NewRowActionResolvable[databaseModels.Product]("notify").
			Icon(icons.Mail).
			Label("Notify").
			Callback(func(ctx *context.TableRowActionContext[databaseModels.Product]) {
				notification.NewNotification(
					fmt.Sprintf("The price of this product is: %f", ctx.Model.Price),
				).
					Position(notification.TopRight).
					Type(notification.Info).
					Description("This is in CAD dollars").
					Send(ctx.Writer)
			}),

		action.NewRowActionResolvable[databaseModels.Product]("joe").
			Icon(icons.Mail).
			Label("Other Action").
			Callback(func(ctx *context.TableRowActionContext[databaseModels.Product]) {
				notification.NewNotification(
					fmt.Sprintf("The price of this product is: %f", ctx.Model.Price),
				).
					Position(notification.TopRight).
					Type(notification.Info).
					Description("This is in CAD dollars").
					Send(ctx.Writer)
			}),
	).BulkActions(
		action.NewBulkActionResolvable[databaseModels.Product]("sum").
			Label("Sum Selections").
			Icon(icons.Plus).
			Style(config.ButtonStyleDestructive).
			Callback(func(ctx *context.TableBulkActionContext[databaseModels.Product]) {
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
	)
}

func GetProductForm() ProductForm {
	return *Form().Schema(
		FormSelect("joe").
			SearchResultsUsing(func(ctx *context.FieldContext[databaseModels.Product], search string) (collections.IOrderedMap[string, string], error) {
				return collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
					{"joe", "joe"},
				}), nil
			}),
	)
}

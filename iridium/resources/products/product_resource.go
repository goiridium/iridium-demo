//go:generate go run github.com/iridiumgo/iridium/cmd/generate/resource -type=Product -source=./database/database.go
package products

import (
	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/widget"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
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
			Title("Users").
			Description("Listing page description").
			HeaderWidgets(
				widget.NewStatWidget(),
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
		)
}

func GetProductForm() ProductForm {
	return *Form()
}

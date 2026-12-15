//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Category -source=./database/database.go

package categories

import (
	"context"
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/widgets"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"gorm.io/gorm"
)

func GetCategoryResource() CategoryResource {
	r := Resource("Categories").
		NavIcon(icons.Tags).
		NavGroup("Store").
		NavOrder(3)
	r.Pages(
		NewListPage(),
		NewViewPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func GetCategoryTable() *CategoryTable {
	tableDriver := gormdriver.New[database.Category](database.DB).
		WithFilter("parent_id", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			switch filter.Get() {
			case "root":
				return query.Where("parent_id IS NULL")
			case "":
				return query
			default:
				return query.Where("parent_id = ?", filter.Get())
			}
		})
	return Table(tableDriver).
		PerPage(10, 25, 50).
		ClickURLFn(func(ctx *ctxdriver.TableRow[database.Category]) (string, error) {
			return fmt.Sprintf("/admin/categories/%d/view", ctx.Model.ID), nil
		}).
		Columns(
			CustomColumn("swatch").
				Label("").
				ComponentFn(func(ctx *ctxdriver.TableCell[database.Category]) (templ.Component, error) {
					return widgets.ColorDot(ctx.Model.Color), nil
				}),
			TextColumn("Name").
				Searchable().
				Sortable(),
			TextColumn("Slug").
				Searchable(),
			TextColumn("ParentID").
				Label("Parent").
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Category]) (string, error) {
					if ctx.Model.ParentID == nil {
						return "—", nil
					}
					return database.CategoryName(ctx.Request.Context(), *ctx.Model.ParentID), nil
				}),
		).
		Filters(
			SelectFilter("parent_id").
				Label("Parent").
				Nullable().
				Searchable().
				OptionsFn(func(ctx *ctxdriver.Column) ([]collections.Pair[string, string], error) {
					return categoryFilterOptions(ctx.Request.Context()), nil
				}),
		).
		RowActions(
			RowAction("edit").
				Label("Edit").
				Icon(icons.Pencil).
				Callback(func(ctx *ctxtable.TableRowAction[database.Category]) error {
					ctx.Redirect(fmt.Sprintf("/categories/%d/edit", ctx.Model.ID))
					return nil
				}),
		)
}

func GetCategoryForm() *CategoryForm {
	driver := gormdriver.New[database.Category](database.DB)
	return Form(driver).
		Schema(
			FormCard("details").
				Label("Category").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					FormInput("Name").
						ColumnSpanFixed(1).
						Label("Name").
						Required().
						MaxLength(128).
						PrefixIcon(icons.Tag).
						Live().
						Description("Live: editing the name fills in an empty slug.").
						AfterStateUpdated(func(state string, ctx *ctxform.Field[database.Category]) (string, error) {
							slug, err := ctx.GetRawAs[string]("Slug")
							if err != nil {
								return state, err
							}
							if strings.TrimSpace(slug) == "" {
								return state, ctx.Set("Slug", database.Slugify(state))
							}
							return state, nil
						}),
					FormInput("Slug").
						ColumnSpanFixed(1).
						Label("Slug").
						Required().
						MaxLength(128).
						PrefixIcon(icons.Hash),
					FormSelect("ParentID").
						ColumnSpanFull().
						Label("Parent category").
						Searchable().
						OptionsFn(func(ctx *ctxform.Field[database.Category]) ([]collections.Pair[string, string], error) {
							return categoryParentOptions(ctx.Request.Context()), nil
						}),
					FormColorPicker("Color").
						ColumnSpanFixed(1).
						Label("Accent colour"),
				),
		)
}

// categoryParentOptions lists every category as a selectable parent.
func categoryParentOptions(ctx context.Context) []collections.Pair[string, string] {
	var all []database.Category
	if err := database.DB.WithContext(ctx).
		Order("name asc").
		Find(&all).Error; err != nil {
		return nil
	}
	pairs := make([]collections.Pair[string, string], 0, len(all))
	for _, c := range all {
		pairs = append(pairs, collections.Pair[string, string]{Key: fmt.Sprint(c.ID), Value: c.Name})
	}
	return pairs
}

// categoryFilterOptions adds a synthetic "Root" choice to the parent filter.
func categoryFilterOptions(ctx context.Context) []collections.Pair[string, string] {
	pairs := categoryParentOptions(ctx)
	return append([]collections.Pair[string, string]{{Key: "root", Value: "Root"}}, pairs...)
}

// CategoryDetails is the category page: display fields for its name, slug
// and colour, and its parent through a dotted name.
func CategoryDetails() *CategoryForm {
	return Form(gormdriver.New[database.Category](database.DB)).
		Schema(
			FormCard("category").
				Label("Category").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2, "lg": 4}).
				Schema(
					DisplayText("Name"),
					DisplayText("Slug").
						Prefix("/shop/").
						Copyable(),
					DisplayColor("Color").
						Label("Colour").
						Copyable(),
					// Parent is left out of form state (the tree would recurse), so
					// State looks the parent up instead of a dotted name.
					DisplayText("ParentID").
						Label("Parent").
						Placeholder("Top level").
						StateFn(func(ctx *ctxform.Field[database.Category]) (string, error) {
							if c := categoryOf(ctx); c.ParentID != nil {
								return database.CategoryName(ctx.Request.Context(), *c.ParentID), nil
							}
							return "", nil
						}).
						URLFn(func(_ string, ctx *ctxform.Field[database.Category]) (string, error) {
							if c := categoryOf(ctx); c.ParentID != nil {
								return fmt.Sprintf("/admin/categories/%d/view", *c.ParentID), nil
							}
							return "", nil
						}),
					DisplayText("Products").
						Label("Products").
						Numeric().
						StateFn(func(ctx *ctxform.Field[database.Category]) (string, error) {
							var count int64
							database.DB.WithContext(ctx.Request.Context()).
								Model(&database.Product{}).
								Where("category_id = ?", ctx.GetRecordID()).
								Count(&count)
							return fmt.Sprint(count), nil
						}),
					DisplayText("CreatedAt").
						Label("Created").
						Date(),
				),
		)
}

func categoryOf(ctx *ctxform.Field[database.Category]) database.Category {
	if c, err := ctx.Record(); err == nil && c != nil {
		return *c
	}
	return database.Category{}
}

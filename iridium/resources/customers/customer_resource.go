//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Customer -source=./database/database.go

package customers

import (
	"fmt"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/uploads"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	badgeConfig "github.com/goiridium/iridium/core/table/column/columns/config"
	"gorm.io/gorm"
)

func GetCustomerResource() CustomerResource {
	r := Resource("Customers").
		NavIcon(icons.Contact).
		NavGroup("Store").
		NavOrder(1)
	r.Pages(
		NewListPage(),
		NewViewPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func GetCustomerTable() *CustomerTable {
	tableDriver := gormdriver.New[database.Customer](database.DB).
		WithFilter("tier", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if filter.Get() == "" {
				return query
			}
			return query.Where("tier = ?", filter.Get())
		})
	return Table(tableDriver).
		PerPage(10, 25, 50).
		// A row click edits in a modal over the table; View opens the customer's
		// page, which links to the full edit page.
		ClickModalTitle("Edit customer").
		ClickModalLG().
		ClickModalForm(customerModalForm("updated")).
		Columns(
			ImageColumn("AvatarURL").
				Label("").
				Rounded().
				StateFn(func(value string, ctx *ctxdriver.TableCell[database.Customer]) (string, error) {
					return uploads.Image("customers", value, ctx.Model.Artwork), nil
				}),
			TextColumn("Name").
				Searchable().
				Sortable(),
			TextColumn("Email").
				Searchable().
				ClickToCopy(),
			TextColumn("Company").
				Searchable(),
			BadgeColumn("Tier").
				Label("Tier").
				VariantFn(func(ctx *ctxdriver.TableCell[database.Customer]) (badgeConfig.BadgeVariant, error) {
					switch ctx.Value {
					case "gold":
						return badgeConfig.BadgePrimary, nil
					case "silver":
						return badgeConfig.BadgeSecondary, nil
					default:
						return badgeConfig.BadgeOutline, nil
					}
				}),
		).
		Filters(
			SelectFilter("tier").
				Label("Tier").
				Options([]collections.Pair[string, string]{
					{Key: "bronze", Value: "Bronze"},
					{Key: "silver", Value: "Silver"},
					{Key: "gold", Value: "Gold"},
				}),
		).
		RowActions(
			RowAction("view").
				Label("View").
				Icon(icons.Eye).
				Callback(func(ctx *ctxtable.TableRowAction[database.Customer]) error {
					ctx.Redirect(fmt.Sprintf("/customers/%d/view", ctx.Model.ID))
					return nil
				}),
		)
}

func GetCustomerForm() *CustomerForm {
	driver := gormdriver.New[database.Customer](database.DB)
	return Form(driver).
		Schema(
			FormCard("profile").
				Label("Profile").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					FormInput("Name").
						ColumnSpanFixed(1).
						Label("Name").
						Required().
						MaxLength(128).
						PrefixIcon(icons.Contact),
					FormInput("Email").
						ColumnSpanFixed(1).
						Label("Email").
						Required().
						Email().
						PrefixIcon(icons.Mail),
					FormInput("Phone").
						ColumnSpanFixed(1).
						Label("Phone").
						PrefixIcon(icons.Phone),
					FormInput("Company").
						ColumnSpanFixed(1).
						Label("Company").
						PrefixIcon(icons.Building2),
					FormSelect("Tier").
						ColumnSpanFull().
						Label("Loyalty tier").
						DefaultValue("bronze").
						Options([]collections.Pair[string, string]{
							{Key: "bronze", Value: "Bronze"},
							{Key: "silver", Value: "Silver"},
							{Key: "gold", Value: "Gold"},
						}),
					FormTextArea("Notes").
						ColumnSpanFull().
						Label("Notes").
						Resizable(),
				),
			FormCard("avatar").
				Label("Avatar").
				Schema(
					FormFileUpload("AvatarURL", uploads.Driver()).
						Path("customers").
						MaxSizeBytes(uploads.MaxFileBytes).
						AllowedMIMETypes([]string{"image/png", "image/jpeg", "image/webp"}),
				),
		)
}

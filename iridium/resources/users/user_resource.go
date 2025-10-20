//go:generate go run github.com/iridiumgo/iridium/cmd/generate/resource -type=User -source=./database.go
package users

import (
	netContext "context"
	"fmt"
	"io"
	"strings"

	"github.com/a-h/templ"
	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/resources/users/widgets"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	config2 "github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"github.com/iridiumgo/iridium/core/table/filter"
	"gorm.io/gorm"
)

func NewUserResource() UserResource {
	gormDriver := drivers.NewGormDriver[databaseModels.User](database.DB)
	r := Resource("Users").
		Driver(gormDriver).
		Icon(icons.User).
		Table(*UserResourceTable()).
		Form(*userResourceForm()).
		NavGroup("People")
	r.Pages(
		r.NewListPage().
			SubNavigable().
			Icon(icons.Users).
			Title("Users").
			Description("Registered users").
			HeaderWidgets(
				widgets.NewUserChart(),
			).
			HeaderActions(),
		r.NewViewPage().
			Title("User").
			Description("User details").
			HeaderWidgets().
			HeaderActions(),
		r.NewCreatePage().
			Icon(icons.Pencil).
			Title("Create User").
			SubNavigable(),
		r.NewEditPage(),
	)

	return r
}

func UserResourceTable() *UserTable {
	return Table("users").
		Driver(drivers.NewGormDriver[databaseModels.User](database.DB)).
		Columns(
			ImageColumn("ProfilePictureURL").
				Rounded(),
			TextColumn("Name").
				Sortable().
				Searchable().
				GormSortQuery(
					func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
						logger.Warn("In here!")
						query.Order("name " + ctx.Value.String())
					},
				).
				CellAttributesFn(
					func(ctx *context.TableCellContext[databaseModels.User]) templ.Attributes {
						if strings.Contains(ctx.Model.Name, "Jane") {
							return templ.Attributes{
								"style": "color:red",
							}
						}
						return templ.Attributes{
							"style": "color:green",
						}
					},
				).
				StateFn(
					func(value string, ctx *context.TableCellContext[databaseModels.User]) string {
						return strings.ToUpper(value)
					},
				),
			IconColumn("Icon").
				IconFn(
					func(ctx *context.TableCellContext[databaseModels.User]) *icon.Icon {
						if strings.Contains(ctx.Model.Name, "Jane") {
							return icons.Album
						}
						return icons.User
					},
				),
			BadgeColumn("Email").
				PrefixIcon(icons.Atom.Copy().SetStroke("#F0F0F0")).
				Variant(config.BadgeDestructive),

			CustomColumn("Custom").
				ComponentFn(
					func(ctx *context.TableCellContext[databaseModels.User]) templ.Component {
						return templ.ComponentFunc(
							func(netContext netContext.Context, w io.Writer) error {
								_, err := io.WriteString(
									w, fmt.Sprintf(
										`
									<td class="px-4 py-2 text-sm" @click.stop >
										<span @click="alert('hello')" class="btn btn-destructive">%s</span>
									</td>
								`, ctx.Model.Name,
									),
								)
								return err
							},
						)
					},
				),
		).
		ClickUrlFn(
			func(ctx *context.TableRowContext[databaseModels.User]) string {
				return fmt.Sprintf("/admin/users/%d/view", ctx.Model.ID)
			},
		).
		BulkActions(
			action.NewBulkActionResolvable[databaseModels.User]("Hello").
				LabelFn(func(ctx *context.TableContext[databaseModels.User]) string {
					return "Hello"
				}).
				HiddenFn(func(ctx *context.TableContext[databaseModels.User]) bool {
					for _, f := range ctx.TableRequest.Filters {
						if f.Name == "hello" {
							return true
						}
						if f.Name == "hi_there" {
							return true
						}
					}
					return false
				}).
				Callback(func(ctx *context.TableBulkActionContext[databaseModels.User]) {
					for _, model := range ctx.Models {
						logger.Warn("In here!")
						logger.Debug("%v", model.Name)
					}
				}),
		).
		Filters(
			filter.NewSwitchFilterConcrete[databaseModels.User]("hello").
				Pinned().
				GormQuery(
					func(query *gorm.DB, ctx context.FilterQueryContext) {
						query.Where("name LIKE ?", "%Jane%")
					},
				),
			filter.NewTextFilterConcrete[databaseModels.User]("hi_there").
				Label("Joe Smith").
				GormQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
					query.Where("name LIKE ?", "%"+ctx.Value+"%")
				}),
			filter.NewTabFilterConcrete[databaseModels.User]("tabs").
				AboveTable().
				Tabs(collections.NewOrderedMapFromPairs[string, string](
					[]collections.Pair[string, string]{
						{Key: "jane", Value: "Jane"},
						{Key: "joe", Value: "Joe"},
						{Key: "larry", Value: "Larry"},
					},
				)).
				GormQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
					query.Where("name LIKE ?", "%"+ctx.Value+"%")

				}),
			filter.NewDateFilterConcrete[databaseModels.User]("created_before").
				Label("Created Before").
				Placeholder("Select a date").
				GormQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
					query.Where("created_at >= ?", ctx.Value)
				}),
		).
		Actions(
			action.NewRowActionResolvable[databaseModels.User]("aaa").
				Callback(
					func(ctx *context.TableRowActionContext[databaseModels.User]) {
						logger.Warn("In here!")
						logger.Debug("%v", ctx.Model.Name)
					},
				).Label("Action Whatever").Icon(icons.Album),
			action.NewRowActionResolvable[databaseModels.User]("larry").
				Callback(
					func(ctx *context.TableRowActionContext[databaseModels.User]) {
						logger.Warn("In lammmmoo!")
						logger.Debug("%v", ctx.Model.Name)
					},
				).
				Label("").
				Style(config2.ButtonStyleGhost).
				Icon(icons.Album).
				HiddenFn(func(ctx *context.TableRowActionContext[databaseModels.User]) bool {
					logger.Warn("In here! %v", ctx.Model)
					if strings.Contains(ctx.Model.Name, "Jane") {
						return true
					}
					return false
				}).
				RequiresConfirmation().ConfirmationMessage("Hey! Are you sure you want to do this?").
				ConfirmationTitleFn(func(ctx *context.TableRowActionContext[databaseModels.User]) string {
					return fmt.Sprintf("Are you sure you want to %s?", ctx.Model.Name)
				}),
		)
}

func userResourceForm() *UserForm {
	return Form().
		Driver(drivers.NewGormDriver[databaseModels.User](database.DB)).
		FixedColumn(1).
		Schema(
			FormSection("Personal Information").
				Schema(
					FormInput("Name").
						Label("Full Name").
						Required().
						Rules(
							RuleRequired(),
							RuleMinCount(2),
							RuleMaxCount(100),
						),
					FormInput("Email").
						Label("Email Address").
						Required().
						Rules(
							RuleRequired(),
							RuleEmail(),
						),

					FormFileUpload("ProfilePictureURL"),
				).
				SchemaColumns(1),
		)
}

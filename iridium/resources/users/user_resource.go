//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=User -source=./database/database.go

package users

import (
	netContext "context"
	"fmt"
	"io"
	"strings"

	"github.com/a-h/templ"
	databaseModels "github.com/iridiumgo/iridium-demo/database"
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
		NavGroup("People")
	r.Pages(
		viewPage(),
		listPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func UserResourceTable() *UserTable {
	return Table("users").
		Driver(drivers.NewGormDriver[databaseModels.User](database.DB)).
		Columns(
			ImageColumn("ProfilePictureURL").
				Label("Profile Picture").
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
				Label("Custom Cell").
				ComponentFn(
					func(ctx *context.TableCellContext[databaseModels.User]) templ.Component {
						return templ.ComponentFunc(
							func(netContext netContext.Context, w io.Writer) error {
								_, err := io.WriteString(
									w, fmt.Sprintf(
										`
									<td class="px-4 py-2 text-sm" @click.stop >
										<span @click="alert('You just interacted with a custom cell action!')" class="btn btn-secondary">Click me</span>
									</td>
								`,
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
		RowActions(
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
	return Form("users").
		Driver(drivers.NewGormDriver[databaseModels.User](database.DB)).
		FixedColumn(1).
		Schema(
			FormCard("Personal Information").
				DescriptionFn(func(ctx *context.FieldContext[databaseModels.User]) string {
					if ctx.Model == nil {
						return "A user's personal information"
					}
					return fmt.Sprintf("This is the personal information for %s", ctx.Model.Name)
				}).
				ColumnsFixed(2).
				Aside().
				SchemaColumnsFixed(2).
				Schema(
					FormInput("Name").
						ColumnSpanFixed(1).
						Label("Full Name").
						Required().
						PrefixIcon(icons.User).
						Rules(
							RuleRequired(),
							RuleMinCount(2),
							RuleMaxCount(100),
						),
					FormInput("Email").
						ColumnSpanFixed(1).
						Label("Email Address").
						Required().
						PrefixIcon(icons.Mail).
						ModeEmail().
						Email().
						Rules(
							RuleRequired(),
							RuleEmail(),
						),
					FormSelect("Roles").
						Label("Roles").
						Multiple().
						Searchable().
						Options(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
							{"admin", "Admin"}, {"user", "User"}},
						)).
						ColumnSpanFixed(1),
				),
			FormCard("Profile Picture").
				Description("Upload a profile picture").
				Collapsable().
				StartCollapsed().
				CollapseMinPx(0).
				Schema(
					FormFileUpload("ProfilePictureURL"),
				),
		)
}

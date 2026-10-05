//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=User -source=./database/database.go

package users

import (
	netContext "context"
	"fmt"
	"io"
	"strings"

	"github.com/a-h/templ"
	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/uploads"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	buttonConfig "github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/logger"
	badgeConfig "github.com/iridiumgo/iridium/core/table/column/components/config"
	"gorm.io/gorm"
)

func NewUserResource() UserResource {
	driver := gormdriver.Get[databaseModels.User]()
	r := Resource("Users").
		Driver(driver).
		NavigationIcon(icons.User).
		NavigationGroup("People")
	r.Pages(
		listPage(),
		viewPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func UserResourceTable() *UserTable {
	tableDriver := gormdriver.Get[databaseModels.User]().
		WithFilter("hello", func(query *gorm.DB, f driver.Filter) *gorm.DB {
			return query.Where("name LIKE ?", "%Jane%")
		}).
		WithFilter("hi_there", func(query *gorm.DB, f driver.Filter) *gorm.DB {
			return query.Where("name LIKE ?", "%"+f.Get()+"%")
		}).
		WithFilter("tabs", func(query *gorm.DB, f driver.Filter) *gorm.DB {
			return query.Where("name LIKE ?", "%"+f.Get()+"%")
		}).
		WithFilter("created_before", func(query *gorm.DB, f driver.Filter) *gorm.DB {
			return query.Where("created_at <= ?", f.Get())
		})
	return Table(tableDriver).PerPage([]uint{10, 25, 50}).
		Columns(
			ImageColumn("ProfilePictureURL").StateFn(func(value string, ctx *ctxDriver.TableCell[databaseModels.User]) string {
				return uploads.URL("users", value)
			}).
				Label("Profile Picture").
				Rounded(),
			TextColumn("Name").
				Sortable().
				Searchable().
				CellAttributesFn(
					func(ctx *ctxDriver.TableCell[databaseModels.User]) templ.Attributes {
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
					func(value string, ctx *ctxDriver.TableCell[databaseModels.User]) string {
						return strings.ToUpper(value)
					},
				),
			IconColumn("Icon").
				IconFn(
					func(ctx *ctxDriver.TableCell[databaseModels.User]) *icon.Icon {
						if strings.Contains(ctx.Model.Name, "Jane") {
							return icons.Album
						}
						return icons.User
					},
				),
			BadgeColumn("Email").
				PrefixIcon(icons.Atom.Copy().Stroke("#F0F0F0")).
				Variant(badgeConfig.BadgeDestructive),

			CustomColumn("Custom").
				Label("Custom Cell").
				ComponentFn(
					func(ctx *ctxDriver.TableCell[databaseModels.User]) templ.Component {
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
		ClickURLFn(
			func(ctx *ctxDriver.TableRow[databaseModels.User]) string {
				return fmt.Sprintf("/admin/users/%d/view", ctx.Model.ID)
			},
		).
		BulkActions(
			BulkAction("Hello").
				LabelFn(func(ctx *ctxTable.Table[databaseModels.User]) string {
					return "Hello"
				}).
				HiddenFn(func(ctx *ctxTable.Table[databaseModels.User]) bool {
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
				Callback(func(ctx *ctxTable.TableBulkAction[databaseModels.User]) error {
					for _, model := range ctx.Models {
						logger.Warn("In here!")
						logger.Debug("%v", model.Name)
					}
					return nil
				}),
		).
		Filters(
			SwitchFilter("hello").
				Pinned(),
			TextFilter("hi_there").
				Label("Joe Smith"),
			TabFilter("tabs").
				AboveTable().
				Tabs([]collections.Pair[string, string]{
					{Key: "jane", Value: "Jane"},
					{Key: "joe", Value: "Joe"},
					{Key: "larry", Value: "Larry"},
				}),
			TimeFilter("created_before").
				Label("Created Before"),
		).
		RowActions(
			RowAction("larry").
				Callback(
					func(ctx *ctxTable.TableRowAction[databaseModels.User]) error {
						logger.Warn("In lammmmoo!")
						logger.Debug("%v", ctx.Model.Name)
						return nil
					},
				).
				Label("").
				Style(buttonConfig.ButtonStyleGhost).
				Icon(icons.Album).
				HiddenFn(func(ctx *ctxTable.TableRowAction[databaseModels.User]) bool {
					logger.Warn("In here! %v", ctx.Model)
					if strings.Contains(ctx.Model.Name, "Jane") {
						return true
					}
					return false
				}).
				RequiresConfirmation().ConfirmationMessage("Hey! Are you sure you want to do this?").
				ConfirmationTitleFn(func(ctx *ctxTable.TableRowAction[databaseModels.User]) string {
					return fmt.Sprintf("Are you sure you want to %s?", ctx.Model.Name)
				}),
			RowAction("aaa").
				Callback(
					func(ctx *ctxTable.TableRowAction[databaseModels.User]) error {
						logger.Warn("In here!")
						logger.Debug("%v", ctx.Model.Name)
						return nil
					},
				).Label("Action Whatever").Icon(icons.Album),
		)
}

func userResourceForm() *UserForm {
	driver := gormdriver.Get[databaseModels.User]()
	return Form(driver).
		SchemaColumnsFixed(1).
		Schema(
			FormCard("Personal Information").
				DescriptionFn(func(ctx *ctxForm.Field[databaseModels.User]) string {
					if ctx.Model == nil {
						return "A user's personal information"
					}
					return fmt.Sprintf("This is the personal information for %s", ctx.Model.Name)
				}).
				SchemaColumnsFixed(2).
				Aside().
				Schema(
					FormInput("Name").
						ColumnSpanFixed(1).
						Label("Full Name").
						Required().
						PrefixIcon(icons.User),
					FormInput("Email").
						ColumnSpanFixed(1).
						Label("Email Address").
						Required().
						PrefixIcon(icons.Mail).
						ModeEmail().
						Email(),
					FormSelect("Roles").
						Label("Roles").
						Multiple().
						Searchable().
						Options([]collections.Pair[string, string]{
							{Key: "admin", Value: "Admin"}, {Key: "user", Value: "User"}}).
						ColumnSpanFixed(1),
					FormInput("Password").Password().Label("Password").
						RequiredFn(func(ctx *ctxForm.Field[databaseModels.User]) bool { return ctx.GetRecordID() == "" }),
				),
			FormCard("Profile Picture").
				Description("Upload a profile picture").
				StartCollapsed().
				CollapseMinPx(0).
				Schema(
					FormFileUpload("ProfilePictureURL", uploads.Driver()).Path("users").MaxSizeBytes(uploads.MaxFileBytes).AllowedMIMETypes([]string{"image/png", "image/jpeg", "image/webp"}),
				),
		)
}

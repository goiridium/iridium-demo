//go:generate go run github.com/iridiumgo/iridium/cmd/generate/resource -type=User -source=./database.go
package users

import (
	netContext "context"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/widget"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	config2 "github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"github.com/iridiumgo/iridium/core/table/filter"
	"gorm.io/gorm"
)

func NewUserResource() UserResource {
	batch.RegisterUserType[databaseModels.User]()

	gormDriver := drivers.NewGormDriver[databaseModels.User](database.DB)
	r := Resource("Users").
		Driver(gormDriver).
		Icon(icons.Users).
		Table(*UserResourceTable()).
		Form(*userResourceForm()).
		NavGroup("Resources")
	r.Pages(
		r.NewListPage().
			SubNavigable().
			Icon(icons.Hand).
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
		r.NewCreatePage().Icon(icons.Atom).SubNavigable(),
		r.NewEditPage(),
	)

	return r
}

func UserResourceTable() *UserTable {
	return Table("users").
		Driver(drivers.NewGormDriver[databaseModels.User](database.DB)).
		Columns(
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
			ImageColumn("ProfilePictureURL").
				Rounded().
				PathFn(
					func(ctx *context.TableCellContext[databaseModels.User]) string {
						if strings.Contains(ctx.Model.Name, "Jane") {
							return "https://avatars.githubusercontent.com/u/57464533?v=4&size=40"
						}
						return "https://picsum.photos/200/300"
					},
				),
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
				}).RequiresConfirmation().ConfirmationMessage("Hey! Are you sure you want to do this?").
				ConfirmationTitleFn(func(ctx *context.TableRowActionContext[databaseModels.User]) string {
					return fmt.Sprintf("Are you sure you want to %s?", ctx.Model.Name)
				}),
		)
}

func userResourceForm() *UserForm {
	options := collections.NewOrderedMap[string, string]()
	options.Set(
		"hello", "hello",
	)
	options.Set("bye", "bye")
	options.Set(
		"hi", "hi",
	)

	return Form().
		FixedColumn(4).
		Schema(
			FormCustom("see yah!").Component(
				templ.ComponentFunc(
					func(netCtx netContext.Context, w io.Writer) error {
						_, err := io.WriteString(
							w, "<button class='btn'>Hey! This is a custom cell!</button>",
						)
						return err
					},
				),
			),
			FormRange("range").Max(100).Min(0).Step(5),
			FormDateTime("hi").Multiple(),
			FormSwitch("switch").Live().AfterStateUpdated(
				func(state []string, ctx *context.FieldContext[databaseModels.User]) ([]string, error) {
					var checked bool
					if len(state) > 0 {
						checked = true
					}
					ctx.Set("name", fmt.Sprintf("%v", checked))

					return state, nil
				},
			),
			FormFileUpload("hello").Multiple(),

			components.NewTextAreaResolvable[databaseModels.User]("text-area").
				Live().
				AfterStateUpdated(
					func(state []string, ctx *context.FieldContext[databaseModels.User]) ([]string, error) {
						ctx.Set("name", state[0])
						return state, nil
					},
				),
			FormTextArea("text-area").Live().AfterStateUpdated(
				func(state []string, ctx *context.FieldContext[databaseModels.User]) ([]string, error) {
					ctx.Set("name", state[0])
					return state, nil
				},
			).Placeholder("Hey there, write a message").
				Rules(RuleDecimal(2)).Resizeable(),
			FormTabs("my-tabs").
				Tabs(
					FormTab("joe").
						PrefixText("24").
						Disabled().
						Schema(
							FormInput("hello"),
						),
					FormTab("harry").
						PostfixIcon(icons.Atom).
						Schema(
							FormRadio("efsfy").
								Options(options).
								Descriptions(
									map[string]string{
										"hello": "Hello there!",
										"bye":   "Bye there!",
										"hi":    "Hi there! We recommend this option!",
									},
								),
						),
				),
			FormInput("name").
				LabelFn(
					func(ctx FieldContext) string {
						return "name"
					},
				).
				PostfixIcon(icons.Star).
				// Live().
				Rules(
					RuleAscii(),
					RuleEndsWith("hi"),
				).
				AfterStateHydrated(
					func(state []string, ctx *context.FieldContext[databaseModels.User]) ([]string, error) {
						if len(state) > 0 {
							name := state[0]
							name = strings.ToLower(name)
							return []string{name}, nil
						}
						return state, nil

					},
				).
				DefaultValue("Joe").
				AfterStateUpdated(
					func(state []string, ctx *context.FieldContext[databaseModels.User]) ([]string, error) {
						if len(state) == 0 {
							return state, nil
						}
						val := strings.ToLower(state[0])
						ctx.Set("./personal-info/name", val)
						// ctx.Set("joe", "bye")
						return []string{val}, nil
					},
				),
			FormSelect("joe").SearchResultsUsing(
				func(ctx *context.FieldContext[databaseModels.User], search string) (collections.IOrderedMap[string, string], error) {
					var users []databaseModels.User

					// Query the first 20 users whose email contains the search term
					if err := database.DB.
						Model(&databaseModels.User{}).
						Where("name LIKE ?", "%"+search+"%").
						Limit(20).
						Find(&users).Error; err != nil {
						// Optionally log/handle the error and return empty options
						return collections.NewOrderedMap[string, string](), nil
					}
					// Create an ordered map to guarantee option order
					userPairs := make([]collections.Pair[string, string], len(users))
					for _, user := range users {
						userPairs = append(
							userPairs, collections.Pair[string, string]{
								// We'll use their name as the key. The Value can changed to anything for display purposes.
								// We're captializaing their names as an example.
								Key: user.Name, Value: strings.ToUpper(user.Name),
							},
						)
					}

					return collections.NewOrderedMapFromPairs(userPairs), nil
				},
			).
				AfterStateUpdated(
					func(state []string, ctx *context.FieldContext[databaseModels.User]) ([]string, error) {
						logger.Warn("In here!")
						ctx.Set("name", state[0])
						return state, nil
					},
				).Live(),
			FormInput("email").
				Label("Whatever").
				Required().
				Live().
				AfterStateHydrated(
					func(state []string, ctx FieldContext) ([]string, error) {
						val, err := ctx.Get("name")
						if err != nil {
							return state, nil
						}
						return []string{val}, nil
					},
				).
				AfterStateUpdated(
					func(state []string, ctx FieldContext) ([]string, error) {
						ctx.Set("name", state[0])
						return state, nil
					},
				),
			FormInput("aaaaa").DefaultValue("Hello!"),
			FormSection("section").Schema(
				FormInput("name").DefaultValue("Hello!"),
			).SchemaColumns(2).ColumnsFixed(4),
			FormRadio("efsfy").
				Options(options).
				Grouped().
				Descriptions(
					map[string]string{
						"hello": "Hello there!",
						"bye":   "Bye there!",
						"hi":    "Hi there! We recommend this option!",
					},
				),
			FormGrid("personal-info").Schema(
				FormInput("name").DefaultValue("Hello!"),
				FormInput("email").LabelFn(
					func(ctx FieldContext) string {
						val, err := ctx.Get("name")
						if err != nil {
							return "Joe"
						}
						return val
					},
				).AfterStateUpdated(
					func(state []string, ctx FieldContext) ([]string, error) {

						_, err := ctx.Get("name")
						if err != nil {
							logger.Assert(err.Error())
							return state, nil
						}
						err = ctx.Set("../name", state[0])
						if err != nil {
							logger.Assert(err.Error())
							return nil, err
						}

						return state, nil
					},
				).Live(),
				FormInput("larry").DefaultValueFn(
					func(ctx *context.FieldContext[databaseModels.User]) string {
						return "WHHADHAHDS"
					},
				).AfterStateUpdated(
					func(state []string, ctx *context.FieldContext[databaseModels.User]) ([]string, error) {
						ctx.Set("./hi/hey", state[0])
						return state, nil
					},
				).Live(),
				FormGrid("hi").Schema(
					FormInput("hey"),
				),
			).SetFixedColumns(1),
		).
		AfterSave(
			func(data url.Values, ctx *context.FormSubmitContext[databaseModels.User]) error {
				data["email"] = []string{"<EMAIL>"}
				return nil
			},
		)
}

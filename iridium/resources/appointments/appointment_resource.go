//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Appointment -source=./database/database.go

package appointments

import (
	"fmt"
	"strings"

	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"github.com/iridiumgo/iridium/core/table/filter"
	"gorm.io/gorm"
)

func GetAppointmentResource() AppointmentResource {
	gormDriver := drivers.NewGormDriver[databaseModels.Appointment](database.DB)
	r := Resource("Appointments").
		Driver(gormDriver).
		Icon(icons.Calendar).
		NavGroup("Resources")
	r.Pages(
		viewPage(),
		listPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func GetAppointmentTable() *AppointmentTable {
	gormDriver := drivers.NewGormDriver[databaseModels.Appointment](database.DB)

	return Table("appointments").
		Driver(gormDriver).
		ClickUrlFn(func(ctx *context.TableRowContext[databaseModels.Appointment]) string {
			return "/admin/appointments/" + fmt.Sprint(ctx.Model.ID) + "/view"
		}).
		Columns(
			TextColumn("Title").Searchable(),
			TextColumn("StartTime").
				StateFn(func(value string, ctx *context.TableCellContext[databaseModels.Appointment]) string {
					return value[:10]
				}),
			TextColumn("EndTime").
				StateFn(func(value string, ctx *context.TableCellContext[databaseModels.Appointment]) string {
					return value[:10]
				}),
			BadgeColumn("Status").
				VariantFn(func(ctx *context.TableCellContext[databaseModels.Appointment]) config.BadgeVariant {
					logger.Warn(ctx.Value)
					if ctx.Value == "scheduled" {
						return config.BadgeDestructive
					}
					if ctx.Value == "completed" {
						return config.BadgePrimary
					}
					return config.BadgeDefault
				}),
		).Filters(
		filter.NewTabFilterConcrete[databaseModels.Appointment]("status").
			GormQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
				query.Where("status = ?", ctx.Value)
			}).Tabs(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
			{"scheduled", "Scheduled"},
			{"completed", "Completed"},
			{"cancelled", "Cancelled"},
		})).AboveTable(),
		filter.NewDateFilterConcrete[databaseModels.Appointment]("start_date").
			Label("Start Date Above").
			Placeholder("Select a date").
			GormQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
				query.Where("start_time >= ?", ctx.Value)
			}),
	)
}

func GetAppointmentForm() *AppointmentForm {
	return Form("appointment").
		Driver(drivers.NewGormDriver[databaseModels.Appointment](database.DB)).
		FixedColumn(2).
		Schema(
			FormCard("info").
				Label("Info").
				Description("Set the information for your appointment.").
				SchemaColumnsFixed(2).
				Collapsable().
				Schema(
					FormInput("Title").
						ColumnSpanFixed(1).
						Live().
						Rules(
							RuleRequired(),
							RuleMaxCount(10),
						).
						AfterStateUpdated(func(state []string, ctx *context.FieldContext[databaseModels.Appointment]) ([]string, error) {
							ctx.Set("Description", "Title updated to: "+state[0])
							return state, nil
						}),
					FormSelect("Status").
						ColumnSpanFixed(1).
						Label("Status").
						Searchable().
						Live().
						AfterStateUpdated(func(state []string, ctx *context.FieldContext[databaseModels.Appointment]) ([]string, error) {
							ctx.Set("../options/status/status", state[0])
							return state, nil
						}).
						Options(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
							{"scheduled", "Scheduled"},
							{"completed", "Completed"},
							{"cancelled", "Cancelled"},
						})),

					FormSelect("UserID").
						Label("Owner").
						Searchable().
						OptionLabelFromValue(func(ctx *context.FieldContext[databaseModels.Appointment], value string) (string, error) {
							var user databaseModels.User
							database.DB.Find(&user, value)
							return user.Name, nil
						}).
						SearchResultsUsing(func(ctx *context.SelectSearchContext) (collections.IOrderedMap[string, string], error) {
							var users []databaseModels.User
							dbQuery := database.DB.Limit(50)

							// Only filter by search if it's not empty
							if strings.TrimSpace(ctx.Search) != "" {
								dbQuery = dbQuery.Where("name LIKE ?", "%"+ctx.Search+"%")
							}

							err := dbQuery.Find(&users).Error
							if err != nil {
								return nil, err
							}

							// Create the ordered map
							results := collections.NewOrderedMap[string, string]()
							for _, u := range users {
								results.Set(fmt.Sprint(u.ID), u.Name)
							}

							return results, nil
						}),

					FormTextArea("Description").
						Resizeable().
						Placeholder("Enter a description").
						ColumnSpanFull(),
				),

			FormCard("dates").
				Label("Dates").
				Description("Set the dates for your appointment.").
				SchemaColumnsFixed(2).
				Collapsable().
				StartCollapsed().
				CollapseMinPx(30).
				Schema(
					FormDateTime("StartTime").
						ColumnSpanFixed(1).
						Label("Start Time"),
					FormDateTime("EndTime").
						ColumnSpanFixed(1).
						Label("End Time"),
					FormDateTime("BlackoutTime").
						ColumnSpanFull().
						Label("Blackout Time").
						Range(),
				),
			FormTabs("options").
				Aside().
				Tabs(
					FormTab("status").
						Title("Status").
						PrefixIcon(icons.SquaresExclude).
						Schema(
							FormRadio("status").
								Label("Status").
								Options(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
									{"scheduled", "Scheduled"},
									{"completed", "Completed"},
									{"cancelled", "Cancelled"},
								})).
								Descriptions(
									map[string]string{
										"scheduled": "Scheduled for the future",
										"completed": "Completed your task!",
										"cancelled": "Task was cancelled.",
									},
								),
						),
					FormTab("files").
						PrefixText("24").
						Schema(
							FormFileUpload("related_files"),
						),
				),
		)
}

//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Appointment -source=./database/database.go -driver=gorm

package appointments

import (
	"fmt"
	"strings"

	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"github.com/iridiumgo/iridium/view/icon/icons"
	"gorm.io/gorm"
)

func GetAppointmentResource() AppointmentResource {
	return Resource("Appointments").
		Driver(GetDriver()).
		Icon(icons.Calendar).
		NavGroup("Resources").
		Pages(
			viewPage(),
			listPage(),
			NewEditPage(),
			NewCreatePage(),
		)
}

func GetAppointmentTable() *AppointmentTable {
	return Table(GetDriver()).
		ClickUrlFn(func(ctx *ctxDriver.TableRow[databaseModels.Appointment]) string {
			return "/admin/appointments/" + fmt.Sprint(ctx.Model.ID) + "/view"
		}).
		Columns(
			TextColumn("Title").Searchable(),
			TextColumn("StartTime").
				StateFn(func(value string, ctx *ctxDriver.TableCell[databaseModels.Appointment]) string {
					return value[:10]
				}),
			TextColumn("EndTime").
				StateFn(func(value string, ctx *ctxDriver.TableCell[databaseModels.Appointment]) string {
					return value[:10]
				}),
			BadgeColumn("Status").
				VariantFn(func(ctx *ctxDriver.TableCell[databaseModels.Appointment]) config.BadgeVariant {
					if ctx.Value == "scheduled" {
						return config.BadgeDestructive
					}
					if ctx.Value == "completed" {
						return config.BadgePrimary
					}
					return config.BadgeDefault
				}),
		).Filters(
		//filter.NewTabFilterConcrete[databaseModels.Appointment]("status").
		//	GormQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
		//		query.Where("status = ?", ctx.Value)
		//	}).Tabs(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
		//	{"scheduled", "Scheduled"},
		//	{"completed", "Completed"},
		//	{"cancelled", "Cancelled"},
		//})).AboveTable(),
		TimeFilter("start_date").
			Label("Start Date Above").
			//Placeholder("Select a date").
			Query(func(query *gorm.DB, ctx *ctxTable.FilterQuery) {
				query.Where("start_time >= ?", ctx.Value)
			}),
	)
}

func GetDriver() *gormdriver.GormDriver[databaseModels.Appointment] {
	return gormdriver.Get[databaseModels.Appointment]()
}

func GetAppointmentForm() *AppointmentForm {
	return Form(GetDriver()).
		FixedColumns(2).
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
						Required().
						MaxLength(10).
						AfterStateUpdated(func(state string, ctx *ctxPage.Field[databaseModels.Appointment]) (string, error) {
							ctx.Set("Description", "Title updated to: "+state)
							return state, nil
						}),
					FormSelect("Status").
						ColumnSpanFixed(1).
						Label("Status").
						Searchable().
						Live().
						AfterStateUpdated(func(state string, ctx *ctxPage.Field[databaseModels.Appointment]) (string, error) {
							ctx.Set("../options/status/status", state)
							return state, nil
						}).
						Options([]collections.Pair[string, string]{
							{"scheduled", "Scheduled"},
							{"completed", "Completed"},
							{"cancelled", "Cancelled"},
						}),

					FormSelect("UserID").
						Label("Owner").
						Searchable().
						OptionLabelFromValue(func(ctx *ctxPage.Field[databaseModels.Appointment], value string) (string, error) {
							var user databaseModels.User
							databaseModels.DB.Find(&user, value)
							return user.Name, nil
						}).
						SearchResultsUsing(func(ctx *context.SelectSearch) (collections.IOrderedMap[string, string], error) {
							var users []databaseModels.User
							dbQuery := databaseModels.DB.Limit(50)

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
					FormTime("StartTime").
						ColumnSpanFixed(1).
						Label("Start Time"),
					FormTime("EndTime").
						ColumnSpanFixed(1).
						Label("End Time"),
					FormTime("BlackoutTime").
						ColumnSpanFull().
						Label("Blackout Time").
						Range(),
				),
			FormTabs("options").
				Aside().
				Schema(
					FormTab("status").
						Title("Status").
						PrefixIcon(icons.SquaresExclude).
						Schema(
							FormRadio("status").
								Label("Status").
								Options([]collections.Pair[string, string]{
									{"scheduled", "Scheduled"},
									{"completed", "Completed"},
									{"cancelled", "Cancelled"},
								}).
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

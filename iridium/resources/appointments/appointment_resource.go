//go:generate go run github.com/iridiumgo/iridium/cmd/generate/resource -type=Appointment -source=./database/database.go
package appointments

import (
	"fmt"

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
		Table(GetAppointmentTable()).
		Form(GetAppointmentForm()).
		NavGroup("Resources")
	r.Pages(
		r.NewListPage().
			Icon(icons.CalendarClock).
			Title("Appointments").
			Description("Your appointments"),
		r.NewViewPage(),
		r.NewCreatePage().
			Icon(icons.Pencil).
			Title("Create Appointment").
			SubNavigable(),
		r.NewEditPage(),
	)
	return r
}

func GetAppointmentTable() AppointmentTable {
	return *Table("appointments").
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

func GetAppointmentForm() AppointmentForm {
	return *Form().
		Schema(
			FormInput("Title").
				Live().
				Rules(
					RuleRequired(),
					RuleMaxLength(10),
				).
				AfterStateUpdated(func(state []string, ctx *context.FieldContext[databaseModels.Appointment]) ([]string, error) {
					ctx.Set("Description", "Title updated to: "+state[0])
					return state, nil
				}),
			FormTextArea("Description"),
			FormGrid("dates").SetFixedColumns(2).Schema(
				FormDateTime("StartTime").Label("Start Time"),
				FormDateTime("EndTime").Label("End Time"),
			),
			FormTabs("options").
				Tabs(

					FormTab("status").
						Title("Status").
						PrefixIcon(icons.SquaresExclude).
						Schema(
							FormRadio("Status").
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

//go:generate go run github.com/iridiumgo/iridium/cmd/generate/resource -type=Appointment -source=./database/database.go
package appointments

import (
	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/resources/appointments/widgets"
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
			HeaderWidgets(
				widgets.NewAppointmentStats(),
			).
			Icon(icons.CalendarClock).
			Title("Appointments").
			Description("Your appointments"),
	)
	return r
}

func GetAppointmentTable() AppointmentTable {
	return *Table("appointments").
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
	return *Form()
}

//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Appointment -source=./database/database.go

package appointments

import (
	"fmt"
	"strings"

	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/uploads"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	badgeConfig "github.com/iridiumgo/iridium/core/table/column/components/config"
	"gorm.io/gorm"
)

func GetAppointmentResource() AppointmentResource {
	driver := gormdriver.Get[databaseModels.Appointment]()
	return Resource("Appointments").
		Driver(driver).
		NavigationIcon(icons.Calendar).
		NavigationGroup("Resources").
		Pages(
			listPage(),
			viewPage(),
			NewEditPage(),
			NewCreatePage(),
		)
}

func GetAppointmentTable() *AppointmentTable {
	tableDriver := gormdriver.Get[databaseModels.Appointment]().
		WithFilter("start_date", func(query *gorm.DB, f driver.Filter) *gorm.DB {
			return query.Where("start_time >= ?", f.Get())
		})
	return Table(tableDriver).PerPage([]uint{10, 25, 50}).
		ClickURLFn(func(ctx *ctxDriver.TableRow[databaseModels.Appointment]) string {
			return "/admin/appointments/" + fmt.Sprint(ctx.Model.ID) + "/view"
		}).
		Columns(
			TextColumn("Title").Searchable().Sortable(),
			TextColumn("StartTime").Sortable().
				StateFn(func(value string, ctx *ctxDriver.TableCell[databaseModels.Appointment]) string {
					return ctx.Model.StartTime.Format("2006-01-02 15:04")
				}),
			TextColumn("EndTime").Sortable().
				StateFn(func(value string, ctx *ctxDriver.TableCell[databaseModels.Appointment]) string {
					return ctx.Model.EndTime.Format("2006-01-02 15:04")
				}),
			BadgeColumn("Status").
				VariantFn(func(ctx *ctxDriver.TableCell[databaseModels.Appointment]) badgeConfig.BadgeVariant {
					if ctx.Value == "scheduled" {
						return badgeConfig.BadgeDestructive
					}
					if ctx.Value == "completed" {
						return badgeConfig.BadgePrimary
					}
					return badgeConfig.BadgeDefault
				}),
		).Filters(
		TimeFilter("start_date").
			Label("Start Date Above"),
	)
}

func GetAppointmentForm() *AppointmentForm {
	driver := gormdriver.Get[databaseModels.Appointment]()
	return Form(driver).
		Schema(
			FormCard("info").
				Label("Info").
				Description("Set the information for your appointment.").
				SchemaColumnsFixed(2).
				StartCollapsed().
				Schema(
					FormInput("Title").
						ColumnSpanFixed(1).
						Live().
						Required().
						MaxLength(128).
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[databaseModels.Appointment]) (string, error) {
							return state, Set(ctx, "Description", "Title updated to: "+state)
						}),
					FormSelect("UserID").
						Label("Owner").
						Required().
						Searchable().
						OptionLabelFromValue(func(ctx *ctxForm.Field[databaseModels.Appointment], value string) (string, error) {
							var user databaseModels.User
							if value == "" {
								return "", nil
							}
							err := databaseModels.DB.First(&user, "id = ?", value).Error
							return user.Name, err
						}).
						SearchResultsUsing(func(ctx *ctxForm.SelectSearch) ([]collections.Pair[string, string], error) {
							var users []databaseModels.User
							dbQuery := databaseModels.DB.Limit(50)

							if strings.TrimSpace(ctx.Search) != "" {
								dbQuery = dbQuery.Where("name LIKE ?", "%"+ctx.Search+"%")
							}

							err := dbQuery.Find(&users).Error
							if err != nil {
								return nil, err
							}

							results := make([]collections.Pair[string, string], 0, len(users))
							for _, u := range users {
								results = append(results, collections.Pair[string, string]{
									Key:   fmt.Sprint(u.ID),
									Value: u.Name,
								})
							}

							return results, nil
						}),

					FormTextArea("Description").
						Resizable().
						Placeholder("Enter a description").
						ColumnSpanFull(),
				),

			FormCard("dates").
				Label("Dates").
				Description("Set the dates for your appointment.").
				SchemaColumnsFixed(2).
				StartCollapsed().
				CollapseMinPx(30).
				Schema(
					FormTime("StartTime").
						ShowTime().Time24Hr().
						ColumnSpanFixed(1).
						Label("Start Time").Required(),
					FormTime("EndTime").
						ShowTime().Time24Hr().
						ColumnSpanFixed(1).
						Label("End Time").Required(),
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
							FormRadio("Status").
								Required().DefaultValue("scheduled").Live().
								Label("Status").
								Options([]collections.Pair[string, string]{
									{Key: "scheduled", Value: "Scheduled"},
									{Key: "completed", Value: "Completed"},
									{Key: "cancelled", Value: "Cancelled"},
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
							FormFileUpload("RelatedFiles", uploads.Driver()).Path("appointments").MaxSizeBytes(uploads.MaxFileBytes),
						),
				),
		)
}

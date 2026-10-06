//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Appointment -source=./database/database.go

package appointments

import (
	"fmt"
	"strings"
	"time"

	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/uploads"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/notification"
	badgeConfig "github.com/iridiumgo/iridium/core/table/column/components/config"
	"gorm.io/gorm"
)

func GetAppointmentResource() AppointmentResource {
	driver := gormdriver.Get[databaseModels.Appointment]()
	return Resource("Appointments").
		Driver(driver).
		NavigationIcon(icons.Calendar).
		NavigationGroup("Demo").
		NavigationOrder(3).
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
		}).
		WithFilter("status", func(query *gorm.DB, f driver.Filter) *gorm.DB {
			return query.Where("status = ?", f.Get())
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
						return badgeConfig.BadgePrimary
					}
					if ctx.Value == "completed" {
						return badgeConfig.BadgeSecondary
					}
					return badgeConfig.BadgeDefault
				}),
		).
		Filters(
			TabFilter("status").AboveTable().Tabs([]collections.Pair[string, string]{
				{Key: "scheduled", Value: "Scheduled"},
				{Key: "completed", Value: "Completed"},
				{Key: "cancelled", Value: "Cancelled"},
			}),
			TimeFilter("start_date").Label("Starting after"),
		).
		RowActions(
			RowAction("complete").Label("Mark completed").Icon(icons.Check).
				HiddenFn(func(ctx *ctxTable.TableRowAction[databaseModels.Appointment]) bool {
					return ctx.Model.Status != "scheduled"
				}).
				Callback(func(ctx *ctxTable.TableRowAction[databaseModels.Appointment]) error {
					if ctx.Model.Status != "scheduled" {
						return fmt.Errorf("only scheduled appointments can be completed")
					}
					ctx.Model.Status = "completed"
					if _, err := gormdriver.Get[databaseModels.Appointment]().Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.RefreshTable()
					notification.New("Completed " + ctx.Model.Title).Type(notification.Success).Send(ctx)
					return nil
				}),
			RowAction("edit").Label("Edit").Icon(icons.Pencil).
				Callback(func(ctx *ctxTable.TableRowAction[databaseModels.Appointment]) error {
					ctx.HXRedirect(fmt.Sprintf("/appointments/%d/edit", ctx.Model.ID))
					return nil
				}),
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
				Schema(
					FormInput("Title").
						ColumnSpanFixed(1).
						Live().
						Required().
						MaxLength(128).
						Description("Live example: changing the title fills in empty meeting notes.").
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[databaseModels.Appointment]) (string, error) {
							description, err := ctx.Get("Description")
							if err != nil {
								return state, err
							}
							if description == "" || strings.HasPrefix(description, "Title updated to: ") {
								return state, Set(ctx, "Description", "Title updated to: "+state)
							}
							return state, nil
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
						DefaultValue("").
						Resizable().
						Placeholder("Enter a description").
						ColumnSpanFull(),
				),

			FormCard("dates").
				Label("Dates").
				Description("Set the dates for your appointment.").
				SchemaColumnsFixed(2).
				Schema(
					FormTime("StartTime").
						ShowTime().Time24Hr().
						ColumnSpanFixed(1).
						Label("Start Time").Required(),
					FormTime("EndTime").
						ShowTime().Time24Hr().
						ColumnSpanFixed(1).
						Label("End Time").Required().
						DateAfterFn(func(ctx *ctxForm.Field[databaseModels.Appointment]) (time.Time, bool) {
							start, err := Get[time.Time](ctx, "StartTime")
							return start, err == nil && !start.IsZero()
						}),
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
						Title("Files").PrefixIcon(icons.Paperclip).
						Schema(
							FormFileUpload("RelatedFiles", uploads.Driver()).Path("appointments").MaxSizeBytes(uploads.MaxFileBytes),
						),
				),
		)
}

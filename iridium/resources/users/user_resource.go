//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=User -source=./database/database.go

package users

import (
	"fmt"
	"strings"

	databaseModels "github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/uploads"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	badgeConfig "github.com/goiridium/iridium/core/table/column/columns/config"
	"gorm.io/gorm"
)

func NewUserResource() UserResource {
	r := Resource("Team").
		NavIcon(icons.UsersRound).
		NavGroup("Administration").
		NavOrder(1)
	r.Pages(
		listPage(),
		viewPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func UserResourceTable() *UserTable {
	tableDriver := gormdriver.New[databaseModels.User](databaseModels.DB).
		WithFilter("role", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			switch filter.Get() {
			case "admin", "staff":
				return query.Where("roles LIKE ?", `%"`+filter.Get()+`"%`)
			default:
				return query.Where("1 = 0")
			}
		}).
		WithFilter("name", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			return query.Where("name LIKE ?", "%"+filter.Get()+"%")
		}).
		WithFilter("created_before", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			return query.Where("created_at <= ?", filter.Get())
		})
	return Table(tableDriver).
		PerPage(10, 25, 50).
		Columns(
			ImageColumn("ProfilePictureURL").
				Label("Photo").
				Rounded().
				StateFn(func(value string, ctx *ctxdriver.TableCell[databaseModels.User]) (string, error) {
					return uploads.Image("users", value, ctx.Model.Artwork), nil
				}),
			TextColumn("Name").
				Searchable().
				Sortable(),
			TextColumn("Email").
				Searchable().
				Sortable().
				ClickToCopy(),
			BadgeColumn("Roles").
				Label("Roles").
				Variant(badgeConfig.BadgeOutline).
				StateFn(func(value string, ctx *ctxdriver.TableCell[databaseModels.User]) (string, error) {
					return strings.Join(ctx.Model.Roles, ", "), nil
				}),
			TextColumn("CreatedAt").
				Label("Created").
				Sortable().
				StateFn(func(value string, ctx *ctxdriver.TableCell[databaseModels.User]) (string, error) {
					return ctx.Model.CreatedAt.Format("2006-01-02"), nil
				}),
		).
		ClickURLFn(func(ctx *ctxdriver.TableRow[databaseModels.User]) (string, error) {
			return fmt.Sprintf("/admin/team/%d/view", ctx.Model.ID), nil
		}).
		Filters(
			TabFilter("role").
				AboveTable().
				Tabs([]collections.Pair[string, string]{
					{Key: "admin", Value: "Administrators"},
					{Key: "staff", Value: "Staff"},
				}),
			TextFilter("name").
				Label("Name contains"),
			TimeFilter("created_before").
				Label("Created before"),
		).
		RowActions(
			RowAction("edit").
				Label("Edit").
				Icon(icons.Pencil).
				Authorize(auth.AllowWhen(func(ctx *ctxtable.TableRowAction[databaseModels.User]) bool {
					return databaseModels.IsAdminContext(ctx)
				})).
				Callback(func(ctx *ctxtable.TableRowAction[databaseModels.User]) error {
					ctx.Redirect(fmt.Sprintf("/team/%d/edit", ctx.Model.ID))
					return nil
				}),
		)
}

func userResourceForm() *UserForm {
	driver := gormdriver.New[databaseModels.User](databaseModels.DB)
	return Form(driver).
		SchemaColumnsFixed(1).
		Schema(
			FormCard("Personal Information").
				DescriptionFn(func(ctx *ctxform.Field[databaseModels.User]) (string, error) {
					if ctx.Model == nil {
						return "A user's personal information", nil
					}
					return fmt.Sprintf("This is the personal information for %s", ctx.Model.Name), nil
				}).
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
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
							{Key: "admin", Value: "Administrator"}, {Key: "staff", Value: "Staff"}}).
						ColumnSpanFixed(1),
					FormInput("Password").
						Password().
						Label("Password").
						Description("Leave blank when editing to keep the current password.").
						RequiredFn(func(ctx *ctxform.Field[databaseModels.User]) (bool, error) { return ctx.GetRecordID() == "", nil }),
				),
			FormCard("Profile Picture").
				Description("Upload a profile picture").
				StartCollapsed().
				CollapseMinPx(0).
				Schema(
					FormFileUpload("ProfilePictureURL", uploads.Driver()).
						Path("users").
						MaxSizeBytes(uploads.MaxFileBytes).
						AllowedMIMETypes([]string{"image/png", "image/jpeg", "image/webp"}),
				),
		)
}

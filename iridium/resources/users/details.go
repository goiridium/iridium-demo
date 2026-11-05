package users

import (
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/uploads"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/field/display"
)

// userDetails is a team member's profile in display fields. Roles is a
// slice, so it shows as one badge per role.
func userDetails() *UserForm {
	return Form(gormdriver.Get[database.User]()).
		SchemaColumns(map[string]int{"xs": 1, "lg": 3}).
		Schema(
			FormCard("profile").Label("Profile").
				ColumnSpan(map[string]int{"xs": 1, "lg": 2}).
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					DisplayText("Name").Label("Full name"),
					DisplayText("Email").Label("Email address").Copyable().
						URL(func(value string, _ *ctxForm.Field[database.User]) string { return "mailto:" + value }),
					DisplayBadge("Roles").
						Format(func(value string, _ *ctxForm.Field[database.User]) string {
							return map[string]string{"admin": "Administrator", "staff": "Staff"}[value]
						}).
						IconFn(func(value string, _ *ctxForm.Field[database.User]) *icon.Icon {
							if value == "admin" {
								return icons.ShieldCheck
							}
							return icons.User
						}).
						VariantFn(func(value string, _ *ctxForm.Field[database.User]) display.BadgeVariant {
							if value == "admin" {
								return display.BadgePrimary
							}
							return display.BadgeOutline
						}).
						Placeholder("No roles"),
					DisplayText("CreatedAt").Label("Joined").Date(),
				),
			FormCard("picture").Label("Profile picture").
				Schema(
					DisplayImage("ProfilePictureURL").Label("").Size("xl").Circular().
						State(func(ctx *ctxForm.Field[database.User]) string {
							u, err := ctx.Record()
							if err != nil || u == nil {
								return ""
							}
							return uploads.Image("users", u.ProfilePictureURL, u.Artwork)
						}),
				),
		)
}

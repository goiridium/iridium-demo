package users

import (
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/uploads"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/display"
)

// userDetails is a team member's profile in display fields. Roles is a
// slice, so it shows as one badge per role.
func userDetails() *UserForm {
	return Form(gormdriver.New[database.User](database.DB)).
		SchemaColumns(map[string]int{"xs": 1, "lg": 3}).
		Schema(
			FormCard("profile").
				Label("Profile").
				ColumnSpan(map[string]int{"xs": 1, "lg": 2}).
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					DisplayText("Name").
						Label("Full name"),
					DisplayText("Email").
						Label("Email address").
						Copyable().
						URLFn(func(value string, _ *ctxform.Field[database.User]) (string, error) { return "mailto:" + value, nil }),
					DisplayBadge("Roles").
						FormatFn(func(value string, _ *ctxform.Field[database.User]) (string, error) {
							return map[string]string{"admin": "Administrator", "staff": "Staff"}[value], nil
						}).
						IconFn(func(value string, _ *ctxform.Field[database.User]) (*icon.Icon, error) {
							if value == "admin" {
								return icons.ShieldCheck, nil
							}
							return icons.User, nil
						}).
						VariantFn(func(value string, _ *ctxform.Field[database.User]) (display.BadgeVariant, error) {
							if value == "admin" {
								return display.BadgePrimary, nil
							}
							return display.BadgeOutline, nil
						}).
						Placeholder("No roles"),
					DisplayText("CreatedAt").
						Label("Joined").
						Date(),
				),
			FormCard("picture").
				Label("Profile picture").
				Schema(
					DisplayImage("ProfilePictureURL").
						Label("").
						Size("xl").
						Circular().
						StateFn(func(ctx *ctxform.Field[database.User]) (string, error) {
							u, err := ctx.Record()
							if err != nil || u == nil {
								return "", nil
							}
							return uploads.Image("users", u.ProfilePictureURL, u.Artwork), nil
						}),
				),
		)
}

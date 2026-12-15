//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Supplier -source=./database/database.go

package suppliers

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/widgets"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/rules"
	badgeConfig "github.com/goiridium/iridium/core/table/column/columns/config"
	"gorm.io/gorm"
)

func GetSupplierResource() SupplierResource {
	r := Resource("Suppliers").
		NavIcon(icons.Factory).
		NavGroup("Inventory").
		NavOrder(2)
	r.Pages(
		NewListPage(),
		NewViewPage(),
		NewEditPage(),
		NewCreatePage(),
	)
	return r
}

func GetSupplierTable() *SupplierTable {
	tableDriver := gormdriver.New[database.Supplier](database.DB).
		WithFilter("preferred", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if filter.Get() != "true" {
				return query
			}
			return query.Where("preferred = ?", true)
		}).
		WithFilter("min_rating", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			rating, err := strconv.Atoi(filter.Get())
			if err != nil {
				return query
			}
			return query.Where("rating >= ?", rating)
		}).
		WithFilter("country", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			if len(filter.GetAll()) == 0 {
				return query
			}
			return query.Where("country IN ?", filter.GetAll())
		})
	return Table(tableDriver).
		PerPage(10, 25).
		ActiveSortingLabels().
		ClickURLFn(func(ctx *ctxdriver.TableRow[database.Supplier]) (string, error) {
			return fmt.Sprintf("/admin/suppliers/%d/view", ctx.Model.ID), nil
		}).
		Columns(
			CustomColumn("Name").
				Label("Supplier").
				Sortable().
				Searchable().
				ComponentFn(func(ctx *ctxdriver.TableCell[database.Supplier]) (templ.Component, error) {
					return supplierChip(ctx.Model), nil
				}),
			TextColumn("Country").
				Sortable().
				Searchable(),
			BadgeColumn("LeadTimeDays").
				Label("Lead time").
				Sortable().
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Supplier]) (string, error) {
					return fmt.Sprintf("%d days", ctx.Model.LeadTimeDays), nil
				}).
				VariantFn(func(ctx *ctxdriver.TableCell[database.Supplier]) (badgeConfig.BadgeVariant, error) {
					if ctx.Model.LeadTimeDays > 21 {
						return badgeConfig.BadgeDestructive, nil
					}
					return badgeConfig.BadgeSecondary, nil
				}),
			CustomColumn("Rating").
				Sortable().
				ComponentFn(func(ctx *ctxdriver.TableCell[database.Supplier]) (templ.Component, error) {
					return ratingStars(ctx.Model.Rating), nil
				}),
			// The count reads the many-to-many join table for each row.
			TextColumn("Products").
				Label("Products").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Supplier]) (string, error) {
					return fmt.Sprint(len(database.SuppliedProductIDs(ctx.Request.Context(), ctx.Model.ID))), nil
				}),
			IconColumn("Preferred").
				Label("").
				IconFn(func(ctx *ctxdriver.TableCell[database.Supplier]) (*icon.Icon, error) {
					if ctx.Model.Preferred {
						return icons.BadgeCheck, nil
					}
					return nil, nil
				}).
				CellTooltipFn(func(ctx *ctxdriver.TableCell[database.Supplier]) (string, error) {
					if ctx.Model.Preferred {
						return "Preferred supplier", nil
					}
					return "", nil
				}),
		).
		Filters(
			SwitchFilter("preferred").
				Label("Preferred only").
				Pinned().
				Inline(),
			SelectFilter("min_rating").
				Label("Minimum rating").
				Options([]collections.Pair[string, string]{
					{Key: "3", Value: "3 stars and up"},
					{Key: "4", Value: "4 stars and up"},
					{Key: "5", Value: "5 stars"},
				}),
			SelectFilter("country").
				Label("Country").
				Multiple().
				Searchable().
				OptionsFn(func(ctx *ctxdriver.Column) ([]collections.Pair[string, string], error) {
					var countries []string
					database.DB.WithContext(ctx.Request.Context()).
						Model(&database.Supplier{}).
						Distinct().
						Order("country").
						Pluck("country", &countries)
					pairs := make([]collections.Pair[string, string], 0, len(countries))
					for _, c := range countries {
						pairs = append(pairs, collections.Pair[string, string]{Key: c, Value: c})
					}
					return pairs, nil
				}),
		).
		RowActions(
			RowAction("prefer").
				Label("").
				Tooltip("Mark or unmark as preferred. A preferred supplier needs a rating of 3 or more.").
				Ghost().
				Attributes(templ.Attributes{"aria-label": "Toggle preferred"}).
				Icon(icons.BadgeCheck).
				Callback(func(ctx *ctxtable.TableRowAction[database.Supplier]) error {
					if !ctx.Model.Preferred && ctx.Model.Rating < 3 {
						notification.New(ctx.Model.Name + " can't be preferred").
							Description("Preferred suppliers need a rating of 3 or more. Edit the supplier to change its rating.").
							Warning().
							Send(ctx)
						return nil
					}
					ctx.Model.Preferred = !ctx.Model.Preferred
					if _, err := gormdriver.New[database.Supplier](database.DB).
						Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					ctx.RefreshTable()
					state := "no longer preferred"
					if ctx.Model.Preferred {
						state = "now preferred"
					}
					notification.New(ctx.Model.Name + " is " + state).
						Success().
						Send(ctx)
					database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "stock", fmt.Sprintf("Marked %s as %s", ctx.Model.Name, state), fmt.Sprintf("/admin/suppliers/%d/view", ctx.Model.ID))
					return nil
				}),
			RowAction("edit").
				Label("").
				Tooltip("Edit this supplier").
				Ghost().
				Attributes(templ.Attributes{"aria-label": "Edit"}).
				Icon(icons.Pencil).
				Callback(func(ctx *ctxtable.TableRowAction[database.Supplier]) error {
					ctx.Redirect(fmt.Sprintf("/suppliers/%d/edit", ctx.Model.ID))
					return nil
				}),
		)
}

// GetSupplierForm validates as the user types: the lead time and rating
// describe their consequences, and the preferred switch is checked against the
// rating beside it.
func GetSupplierForm() *SupplierForm {
	return Form(gormdriver.New[database.Supplier](database.DB)).
		WarnOnUnsavedChanges().
		Schema(
			FormCard("profile").
				Label("Supplier").
				Description("Who we buy from, and how to reach them.").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					FormInput("Name").
						ColumnSpanFixed(1).
						Required().
						MaxLength(80).
						PrefixIcon(icons.Factory),
					FormInput("Email").
						ColumnSpanFixed(1).
						Label("Orders email").
						Required().
						Email().
						Live().
						PrefixIcon(icons.Mail).
						// Live uniqueness check: another supplier's address is rejected as you type.
						ValidateFn(func(ctx *ctxform.Field[database.Supplier]) error {
							email, _ := ctx.Get("Email")
							var taken int64
							query := database.DB.WithContext(ctx.Request.Context()).
								Model(&database.Supplier{}).
								Where("LOWER(email) = LOWER(?)", strings.TrimSpace(email))
							if id := ctx.GetRecordID(); id != "" {
								query = query.Where("id <> ?", id)
							}
							if query.Count(&taken); taken > 0 {
								return rules.NewValidationError("Another supplier already uses this email.")
							}
							return nil
						}),
					FormInput("Country").
						ColumnSpanFixed(1).
						Required().
						MaxLength(60).
						PrefixIcon(icons.Globe),
					FormInput("LeadTimeDays").
						ColumnSpanFixed(1).
						Label("Lead time (days)").
						Number().
						ModeNumeric().
						Required().
						MinValue(1).
						MaxValue(90).
						DefaultValueAs(7).
						Live().
						PrefixIcon(icons.Clock).
						DescriptionFn(func(ctx *ctxform.Field[database.Supplier]) (string, error) {
							days, err := ctx.GetAs[int]("LeadTimeDays")
							switch {
							case err != nil || days == 0:
								return "Days from order to delivery.", nil
							case days > 21:
								return fmt.Sprintf("⚠ Over three weeks. Keep about %d days of safety stock for this supplier's products.", days/2), nil
							case days <= 3:
								return "Fast turnaround: good for top-up orders.", nil
							default:
								return fmt.Sprintf("Order roughly %d days before stock runs out.", days+2), nil
							}
						}),
				),
			FormCard("relationship").
				Label("Relationship").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					FormRange("Rating").
						ColumnSpanFixed(1).
						Label("Rating").
						Min(1).
						Max(5).
						Step(1).
						DefaultValueAs(3).
						Live().
						DescriptionFn(func(ctx *ctxform.Field[database.Supplier]) (string, error) {
							rating, _ := ctx.GetAs[float64]("Rating")
							return strings.Repeat("★", int(rating)) + strings.Repeat("☆", 5-int(rating)) + ratingNote(int(rating)), nil
						}),
					FormSwitch("Preferred").
						ColumnSpanFixed(1).
						Label("Preferred supplier").
						Live().
						DescriptionFn(func(ctx *ctxform.Field[database.Supplier]) (string, error) {
							if rating, _ := ctx.GetAs[float64]("Rating"); rating < 3 {
								return "Needs a rating of 3 or more.", nil
							}
							return "Preferred suppliers are suggested first when receiving stock.", nil
						}).
						// Cross-field validation runs live whenever either field changes.
						ValidateFn(func(ctx *ctxform.Field[database.Supplier]) error {
							preferred, _ := ctx.GetAs[bool]("Preferred")
							rating, _ := ctx.GetAs[float64]("Rating")
							if preferred && rating < 3 {
								return rules.NewValidationError("A supplier rated below 3 can't be preferred.")
							}
							return nil
						}),
					FormColorPicker("Color").
						ColumnSpanFixed(1).
						Label("Label colour"),
					FormTextArea("Notes").
						ColumnSpanFull().
						Resizable(),
				),
			// A key-value field: ordered pairs saved as JSON in one column.
			// Every row needs a key, and a key can't repeat.
			FormCard("terms").
				Label("Trading terms").
				Description("Account number, payment, shipping: whatever was agreed. Drag a row to reorder.").
				Schema(
					FormKeyValue("Terms").
						Label("").
						KeyLabel("Term").
						ValueLabel("Agreed").
						KeyPlaceholder("e.g. Payment").
						ValuePlaceholder("e.g. Net 30").
						AddLabel("Add a term").
						Reorderable().
						MaxCount(12).
						KeyRules(rules.MaxLength(40)).
						ValueRules(rules.MaxLength(120)),
				),
		)
}

func ratingNote(rating int) string {
	switch {
	case rating <= 2:
		return "  Unreliable: check every delivery."
	case rating >= 5:
		return "  Excellent."
	default:
		return ""
	}
}

func supplierChip(s *database.Supplier) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, `<span class="demo-category-chip">`); err != nil {
			return err
		}
		if err := widgets.ColorDot(s.Color).Render(ctx, w); err != nil {
			return err
		}
		_, err := fmt.Fprintf(w, `<strong>%s</strong></span>`, templ.EscapeString(s.Name))
		return err
	})
}

func ratingStars(rating int) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		rating = max(0, min(rating, 5))
		_, err := fmt.Fprintf(w, `<span class="demo-stars" role="img" aria-label="%d out of 5">%s<span>%s</span></span>`, rating, strings.Repeat("★", rating), strings.Repeat("★", 5-rating))
		return err
	})
}

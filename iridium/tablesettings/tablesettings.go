// Package tablesettings lets each user tune a table: density, scrolling,
// live updates, row colours, columns, sorting and the row menu. Every setting
// maps to one of Iridium's per-request table options (DensityFn,
// InfiniteScrollFn, LiveFn, ExcludeFn and so on), so the same table definition
// renders differently for each user.
package tablesettings

import (
	"slices"

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/config"
	"gorm.io/gorm"
)

func init() {
	batch.RegisterUserType[database.TablePreferences]()
}

// Table describes a table that offers settings: its defaults and the columns
// a user may remove.
type Table struct {
	Key             string
	Title           string
	Defaults        database.TablePreferences
	OptionalColumns []collections.Pair[string, string]
}

// For returns the signed-in user's settings for a table, or its defaults.
func (t Table) For(ctx interface{ User() (user.IUser, bool) }) database.TablePreferences {
	if iu, ok := ctx.User(); ok {
		if u, ok := iu.(*database.User); ok {
			if prefs, ok := u.TablePrefs[t.Key]; ok {
				return prefs
			}
		}
	}
	return t.Defaults
}

// Hidden excludes an optional column the user removed. Pass it to the
// column's ExcludeFn: an excluded column is neither queried nor rendered.
func (t Table) Hidden(column string) func(ctx *ctxDriver.Column) bool {
	return func(ctx *ctxDriver.Column) bool {
		return slices.Contains(t.For(ctx).HiddenColumns, column)
	}
}

// Apply wires the user's settings into a table and adds a settings button
// after the table's own header actions.
func Apply[T core.Model](t Table, def *table.TableDefinition[T], headerActions ...actions.IActionResolvable[T]) *table.TableDefinition[T] {
	return def.
		DensityFn(func(ctx *ctxDriver.Column) config.TableDensity {
			switch t.For(ctx).Density {
			case "compact":
				return config.TableDensityCompact
			case "mini":
				return config.TableDensityMini
			}
			return config.TableDensityDefault
		}).
		InfiniteScrollFn(func(ctx *ctxDriver.Column) bool { return t.For(ctx).Infinite }).
		InfiniteScrollingBottomBar().
		PaginationStyleFn(func(ctx *ctxDriver.Column) config.PaginationStyle {
			if t.For(ctx).Pagination == string(config.PaginationStyleSimple) {
				return config.PaginationStyleSimple
			}
			return config.PaginationStyleFull
		}).
		LiveFn(func(ctx *ctxDriver.Column) bool { return t.For(ctx).Live }).
		PersistFn(func(ctx *ctxDriver.Column) bool { return t.For(ctx).Persist }).
		ReorderableFn(func(ctx *ctxDriver.Column) bool { return t.For(ctx).Reorderable }).
		MultiSortFn(func(ctx *ctxDriver.Column) bool { return t.For(ctx).MultiSort }).
		ActiveSortingLabelsFn(func(ctx *ctxDriver.Column) bool { return t.For(ctx).SortLabels }).
		RightClickContextMenuFn(func(ctx *ctxDriver.Column) bool { return t.For(ctx).RightClick }).
		GroupedActionPositionFn(func(ctx *ctxDriver.Column) config.GroupedActionsPosition {
			if t.For(ctx).MenuLeft {
				return config.GroupedActionsLeft
			}
			return config.GroupedActionsRight
		}).
		HeaderActions(append(headerActions, settingsAction[T](t))...)
}

func settingsAction[T core.Model](t Table) actions.IActionResolvable[T] {
	return action.NewHeaderActionResolvable[T]("table-settings").
		Label("").Tooltip("Table settings").Secondary().
		Attributes(map[string]any{"aria-label": "Table settings"}).
		Icon(icons.Settings2).
		ModalTitle(t.Title + " settings").
		ModalDescription("Saved for your account. The table reloads with your choices.").
		ModalSubmitLabel("Apply").
		ModalLG().
		ModalForm(settingsForm(t))
}

type field = ctxForm.Field[database.TablePreferences]

func settingsForm(t Table) *form.FormDefinitionResolvable[database.TablePreferences] {
	toggle := func(name, label, description string) *components.SwitchResolvable[database.TablePreferences, bool] {
		return components.NewSwitchResolvable[database.TablePreferences, bool](name).Label(label).Description(description)
	}
	return form.NewForm[database.TablePreferences](nil).
		FillModel(func(ctx *ctxForm.FormSubmit[database.TablePreferences]) (*database.TablePreferences, error) {
			prefs := t.For(ctx)
			return &prefs, nil
		}).
		Schema(
			layout.NewCardResolvable[database.TablePreferences]("layout").Label("Layout").SchemaColumns(map[string]int{"xs": 1, "sm": 2}).Schema(
				components.NewSelectResolvable[database.TablePreferences, string]("Density").Label("Row density").
					Options([]collections.Pair[string, string]{{Key: "comfortable", Value: "Comfortable"}, {Key: "compact", Value: "Compact"}, {Key: "mini", Value: "Mini"}}),
				components.NewSelectResolvable[database.TablePreferences, string]("HiddenColumns").Label("Hide columns").
					Multiple().Nullable().Options(t.OptionalColumns),
				toggle("Infinite", "Infinite scrolling", "Load more rows as you scroll instead of turning pages.").Live(),
				components.NewSelectResolvable[database.TablePreferences, string]("Pagination").Label("Page controls").
					Options([]collections.Pair[string, string]{{Key: "full", Value: "Numbered pages"}, {Key: "simple", Value: "Previous and next"}}).
					// Only paged tables have page controls.
					HiddenFn(func(ctx *field) bool {
						infinite, _ := ctxForm.GetTyped[bool](ctx, "Infinite")
						return infinite
					}),
				toggle("RowColours", "Colour rows by status", "Tint each row with its status colour."),
				toggle("Reorderable", "Reorder columns", "Drag column headers to rearrange them."),
			),
			layout.NewCardResolvable[database.TablePreferences]("behaviour").Label("Behaviour").SchemaColumns(map[string]int{"xs": 1, "sm": 2}).Schema(
				toggle("Live", "Live updates", "Refresh over SSE as soon as rows change."),
				toggle("Persist", "Remember filters", "Restore search, filters and sorting when you come back."),
				toggle("MultiSort", "Sort by several columns", "Each sorted column adds to the order."),
				toggle("SortLabels", "Show active sorts", "List the sorts above the table."),
				toggle("RightClick", "Right-click menu", "Open the row menu with a right click."),
				toggle("MenuLeft", "Row menu on the left", "Put the row menu beside the checkboxes."),
			),
		).
		Action(func(ctx *ctxForm.FormSubmit[database.TablePreferences]) error {
			prefs, err := ctx.FormModel()
			if err != nil {
				return err
			}
			iu, ok := ctx.User()
			if !ok {
				return ctx.Halt("Sign in to save table settings.")
			}
			err = database.DB.WithContext(ctx.Request.Context()).Transaction(func(tx *gorm.DB) error {
				var u database.User
				if err := tx.First(&u, iu.GetID()).Error; err != nil {
					return err
				}
				if u.TablePrefs == nil {
					u.TablePrefs = map[string]database.TablePreferences{}
				}
				u.TablePrefs[t.Key] = *prefs
				return tx.Model(&u).Select("TablePrefs").Updates(&u).Error
			})
			if err != nil {
				return err
			}
			notification.New(t.Title + " settings saved").Success().Send(ctx)
			// Scrolling mode and page controls are part of the table's shell, so
			// the whole page reloads rather than only the rows.
			if current := ctx.Request.Header.Get("HX-Current-URL"); current != "" {
				ctx.Writer.Header().Set("HX-Redirect", current)
			} else {
				ctx.Reload()
			}
			return nil
		})
}

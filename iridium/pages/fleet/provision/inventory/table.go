package inventory

import (
	"context"
	"fmt"
	irtable "github.com/goiridium/iridium/core/table"
	"io"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/tablesettings"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
)

// Changed is the event the import page listens for: the table, its edit
// modal and Load sample send it, and the form's summary refreshes.
const Changed = "fleet-import"

// TableID identifies the inventory table.
const TableID = "import-inventory"

// Driver serves the user's draft. It locks the draft's own mutex, so the
// table's edits and the form never touch the lines at the same time.
func Driver(userID uint) *slicedriver.SliceDriver[Candidate] {
	d := For(userID)
	return slicedriver.New(&d.Lines, &d.Mu).
		WithFilter("Status", func(c *Candidate, f driver.Filter) bool {
			return f.Get() == "" || c.Status == f.Get()
		})
}

func userID(ctx interface{ User() (user.IUser, bool) }) uint {
	if id, ok := database.UserID(ctx); ok {
		return id
	}
	return 0
}

// TableSettings are the inventory table's per-user settings and defaults.
var TableSettings = tablesettings.Table{
	Key:   "fleet-import",
	Title: "Inventory table",
	Defaults: database.TablePreferences{
		Density: "comfortable", Pagination: "full", RowColours: true,
	},
	OptionalColumns: []collections.Pair[string, string]{
		{Key: "FanProfile", Value: "Fan curve"},
		{Key: "PowerCap", Value: "Power cap"},
	},
	Tabs: []collections.Pair[string, string]{
		{Key: Ready, Value: "Ready"},
		{Key: Check, Value: "Check"},
		{Key: Skipped, Value: "Skipped"},
		{Key: Left, Value: "Left out"},
	},
	RowTints: true,
}

var tints = map[string]string{
	Skipped: "color-mix(in oklab, #ef4444 12%, transparent)",
	Check:   "color-mix(in oklab, #f59e0b 12%, transparent)",
	Left:    "color-mix(in oklab, #64748b 14%, transparent)",
}

func options(pairs [][2]string) []collections.Pair[string, string] {
	out := make([]collections.Pair[string, string], len(pairs))
	for i, p := range pairs {
		out[i] = collections.Pair[string, string]{Key: p[0], Value: p[1]}
	}
	return out
}

func rackOptions() []collections.Pair[string, string] {
	var out []collections.Pair[string, string]
	for _, r := range telemetry.Racks {
		out = append(out, collections.Pair[string, string]{Key: r, Value: r})
	}
	return out
}

// edited rechecks the user's draft after an edit and tells the page.
func edited(ctx interface {
	User() (user.IUser, bool)
	Trigger(string, any)
}) {
	Recheck(userID(ctx))
	ctx.Trigger("refresh-table", nil)
	ctx.Trigger(Changed, nil)
}

// InventoryTable lists the user's candidates. Role, rack and fan curve are
// edited in the cells; clicking a row edits the rest in a modal. Every edit
// runs the checks again.
func InventoryTable() *CandidateTable {
	t := Table().
		ID(TableID).
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[Candidate], error) {
			return Driver(userID(ctx)), nil
		}).
		PerPage(10, 25, 64).
		TitleIcon(icons.ServerCog).
		Title("Inventory").
		TitleDescription("Change role, rack or fan curve in the cells. Click a host to edit the rest.").
		EmptyMessage("Upload an inventory file or load the sample to list its hosts here.").
		RowBackgroundColorFn(func(ctx *ctxtable.TableRowAction[Candidate]) (string, error) {
			if !TableSettings.For(ctx).RowColours {
				return "", nil
			}
			return tints[ctx.Model.Status], nil
		}).
		ClickModalForm(candidateForm()).
		ClickModalTitleFn(func(ctx *ctxtable.TableRowAction[Candidate]) (string, error) {
			return "Edit " + ctx.Model.Name, nil
		}).
		ClickModalSubmitLabel("Save host").
		Columns(
			TextColumn("ID").
				Label("#"),
			TextColumn("Name").
				Label("Host").
				Searchable().
				Sortable(),
			SelectColumn("Role").
				Options(options(telemetry.RoleOptions())).
				Required().
				AuthorizeUsing(signedIn).
				UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[Candidate]) error {
					ctx.Model.Role = state
					return save(ctx)
				}),
			SelectColumn("Rack").
				Options(rackOptions()).
				Required().
				AuthorizeUsing(signedIn).
				UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[Candidate]) error {
					ctx.Model.Rack = state
					return save(ctx)
				}),
			TextColumn("Address").
				Searchable(),
			SelectColumn("FanProfile").
				Label("Fan curve").
				ExcludeFn(TableSettings.Hidden("FanProfile")).
				Options(options(telemetry.ProfileOptions())).
				Nullable().
				Placeholder("Default").
				AuthorizeUsing(signedIn).
				UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[Candidate]) error {
					ctx.Model.FanProfile = state
					return save(ctx)
				}),
			TextColumn("PowerCap").
				Label("Power cap").
				ExcludeFn(TableSettings.Hidden("PowerCap")).
				StateFn(func(_ string, ctx *ctxdriver.TableCell[Candidate]) (string, error) {
					if ctx.Model.PowerCap == 0 {
						return "Default", nil
					}
					return fmt.Sprintf("%d W", ctx.Model.PowerCap), nil
				}),
			BadgeColumn("Status").
				StateFn(func(v string, _ *ctxdriver.TableCell[Candidate]) (string, error) {
					return map[string]string{Ready: "Ready", Check: "Check", Skipped: "Skipped", Left: "Left out"}[v], nil
				}).
				CustomColorFn(func(ctx *ctxdriver.TableCell[Candidate]) (string, error) {
					return map[string]string{Ready: "#16a34a", Check: "#d97706", Skipped: "#dc2626", Left: "#64748b"}[ctx.Model.Status], nil
				}),
			TextColumn("Note").
				Placeholder("—"),
		).
		// The counts sit in the table's toolbar as badges.
		ViewHookFn(irtable.HookToolbarStart, statusHook).
		Filters(
			TabFilter("Status").
				AboveTable().
				TabsFn(TableSettings.VisibleTabs).
				HiddenFn(TableSettings.NoTabs),
		).
		RowActions(
			RowAction("include").
				Label("").
				IconFn(func(ctx *ctxtable.TableRowAction[Candidate]) (*icon.Icon, error) {
					if ctx.Model.Include {
						return icons.CircleMinus, nil
					}
					return icons.CirclePlus, nil
				}).
				TooltipFn(func(ctx *ctxtable.TableRowAction[Candidate]) (string, error) {
					if ctx.Model.Include {
						return "Leave out: this host is not added. Its checks stop.", nil
					}
					return "Include: add this host with the others. Its checks run again.", nil
				}).
				Callback(func(ctx *ctxtable.TableRowAction[Candidate]) error {
					d := For(userID(ctx))
					d.Mu.Lock()
					for i := range d.Lines {
						if d.Lines[i].ID == ctx.Model.ID {
							d.Lines[i].Include = !d.Lines[i].Include
						}
					}
					d.Mu.Unlock()
					edited(ctx)
					return nil
				}),
		)
	return tablesettings.Apply(TableSettings, t)
}

func signedIn(ctx *ctxtable.InlineEdit[Candidate]) bool {
	_, ok := ctx.User()
	return ok
}

func save(ctx *ctxtable.InlineEdit[Candidate]) error {
	if _, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model); err != nil {
		return err
	}
	edited(ctx)
	return nil
}

// candidateForm edits one host. Saving runs the checks again, so fixing an
// address or a name moves a skipped host to ready.
func candidateForm() *CandidateForm {
	return Form().
		DriverFn(func(ctx *ctxdriver.Resolve) (driver.IDriver[Candidate], error) {
			return Driver(userID(ctx)), nil
		}).
		SchemaColumnsFixed(1).
		Schema(
			FormCustom("problem").
				ReadOnly().
				ComponentFn(problemNote),
			FormFieldSet("host").
				Label("Host").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					FormInput("Name").
						Required().
						MaxLength(31).
						Tooltip("Lowercase letters, digits and dashes, starting with a letter."),
					FormInput("Address").
						Required().
						Tooltip("An IPv4 address in the server room's network, 10.20.0.0/16."),
				),
			FormFieldSet("placement").
				Label("Placement").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					FormSelect("Role").
						Required().
						Options(options(telemetry.RoleOptions())),
					FormSelect("Rack").
						Required().
						Options(rackOptions()),
				),
			FormFieldSet("power").
				Label("Power and cooling").
				SchemaColumns(map[string]int{"xs": 1, "sm": 2}).
				Schema(
					FormSelect("FanProfile").
						Label("Fan curve").
						Nullable().
						Placeholder("Default").
						Tooltip("Empty uses the fan curve set above the table.").
						Options(options(telemetry.ProfileOptions())),
					FormInput("PowerCap").
						Label("Power cap (W)").
						Numeric().
						Tooltip("0 uses the role's default cap."),
				),
		).
		Action(func(ctx *ctxform.FormSubmit[Candidate]) error {
			if _, err := ctx.Save(); err != nil {
				return err
			}
			edited(ctx)
			return nil
		})
}

// problemNote says why the host is skipped or needs a check, above the fields.
func problemNote(field *ctxform.Field[Candidate]) (templ.Component, error) {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		c := field.Model
		if c == nil || c.Note == "" {
			return nil
		}
		tone := map[string]string{Skipped: "demo-callout-bad", Check: "demo-callout-warn"}[c.Status]
		_, err := fmt.Fprintf(w, `<div class="demo-callout %s" role="status"><p class="demo-eyebrow">%s</p><p>%s</p></div>`,
			tone, map[string]string{Ready: "READY", Check: "CHECK", Skipped: "SKIPPED", Left: "LEFT OUT"}[c.Status], templ.EscapeString(c.Note))
		return err
	}), nil
}

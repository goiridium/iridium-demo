//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Import

// Package provision is the Fleet monitor's import page: a wizard that reads a
// host inventory, lets the user fix it in a table beneath, and adds the hosts
// to the live fleet.
package provision

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/provision/inventory"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium-demo/uploads"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/network/wrapper"
)

// Import is the wizard's model. Files holds the upload's ID; the hosts
// themselves are the user's inventory draft.
type Import struct {
	Files       []string
	FanProfile  string
	Maintenance bool
	Notes       string
}

const uploadPath = "inventories"

// Route is the page's path in the panel.
const Route = "/import"

// NewImportPage is the import wizard with the inventory table beneath it.
func NewImportPage() pages.IPanelPage {
	return PanelFormPage("import", importForm()).
		Route(Route).
		Title("Import hosts").
		NavLabel("Import hosts").
		Description("Read new hosts from an inventory file, fix them in the table, then add them to the fleet.").
		NavGroup("Configure").
		NavIcon(icons.ServerCog).
		NavOrder(2).
		HeaderComponents(preview.Button("fleet-import")).
		HeaderActions(removeImported()).
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("GET /sample.csv", sampleCSV)
			mux.HandleFunc("POST /sample", loadSample)
			mux.HandleFunc("GET /summary", summaryRoute)
		}).
		FooterColumns(map[string]int{"xs": 1}).
		FooterWidgets(
			inventory.TableWidget("inventory", inventory.InventoryTable()),
		).
		ContentSize(enum.PageSize12Xl)
}

func profileOptions() []collections.Pair[string, string] {
	out := []collections.Pair[string, string]{{Key: "", Value: "Each role's default"}}
	for _, p := range telemetry.ProfileOptions() {
		out = append(out, collections.Pair[string, string]{Key: p[0], Value: p[1]})
	}
	return out
}

func importForm() *ImportForm {
	return Form().
		// Not "fleet-…": the sampler refreshes everything with that prefix.
		ID("import-hosts-form").
		HideFooter().
		DisableSuccessNotification().
		SchemaColumnsFixed(1).
		// Confirm only when some hosts will be left behind.
		RequiresConfirmationFn(func(ctx *ctxform.FormSubmit[Import]) bool {
			_, lines := inventory.Lines(userID(ctx))
			_, _, skipped, _ := inventory.Counts(lines)
			return skipped > 0
		}).
		ConfirmationTitle("Some hosts will be skipped").
		ConfirmationMessageFn(func(ctx *ctxform.FormSubmit[Import]) string {
			_, lines := inventory.Lines(userID(ctx))
			ready, check, skipped, _ := inventory.Counts(lines)
			return fmt.Sprintf("%s fail their checks and won't be added. Fix them in the table first, or go ahead and add the other %s.", hosts(skipped), hosts(ready+check))
		}).
		Schema(
			FormWizard("import").
				// The inventory changes after the page renders, so the label has
				// no count; the review step shows it.
				SubmitLabel("Add hosts").
				Schema(
					WizardStep("inventory").
						Label("Inventory").
						Icon(icons.FileUp).
						Description("Upload a file, or load the sample.").
						SchemaColumns(map[string]int{"xs": 1, "lg": 2}).
						Schema(
							FormCustom("source").
								ReadOnly().
								ComponentFn(sourceNote),
							FormCustom("summary").
								ReadOnly().
								ComponentFn(summaryField),
							FormFileUpload("Files", uploads.Driver()).
								ColumnSpanFull().
								Label("Inventory file (CSV)").
								Description(uploads.Hint("Columns: name, role, rack, address, and optionally fan_profile and power_cap. Up to 64 hosts.")).
								Path(uploadPath).
								Draggable().
								AllowedExtensions([]string{".csv"}).
								MaxSizeBytes(uploads.MaxFileBytes).
								Live().
								// Parse as soon as the upload finishes, then refresh the table.
								AfterStateUpdatedAs(func(state []string, ctx *ctxform.Field[Import]) ([]string, error) {
									id := userID(ctx)
									if id == 0 || len(state) == 0 {
										return state, nil
									}
									data, name, err := uploads.ReadDraft(state[0], uploadPath, ctx.State().Identity().DraftID)
									if err != nil {
										return state, nil
									}
									if err := inventory.Store(id, name, data); err != nil {
										ctx.Fail(err.Error())
									}
									ctx.Trigger("refresh-table", nil)
									ctx.Trigger(inventory.Changed, nil)
									return state, nil
								}),
						),
					WizardStep("defaults").
						Label("Defaults").
						Icon(icons.SlidersHorizontal).
						Description("Settings for every new host.").
						Schema(
							FormRadio("FanProfile").
								Label("Fan curve for hosts that don't set one").
								DefaultValue("").
								Options(profileOptions()),
							FormSwitch("Maintenance").
								Label("Start in maintenance").
								Description("The alert rules skip new hosts until you end maintenance on each one."),
							FormTextArea("Notes").
								Label("Notes").
								Placeholder("Ticket, purchase order, who racked them…").
								MaxLength(500),
						),
					WizardStep("review").
						Label("Review").
						Icon(icons.ClipboardCheck).
						Description("Check the counts, then add the hosts.").
						Schema(
							FormCustom("review").
								ReadOnly().
								ComponentFn(summaryField),
						),
				),
		).
		Action(addHosts).
		AfterAction(func(ctx *ctxform.FormSubmit[Import]) error {
			return ctx.ClearState("Files")
		})
}

// hosts counts hosts in words: "1 host", "3 hosts".
func hosts(n int) string {
	if n == 1 {
		return "1 host"
	}
	return fmt.Sprintf("%d hosts", n)
}

func userID(ctx interface{ User() (user.IUser, bool) }) uint {
	if iu, ok := ctx.User(); ok {
		return iu.GetID()
	}
	return 0
}

// addHosts adds every host that passed its checks, then opens the hosts page
// so the user sees them boot.
func addHosts(ctx *ctxform.FormSubmit[Import]) error {
	model, err := ctx.FormModel()
	if err != nil {
		return err
	}
	id := userID(ctx)
	_, lines := inventory.Lines(id)
	specs := inventory.Specs(lines, model.Maintenance, model.FanProfile, model.Notes)
	if len(specs) == 0 {
		return ctx.Halt("No host is ready to add. Load an inventory, then fix the skipped hosts in the table.")
	}
	added, err := telemetry.Default.AddHosts(specs, database.ActorName(ctx))
	if err != nil {
		// The fleet changed since the table was checked: show why.
		inventory.Recheck(id)
		ctx.Trigger("refresh-table", nil)
		return ctx.Halt("Nothing was added: " + err.Error() + ".")
	}
	inventory.Clear(id)
	n := notification.New("Added " + hosts(len(added)) + " to the server room").
		Description("They boot cold and warm up over the next samples.").
		Success()
	n.Send(ctx)
	if iu, ok := ctx.User(); ok {
		_ = n.Persist(iu)
	}
	ctx.Redirect("/hosts")
	return nil
}

// removeImported takes the imported hosts out again, so the room can be
// reset to the hosts it started with.
func removeImported() *page.HeaderAction[Import] {
	return Action("remove-imported").
		Label("Remove imported hosts").
		Icon(icons.Trash2).
		Secondary().
		Tooltip("Take every imported host out of the fleet and resolve its alerts.").
		HiddenFn(func(*ctxpanel.PanelPage) bool {
			return telemetry.Default.Room() == telemetry.MaxHosts-16
		}).
		RequiresConfirmation().
		ConfirmationTitle("Remove imported hosts?").
		ConfirmationMessage("Every host added on this page leaves the fleet, and its alerts resolve.").
		Callback(func(ctx *ctxpanel.PanelPage) error {
			n := telemetry.Default.RemoveImported(database.ActorName(ctx))
			notification.New("Removed " + hosts(n)).
				Send(ctx)
			ctx.Reload()
			return nil
		})
}

// sourceNote says where the inventory comes from. File uploads don't work in
// the browser build, so it offers the sample with one click.
func sourceNote(field *ctxform.Field[Import]) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		warning := ""
		if uploads.Hint("") != "" {
			warning = `<p><strong>File uploads don't work in the browser (WebAssembly) demo.</strong> Load the sample inventory instead: it behaves as if you had uploaded it.</p>`
		}
		_, err := fmt.Fprintf(w, `<div class="demo-callout"><p class="demo-eyebrow">INVENTORY</p>%s<p>The sample lists nine hosts. Six are ready, and three need fixing in the table: a name already in use, an address outside the server room's network and an unknown role.</p><div class="demo-callout-actions"><button type="button" class="ir-btn" hx-post="/ops%s/sample" hx-swap="none">Load sample inventory</button><a href="/ops%s/sample.csv" download>Download the sample</a></div></div>`,
			warning, Route, Route)
		return err
	})
}

func summaryField(field *ctxform.Field[Import]) templ.Component {
	return summary(userID(field))
}

// summary counts the inventory. It reloads itself whenever the table, a modal
// or the sample button changes the inventory.
func summary(id uint) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		file, lines := inventory.Lines(id)
		attrs := fmt.Sprintf(`hx-get="/ops%s/summary" hx-trigger="%s from:body" hx-target="this" hx-swap="outerHTML"`, Route, inventory.Changed)
		if len(lines) == 0 {
			_, err := fmt.Fprintf(w, `<div class="demo-callout" role="status" %s><p class="demo-eyebrow">NO INVENTORY YET</p><p>Upload a file or load the sample. Its hosts appear in the table below, each checked against the fleet.</p><p>The server room has space for %d more hosts.</p></div>`,
				attrs, telemetry.Default.Room())
			return err
		}
		ready, check, skipped, left := inventory.Counts(lines)
		tone, headline := "demo-callout-ok", hosts(ready+check)+" ready to add"
		switch {
		case ready+check == 0:
			tone, headline = "demo-callout-bad", "No host can be added yet"
		case skipped > 0:
			tone, headline = "demo-callout-warn", fmt.Sprintf("%d of %s need fixing", skipped, hosts(len(lines)))
		}
		_, err := fmt.Fprintf(w, `<div class="demo-callout %s" role="status" %s><p class="demo-eyebrow">%s</p><strong>%s</strong><dl><div><dt>Ready</dt><dd>%d</dd></div><div><dt>Check</dt><dd>%d</dd></div><div><dt>Skipped</dt><dd>%d</dd></div><div><dt>Left out</dt><dd>%d</dd></div></dl><p>Fix skipped hosts in the table: click one to edit it, or change its role or rack in the cells. Room for %d more hosts.</p></div>`,
			tone, attrs, templ.EscapeString(file), templ.EscapeString(headline), ready, check, skipped, left, telemetry.Default.Room())
		return err
	})
}

func signedInUser(w http.ResponseWriter, r *http.Request) (uint, bool) {
	ctx := ctxbase.NewContext(r, w)
	iu, ok := ctx.User()
	if !ok {
		http.Error(w, "Sign in to import hosts", http.StatusUnauthorized)
		return 0, false
	}
	return iu.GetID(), true
}

// loadSample fills the user's inventory with the sample, as an upload would,
// and tells the table and the summary to refresh.
func loadSample(w http.ResponseWriter, r *http.Request) {
	id, ok := signedInUser(w, r)
	if !ok {
		return
	}
	inventory.LoadSample(id)
	w.Header().Set("HX-Trigger", "refresh-table, "+inventory.Changed)
	w.WriteHeader(http.StatusNoContent)
}

func summaryRoute(w http.ResponseWriter, r *http.Request) {
	id, ok := signedInUser(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = summary(id).Render(r.Context(), w)
}

func sampleCSV(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="inventory.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, inventory.SampleCSV)
}

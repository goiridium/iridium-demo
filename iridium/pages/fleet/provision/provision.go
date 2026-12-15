//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Import

// Package provision is the Fleet monitor's import page: a form that reads a
// host inventory, lets the user fix it in a table beneath, and adds the hosts
// to the live fleet.
package provision

import (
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

// Import is the form's model. Files holds the upload's ID; the hosts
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

// NewImportPage is the import form with the inventory table beneath it.
func NewImportPage() pages.IPanelPage {
	return PanelFormPage("import", importForm()).
		Route(Route).
		Title("Import hosts").
		NavLabel("Import hosts").
		Description("Read new hosts from an inventory file, fix them in the table, then add them to the fleet.").
		NavGroup("Configure").
		NavIcon(icons.ServerCog).
		NavOrder(2).
		HeaderComponents(idea(), preview.Button("fleet-import")).
		HeaderActions(loadSample(), downloadSample(), removeImported()).
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("GET /sample.csv", sampleCSV)
			// The status line above the inventory table reloads from here.
			mux.HandleFunc("GET /summary", summaryRoute)
		}).
		FooterColumns(map[string]int{"xs": 1}).
		FooterWidgets(
			inventory.TableWidget("inventory", inventory.InventoryTable()),
		).
		ContentSize(enum.PageSize12Xl)
}

func profileOptions() []collections.Pair[string, string] {
	var out []collections.Pair[string, string]
	for _, p := range telemetry.ProfileOptions() {
		out = append(out, collections.Pair[string, string]{Key: p[0], Value: p[1]})
	}
	return out
}

func importForm() *ImportForm {
	return Form().
		// Not "fleet-…": the sampler refreshes everything with that prefix.
		ID("import-hosts-form").
		SubmitLabel("Add hosts").
		DisableSuccessNotification().
		SchemaColumnsFixed(1).
		// Confirm only when some hosts will be left behind.
		RequiresConfirmationFn(func(ctx *ctxform.FormSubmit[Import]) (bool, error) {
			_, lines := inventory.Lines(userID(ctx))
			_, _, skipped, _ := inventory.Counts(lines)
			return skipped > 0, nil
		}).
		ConfirmationTitle("Some hosts will be skipped").
		ConfirmationMessageFn(func(ctx *ctxform.FormSubmit[Import]) (string, error) {
			_, lines := inventory.Lines(userID(ctx))
			ready, check, skipped, _ := inventory.Counts(lines)
			return fmt.Sprintf("%s fail their checks and won't be added. Fix them in the table first, or go ahead and add the other %s.", inventory.Hosts(skipped), inventory.Hosts(ready+check)), nil
		}).
		Schema(
			FormFileUpload("Files", uploads.Driver()).
				Label("Inventory file (CSV)").
				Tooltip(uploadColumns).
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
					} else {
						notifyLoaded(ctx, id)
					}
					ctx.Trigger("refresh-table", nil)
					ctx.Trigger(inventory.Changed, nil)
					return state, nil
				}),
			FormFieldSet("defaults").
				Label("Defaults for new hosts").
				// One column on phones, two on tablets, one row on wide screens.
				SchemaColumns(map[string]int{"xs": 1, "sm": 2, "lg": 3}).
				Schema(
					FormSelect("FanProfile").
						Label("Fan curve").
						Tooltip("For hosts that don't set their own.").
						Placeholder("Each role's default").
						Options(profileOptions()),
					FormSwitch("Maintenance").
						Label("Start in maintenance").
						Tooltip("Alert rules skip the new hosts until you end maintenance on each one."),
					FormInput("Notes").
						Label("Notes").
						ColumnSpan(map[string]int{"sm": 2, "lg": 1}).
						Placeholder("Ticket, purchase order, who racked them…").
						MaxLength(200),
				),
		).
		Action(addHosts).
		AfterAction(func(ctx *ctxform.FormSubmit[Import]) error {
			return ctx.ClearState("Files")
		})
}

const uploadColumns = "Columns: name, role, rack, address, and optionally fan_profile and power_cap. Up to 64 hosts."

func userID(ctx interface{ User() (user.IUser, bool) }) uint {
	if id, ok := database.UserID(ctx); ok {
		return id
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
	added, err := telemetry.Default.AddHosts(ctx.Request.Context(), specs, database.ActorName(ctx))
	if err != nil {
		// The fleet changed since the table was checked: show why.
		inventory.Recheck(id)
		ctx.Trigger("refresh-table", nil)
		return ctx.Halt("Nothing was added: " + err.Error() + ".")
	}
	inventory.Clear(id)
	n := notification.New("Added " + inventory.Hosts(len(added)) + " to the server room").
		Description("They boot cold and warm up over the next samples.").
		Success()
	n.Send(ctx)
	if iu, ok := ctx.User(); ok {
		_ = n.Persist(ctx.Request.Context(), iu)
	}
	ctx.Redirect("/hosts")
	return nil
}

// loadSample fills the user's inventory with the sample, as an upload would,
// and tells the table and the summary to refresh.
func loadSample() *page.HeaderAction[Import] {
	return Action("load-sample").
		Label("Load sample").
		Icon(icons.FileUp).
		Tooltip("Fill the table with a sample inventory of nine hosts. Three need fixing.").
		Callback(func(ctx *ctxpanel.PanelPage) error {
			id := userID(ctx)
			if id == 0 {
				return nil
			}
			inventory.LoadSample(id)
			notifyLoaded(ctx, id)
			ctx.Trigger("refresh-table", nil)
			ctx.Trigger(inventory.Changed, nil)
			return nil
		})
}

// notifyLoaded says how many hosts the inventory holds and how many need
// fixing. On a phone the table sits below the fold, so without it Load sample
// and an upload seem to do nothing.
func notifyLoaded(ctx ctxbase.CustomContext, userID uint) {
	_, lines := inventory.Lines(userID)
	_, _, skipped, _ := inventory.Counts(lines)
	description := "All of them are ready to add. Review them in the table below."
	if skipped > 0 {
		description = fmt.Sprintf("%d of them need fixing. Fix them in the table below.", skipped)
	}
	notification.New("Loaded " + inventory.Hosts(len(lines))).
		Description(description).
		Success().
		Send(ctx)
}

// downloadSample links to the sample file, to edit and upload again.
func downloadSample() *page.HeaderAction[Import] {
	return Action("download-sample").
		Label("Download sample").
		Icon(icons.Download).
		Secondary().
		URL("/ops" + Route + "/sample.csv")
}

// removeImported takes the imported hosts out again, so the room can be
// reset to the hosts it started with.
func removeImported() *page.HeaderAction[Import] {
	return Action("remove-imported").
		Label("Remove imported hosts").
		Icon(icons.Trash2).
		Secondary().
		Tooltip("Take every imported host out of the fleet and resolve its alerts.").
		HiddenFn(func(*ctxpanel.PanelPage) (bool, error) {
			return telemetry.Default.Room() == telemetry.MaxHosts-16, nil
		}).
		RequiresConfirmation().
		ConfirmationTitle("Remove imported hosts?").
		ConfirmationMessage("Every host added on this page leaves the fleet, and its alerts resolve.").
		Callback(func(ctx *ctxpanel.PanelPage) error {
			n := telemetry.Default.RemoveImported(ctx.Request.Context(), database.ActorName(ctx))
			notification.New("Removed " + inventory.Hosts(n)).
				Send(ctx)
			ctx.Reload()
			return nil
		})
}

func signedInUser(w http.ResponseWriter, r *http.Request) (uint, bool) {
	ctx := ctxbase.NewContext(r, w)
	id, ok := database.UserID(&ctx)
	if !ok {
		http.Error(w, "Sign in to import hosts", http.StatusUnauthorized)
		return 0, false
	}
	return id, true
}

func summaryRoute(w http.ResponseWriter, r *http.Request) {
	id, ok := signedInUser(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = inventory.Status(id).Render(r.Context(), w)
}

func sampleCSV(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="inventory.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, inventory.SampleCSV)
}

// idea is a lightbulb button in the header that opens a short note on how
// the page is built. It wiggles and glows until the note has been opened
// once; the browser remembers that in localStorage.
func idea() templ.Component {
	return templ.Raw(`<button type="button" class="ir-btn-outline demo-idea" popovertarget="import-idea" aria-label="How this page works" title="How this page works" x-data x-init="localStorage.getItem('demo-idea-seen') && ($el.dataset.seen = '')" @click="localStorage.setItem('demo-idea-seen', '1'); $el.dataset.seen = ''"><svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 14c.2-1 .7-1.7 1.5-2.5 1-.9 1.5-2.2 1.5-3.5A6 6 0 0 0 6 8c0 1 .2 2.2 1.5 3.5.7.7 1.3 1.5 1.5 2.5"/><path d="M9 18h6"/><path d="M10 22h4"/></svg></button>
<div id="import-idea" popover class="demo-popover">
<h2>How this page works</h2>
<ul>
<li><strong>Store:</strong> the CSV never touches the database. Each row is parsed into a Go struct and kept in memory, one draft per user. The table reads that slice through Iridium's slice driver, so cell edits and the edit modal change the slice itself.</li>
<li><strong>Send:</strong> after an upload, <strong>Load sample</strong> or any edit, the Go handler calls <code>ctx.Trigger("fleet-import", nil)</code> and <code>ctx.Trigger("refresh-table", nil)</code>. Iridium sends both events to the browser in the response's <code>HX-Trigger</code> header.</li>
<li><strong>Listen:</strong> the table reloads on <code>refresh-table</code>. The badges are a custom templ component in the table's toolbar view hook. Its <code>hx-trigger="fleet-import from:body"</code> attribute catches the event, and <code>hx-get</code> fetches a fresh copy from a custom route on this page.</li>
<li><strong>Tabs:</strong> they filter the table by each host's status, so a fixed host moves tabs as soon as the table reloads.</li>
</ul>
<p>Any component can listen for an event the server names, so custom pieces update alongside Iridium's own.</p>
<button type="button" class="ir-btn-outline" popovertarget="import-idea" popovertargetaction="hide">Close</button>
</div>`)
}

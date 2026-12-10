package main

import (
	"embed"
	"encoding/json"
	"net/http"
	"slices"

	"github.com/goiridium/iridium-demo/iridium/panels"
	"github.com/goiridium/iridium/core/asset"
)

// Only the demo's public teaching examples are embedded, never configuration or local files.
//
// The Go under iridium/ and database/ is the demo's teaching code, so it is
// embedded whole; configuration and local files never are.
//
//go:embed iridium database/*.go uploads/native.go source_preview.go main.go source_related.go public/runtime/source.js public/runtime/source.css public/runtime/interactions.js public/runtime/demo.css public/runtime/themes/*.css public/runtime/catalogue/*.svg
var demoSource embed.FS

type sourceFile struct {
	Path string `json:"path"`
	Code string `json:"code"`
}

type sourcePage struct {
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Custom      string       `json:"custom,omitempty"`
	Files       []sourceFile `json:"files"`
}

func registerSourcePreview(mux *http.ServeMux) {
	asset.Register(
		asset.JSURL("demo-source", "/runtime/source.js").
			Defer(),
		// Install the chart initialisation hook before Alpine's module starts.
		asset.JSURL("demo-interactions", "/runtime/interactions.js"),
		asset.CSSURL("demo-source", "/runtime/source.css"),
		asset.CSSURL("demo", "/runtime/demo.css"),
	)
	// Client-switchable themes: the Appearance menu and the tour's palette row
	// switch between them with Iridium's theme store.
	for _, theme := range panels.Themes {
		if theme.Key != "default" {
			asset.Register(asset.CSS(theme.Key, demoSource, "public/runtime/themes/"+theme.Key+".css").
				Theme(theme.Key))
		}
	}
	// Static hosting serves these paths directly; the native server uses the same embedded assets.
	for _, name := range []string{"source.js", "source.css", "interactions.js", "demo.css"} {
		mux.HandleFunc("GET /runtime/"+name, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, demoSource, "public/runtime/"+name)
		})
	}
	mux.HandleFunc("GET /runtime/catalogue/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFileFS(w, r, demoSource, "public"+r.URL.Path)
	})
	catalogue := sourceCatalogue()
	mux.HandleFunc("GET /admin/demo/source/{page}", func(w http.ResponseWriter, r *http.Request) {
		page, ok := catalogue[r.PathValue("page")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(page)
	})
}

func sourceCatalogue() map[string]sourcePage {
	pages := map[string]sourcePage{}
	add := func(id, title, description, custom string, paths ...string) {
		page := sourcePage{Title: title, Description: description, Custom: custom}
		// The page's own file comes first; every file of its package that
		// the page's code reaches follows the chosen ones, so a helper it
		// calls is never missing from the panel.
		for _, path := range relatedSource(demoSource, paths[0]) {
			if !slices.Contains(paths, path) {
				paths = append(paths, path)
			}
		}
		for _, path := range paths {
			code, err := demoSource.ReadFile(path)
			if err != nil {
				panic(err)
			}
			page.Files = append(page.Files, sourceFile{Path: path, Code: string(code)})
		}
		pages[id] = page
	}
	add("dashboard", "Overview", "A dashboard built from the iridium-widget-gallery plugin: KPI tiles, a status board, gauges, a category bar, a timeline, a bar list, meters, a tracker, a checklist, a heatmap, a callout and quick links. Each reads the store on every request; several poll to stay current, and their buttons run Go callbacks that refresh other widgets, show toasts or hide their own widget. Iridium's own charts and a Live order table sit beneath them.",
		"The gallery is a separate plugin package, not part of Iridium core; its widgets are ordinary Iridium widgets in FooterWidgets. The welcome banner is custom templ content attached through CustomPanelPage.Content. A small Alpine initialisation hook gives each chart a single component scope and keeps its theme listener tied to the page lifecycle.",
		"iridium/panels/dashboard.go", "iridium/panels/overview_widgets.go", "iridium/floor/floor.go", "iridium/panels/chart_widget.go", "iridium/panels/guide.go", "public/runtime/interactions.js")
	add("showcase", "Explore Iridium", "A guided tour links to working examples of native forms, tables, actions and relationships.",
		"The tour cards and palette buttons are custom page content. Themes are stylesheets registered with asset.CSS(...).Theme(key); the Appearance menu switches them with the iridium:theme trigger, the palette buttons with Iridium's $store.theme. A small interaction script keeps inbox opener clicks separate from outside-click dismissal and ensures each native chart initialises once.",
		"iridium/panels/showcase.go", "iridium/panels/appearance.go", "iridium/panels/admin.go", "source_preview.go", "public/runtime/themes/forest.css", "public/runtime/themes/graphite.css", "public/runtime/demo.css", "public/runtime/interactions.js")
	add("login", "Login", "Iridium's example login form authenticates the seeded account using the real session and CSRF flow.",
		"The login page's introductory text and layout use a custom View around the native form. The browser runtime and this source drawer are custom demo infrastructure.",
		"iridium/panels/login.go", "iridium/panels/admin.go")
	add("receiving", "Receive stock", "An upload form above two tables. The upload field parses the CSV as soon as it finishes; a slice-driven preview table checks every line before anything is saved, and the history table refreshes after receiving.",
		"The summary beside the form is a FormCustom component that re-renders with each live update. The preview is kept on the server per user because a table's refresh requests carry only table state.",
		"iridium/pages/receiving/receiving.go", "iridium/pages/receiving/preview/preview.go", "iridium/resources/deliveries/delivery_resource.go", "uploads/native.go")
	add("activity", "Activity log", "A date filter chooses which day's log the table's DriverFn loads into a slice driver, as an app would open one day's log file. The table is Live: each new entry pushes a refresh over SSE.",
		"", "iridium/pages/activity/activity.go", "database/activity.go")
	add("control-room", "Control room", "A multiview built with the iridium_layout_manager plugin. Blocks are ordinary Iridium widgets (live tables, stats and charts) plus a dynamic templ block; users add, drag, resize and remove them across three pages, and the arrangement is kept in their session.",
		"The layout manager is a separate plugin package, not part of Iridium core. LoadHook seeds a new session with the default arrangement.", "iridium/panels/controlroom.go", "iridium/panels/admin.go")
	add("logs", "System logs", "The native server writes logfmt files for store events and HTTP requests; the iridium-logger plugin's field tails the chosen file and streams new lines over SSE, with level toggles, search, pause and download.",
		"The log viewer is a separate plugin package, not part of Iridium core. The browser build has no filesystem, so only the native server offers this page.", "iridium/pages/logs/logs.go", "iridium/applog/applog.go", "main.go")
	add("warehouse", "Warehouse layout", "Navigation three levels deep: Warehouse, a group per hall, then a link per aisle. Every link opens one record page whose route parameters pick the hall and aisle; the form edits the in-memory layout through a slice driver, Previous and Next rewrite the route, and the bins table shows live stock.",
		"", "iridium/pages/warehouse/warehouse.go", "iridium/pages/warehouse/bins/bins.go", "iridium/warehouse/layout.go")
	add("floor", "Fulfilment floor", "A Live table over in-memory benches. A background goroutine advances the floor and pushes refreshes over SSE; shipping an order notifies the user who released it and warns any open edit form.",
		"", "iridium/pages/fulfilment/fulfilment.go", "iridium/floor/floor.go", "iridium/notify/orders.go")
	add("fleet-overview", "Fleet overview", "The Fleet monitor is a second panel in the same app, at /ops. Its dashboard uses widget gallery tiles, gauges, a rack status board, a bar list, a tracker and a timeline that poll every two seconds, a Live table of open alerts, and Iridium's own line chart.",
		"The rack board's snowflake button is a gallery item action: a Go callback that injects a cooling fault and refreshes the timeline. The simulation is in iridium/telemetry.",
		"iridium/panels/ops_overview.go", "iridium/panels/ops.go", "iridium/telemetry/telemetry.go", "iridium/telemetry/sim.go", "main.go")
	add("fleet-hosts", "Hosts", "A Live table over a slice driver. Each request serves its own snapshot of the in-memory hosts; the sampler pushes an SSE refresh to every table whose ID starts with \"fleet\" every two seconds, and between samples it nudges the readings and refreshes only this table every half second. Tab, select and switch filters; custom bar and chip cells; tinted rows; row actions for maintenance and reboot with confirmation; bulk actions; and a modal power and cooling form.",
		"The inject fault form's model, telemetry.FaultOrder, has no alias package, so it uses Iridium's generic builders (form.New, fields.NewSelect). The KPI tiles are a Metrics widget from the widget gallery that polls.",
		"iridium/pages/fleet/hosts/hosts.go", "iridium/pages/fleet/hosts/forms.go", "iridium/pages/fleet/fleetui/fleetui.go", "iridium/telemetry/telemetry.go")
	add("fleet-host", "Host", "A record page chosen by the {host} route parameter. Its form edits the fan curve and power cap; every field is Live, so each change goes to the server and the prediction beside it updates. Saving writes only the settings through telemetry.Configure. WarnOnRecordChange shows an advisory if someone reboots the host while you edit.",
		"Gauges, details and events are widget gallery widgets that poll. The sensors table is Live and scoped to the host by a request-scoped DriverFn. The chart is Iridium's own and is drawn when the page loads.",
		"iridium/pages/fleet/hosts/host.go", "iridium/pages/fleet/hosts/forms.go", "iridium/pages/fleet/sensors/sensors.go", "iridium/telemetry/telemetry.go")
	add("fleet-sensors", "Sensors", "128 readings in a Live table with infinite scroll. The driver builds the rows from the latest sample on every request; a multiple-select host filter and a \"past a threshold\" switch use the slice driver's WithFilter.",
		"", "iridium/pages/fleet/sensors/sensors.go", "iridium/telemetry/alerts.go")
	add("fleet-alerts", "Alerts", "A Live table of the alerts the rule engine raises and resolves. Status tabs include an \"open\" tab implemented with WithFilter. Acknowledge and silence open modal forms that mix display fields with inputs; resolve asks for confirmation; bulk actions work on the selection.",
		"The four count tiles above the table are a widget gallery Metrics widget that polls; each links to its tab.", "iridium/pages/fleet/alerts/alerts.go", "iridium/telemetry/alerts.go")
	add("fleet-rules", "Alert rules", "A table that edits the fleet's rules in place through a slice driver sharing the fleet's mutex. Clicking a row opens the rule form in a modal. Metric, comparison, threshold and scope are Live: changing the metric resets the comparison and threshold in AfterStateUpdated, the slider takes the metric's range through MinFn, MaxFn and StepFn, and a FormCustom preview lists the hosts the rule would fire on now.",
		"", "iridium/pages/fleet/rules/rules.go", "iridium/telemetry/alerts.go")
	add("fleet-import", "Import hosts", "A form over a host inventory. Uploading a CSV parses it into a per-user draft; the Load sample header action does the same without a file, for the browser build, and Download sample is a header action with a URL. The table beneath reads the draft through a slice driver: role, rack and fan curve are inline select columns, clicking a row edits the host in a modal, and every edit checks the hosts again against the fleet. Submitting adds the hosts that passed to the live fleet.",
		"The count badges are a templ component in the table's toolbar view hook (HookToolbarStart). They reload themselves with hx-get from a custom route whenever the table, a modal or Load sample sends the fleet-import event.", "iridium/pages/fleet/provision/provision.go", "iridium/pages/fleet/provision/inventory/table.go", "iridium/pages/fleet/provision/inventory/inventory.go", "iridium/telemetry/provision.go")
	add("fleet-login", "Fleet monitor login", "Both panels sign in to the same session, so an account signed in to the store is signed in here too.",
		"The page uses the same custom View around Iridium's example login form as the store's.", "iridium/panels/login.go", "iridium/panels/ops.go")
	definitions := map[string]string{
		"users": "user_resource.go", "products": "product_resource.go",
		"categories": "category_resource.go", "customers": "customer_resource.go",
		"orders": "order_resource.go", "shipments": "shipment_resource.go",
		"suppliers": "supplier_resource.go",
	}
	for resource, definition := range definitions {
		directory := "iridium/resources/" + resource + "/"
		operations := []string{"list", "create", "edit", "view"}
		if resource == "shipments" {
			operations = []string{"create", "edit"}
		}
		for _, operation := range operations {
			description := map[string]string{
				"list":   "The resource defines a GORM-backed table with native columns, search, sorting, filters, pagination and actions.",
				"create": "A native panel form validates the draft and persists it with FormSubmit.Save. The schema is shared with the edit and view pages.",
				"edit":   "A native record form loads the selected model, validates changes and saves them through Iridium's driver.",
				"view":   "The record page is a form of display fields: text, money and dates, badges, icons, colour swatches, images, key-value tables and repeaters, laid out in cards. Nothing on it can be saved. Native record actions open the edit page or delete the record with confirmation.",
			}[operation]
			paths := []string{directory + operation + ".go", directory + definition}
			if operation == "view" && resource != "categories" && resource != "shipments" {
				paths = append(paths, directory+"details.go")
			}
			if operation == "list" {
				statsFile := map[string]string{
					"users": "user_stats.go", "products": "product_stats.go",
					"customers": "customer_stats.go", "orders": "order_stats.go",
				}[resource]
				if statsFile != "" {
					paths = append(paths, directory+"widgets/"+statsFile)
				}
			}
			custom := ""
			switch resource + "-" + operation {
			case "orders-create":
				custom = "The wizard and line-item repeater use Iridium's layout packages. A custom review component reads the current form draft and displays its calculated total before submission."
			case "orders-list":
				custom = "The gear opens per-user table settings. Each maps to a per-request table option (DensityFn, InfiniteScrollFn, LiveFn, PersistFn, ExcludeFn and others), so one definition renders differently for each user. The table is Live by default: the fulfilment floor and other users change orders, and every change pushes a refresh to tables whose FEID starts with \"orders\"."
				paths = append(paths, "iridium/tablesettings/tablesettings.go")
			case "orders-view":
				custom = "The journey is a Stepper from the iridium-widget-gallery plugin. It polls, so it follows the order across the fulfilment floor, and a pending order's floor step has a Release button that runs a Go callback. NestedPages mounts the shipment pages beneath this order, and a TableWidget lists them. The shipment table's request-scoped driver limits it to this order."
			case "customers-view":
				custom = "The KPI tiles are a Metrics widget from the iridium-widget-gallery plugin, reading the customer named in the route. A TableWidget of this customer's orders sits in the page footer. Its request-scoped driver scopes the table to the customer named in the route."
			case "products-create", "products-edit":
				custom = "The margin panel is a FormCustom component computed from the live draft. The SKU uses live pattern and uniqueness validation, the stock hint is a DescriptionFn, and saving below cost asks for confirmation through RequiresConfirmationFn. Specifications are a FormKeyValue field: rows of keys and values saved as JSON in one column."
			case "products-view":
				custom = "The Supplied by table is the product side of a many-to-many relationship, built with Iridium's generic table builders."
				paths = append(paths, directory+"relations.go")
			case "suppliers-create", "suppliers-edit":
				custom = "Live validation: the email is checked for duplicates as you type, the lead time and rating describe their consequences, and Preferred is validated against the rating beside it. Trading terms are a FormKeyValue field with draggable rows."
			case "suppliers-view":
				custom = "Both relationships sit beneath the record: linked products (many-to-many, with link and unlink actions) and deliveries (has-many). The KPI tiles above are a Metrics widget from the iridium-widget-gallery plugin."
				paths = append(paths, "iridium/resources/products/relations.go", "iridium/resources/deliveries/delivery_resource.go")
			}
			add(resource+"-"+operation, resource+" / "+operation, description, custom, paths...)
		}
	}
	return pages
}

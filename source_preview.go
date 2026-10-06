package main

import (
	"embed"
	"encoding/json"
	"net/http"

	"github.com/iridiumgo/iridium/core/asset"
)

// Only the demo's public teaching examples are embedded, never configuration or local files.
//
//go:embed iridium/panels/*.go iridium/preview/button.go iridium/resources/users/user_resource.go iridium/resources/users/list.go iridium/resources/users/create.go iridium/resources/users/edit.go iridium/resources/users/view.go iridium/resources/users/widgets/user_stats.go iridium/resources/products/product_resource.go iridium/resources/products/list.go iridium/resources/products/create.go iridium/resources/products/edit.go iridium/resources/products/view.go iridium/resources/products/widgets/product_stats.go iridium/resources/appointments/appointment_resource.go iridium/resources/appointments/list.go iridium/resources/appointments/create.go iridium/resources/appointments/edit.go iridium/resources/appointments/view.go iridium/resources/appointments/widgets/appointment_stats.go iridium/widgets/stat_widgets.go public/runtime/source.js public/runtime/source.css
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
		asset.JSURL("demo-source", "/runtime/source.js").Defer(),
		asset.CSSURL("demo-source", "/runtime/source.css"),
	)
	// Static hosting serves these paths directly; the native server uses the same embedded assets.
	for _, name := range []string{"source.js", "source.css"} {
		mux.HandleFunc("GET /runtime/"+name, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, demoSource, "public/runtime/"+name)
		})
	}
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
		for _, path := range paths {
			code, err := demoSource.ReadFile(path)
			if err != nil {
				panic(err)
			}
			page.Files = append(page.Files, sourceFile{Path: path, Code: string(code)})
		}
		pages[id] = page
	}
	add("dashboard", "Dashboard", "A panel page composed from Iridium's statistics and chart widgets. Each widget reads the current database when it renders.",
		"The getting-started cards are custom templ content, attached through CustomPanelPage.Content. The surrounding page, navigation, actions and widgets use Iridium.",
		"iridium/panels/dashboard.go", "iridium/widgets/stat_widgets.go", "iridium/panels/chart_widget.go", "iridium/panels/guide.go")
	add("login", "Login", "Iridium's example login form authenticates the seeded account using the real session and CSRF flow.",
		"The login page's introductory text and layout use a custom View around the native form. The browser runtime and this source drawer are custom demo infrastructure.",
		"iridium/panels/login.go", "iridium/panels/admin.go")
	for _, resource := range []string{"users", "products", "appointments"} {
		directory := "iridium/resources/" + resource + "/"
		definition := map[string]string{"users": "user_resource.go", "products": "product_resource.go", "appointments": "appointment_resource.go"}[resource]
		for _, operation := range []string{"list", "create", "edit", "view"} {
			description := map[string]string{
				"list":   "The resource defines a GORM-backed table with native columns, search, sorting, filters, pagination and actions.",
				"create": "A native panel form validates the draft and persists it with FormSubmit.Save. The schema is shared with the edit and view pages.",
				"edit":   "A native record form loads the selected model, validates changes and saves them through Iridium's driver.",
				"view":   "The shared form is disabled for reading. Native record actions open the edit page or delete the record with confirmation.",
			}[operation]
			paths := []string{directory + operation + ".go", directory + definition}
			if operation == "list" {
				statsFile := map[string]string{"users": "user_stats.go", "products": "product_stats.go", "appointments": "appointment_stats.go"}[resource]
				paths = append(paths, directory+"widgets/"+statsFile)
			}
			add(resource+"-"+operation, resource+" / "+operation, description, "", paths...)
		}
	}
	return pages
}

# Iridium Demo

An Iridium v0.1.0-alpha.4 application that runs either as a native Go server or entirely in a browser service worker. The browser build uses pure-Go SQLite through ncruces/go-sqlite3 and gormlite, keeping the same GORM resources, forms, authentication and SSE notifications.

## Static browser build

Use Go 1.27 or newer and Node 22 or newer. The private Iridium modules must already be available in your Go module cache, or accessible through your configured GitHub credentials.

```sh
export GOPRIVATE='github.com/iridiumgo/*,github.com/goiridium/*'
npm run build
npm run test:wasm
npm run test:runtime
npm run preview
```

The build runs native vet and tests, then compiles WASM with a single Go compilation job. It writes `dist/`, including a hashed, gzipped WASM file, the matching `wasm_exec.js`, Iridium assets, the loader, service worker, manifest, and Pages configuration. The uncompressed binary stays in `.cache/`; it is not deployed. Set `GOPROXY=off` to build entirely from the module cache.

The preview is a plain static server at `http://localhost:8791/admin`. It has no Go backend. Any static server with an SPA fallback to `index.html` can serve `dist/`; service workers require HTTPS or localhost.

Upload the contents of `dist/` to the Cloudflare Pages project serving [demo.goiridium.dev](https://demo.goiridium.dev). No Pages Functions, Workers backend, database binding or secrets are needed. If Pages builds the artifact itself, its build environment needs Go, Node and private module access. Alternatively, build locally or in CI and upload `dist/` directly.

The first-visit launch page explains WebAssembly and waits for **Download & launch** before starting the WASM download. It shows the compressed size, received bytes, percentage, and startup state, with a retry button if startup fails. Open `/runtime/launch.html` to revisit the launch screen. The loader preserves deep links and defaults `/` to `/admin`. Existing `/runtime/*` and `/static/assets/*` files are served directly. The service worker sends every other same-origin request to the Go handler. The Pages SPA fallback uses `index.html`; do not add a top-level `404.html`. Hashed WASM is immutable, while the worker and manifest use `no-cache`.

## Demo account and data

Sign in with **demo@goiridium.dev**, password **iridium-demo**. The login page fills in both credentials, shows them, and explains the browser lifetime. Signing in still uses the real authentication flow.

The browser demo defaults to dark mode. The theme switcher saves the visitor's choice for later visits.

Each browser keeps its database, login session and uploaded files in its service worker's memory. Tabs in the same browser profile and origin share that worker. Data resets when the browser stops or restarts the worker, or loads a new build. A visible tab sends keep-alive messages, but the browser still controls the worker's lifetime. There is no persistence or shared server data.

Uploads are limited to 5 MiB each and 64 MiB total. Temporary uploads belong to their form draft, expire after 30 minutes, and become readable only after saving the record. Browser signing and encryption keys are fixed public demo constants; they are not production secrets. Browser passwords use bcrypt's minimum cost to keep startup fast. The real login and form authentication remain active.

## Explore the application

The dashboard links to three working resources. **Users** demonstrates role tabs, name/email search, account creation, password-preserving edits and profile uploads. **Products** demonstrates low-stock filters, a real **Restock 10** row action, inventory-value bulk actions and image uploads. **Appointments** demonstrates status tabs, a real **Mark completed** row action, searchable owners, live draft fields, date-range validation and attachments. Statistics and the dashboard chart read the current database when their page renders, including changes made through these actions.

Every list, create, edit and view page has a **View code** button in its header. The drawer shows the actual embedded Go files for that particular page, its shared resource schema and its widgets. File tabs, Go syntax highlighting and **Copy code** make the examples usable without leaving the application. The login page also exposes its implementation. The source endpoint accepts only catalogue IDs; it cannot read arbitrary files or configuration.

Resources use the published alpha 4 APIs: generated aliases for Iridium's builders, the GORM driver, panel table/form/record pages, native columns and filters, form schemas and `FormSubmit.Save`, action callbacks, confirmation dialogs, statistics/chart widgets and notifications. There is no patched framework or local module replacement.

The custom extensions are explicitly identified in the preview: the dashboard's getting-started cards use `CustomPanelPage.Content`, and the login introduction uses a custom `View` around the native login form. The source drawer is custom JavaScript/CSS attached with `HeaderComponents` and Iridium's asset registration API. The WebAssembly bridge, service worker, launcher and in-memory upload store are demo infrastructure.

## Native server

```sh
go run . -addr 127.0.0.1:8080
```

The native build retains the disk SQLite database and local upload driver. A fresh database seeds the demo account; an existing database keeps its existing users. Native passwords use the normal bcrypt cost. Optional base64 `IRIDIUM_APP_KEY` and `IRIDIUM_APP_ENCRYPTION_KEY` values keep native sessions stable across restarts; otherwise each run generates fresh keys.

## Verification

`npm run build` runs `go vet` and `go test` before producing the static artifact. Native tests exercise real HTTP login, CSRF rejection, product creation/editing/deletion, restocking, appointment completion, refreshed statistics, actual source previews, password preservation, and upload ownership and byte limits. `npm run test:wasm` instantiates the compiled binary in Node with the browser runtime, measures startup, and exercises the real GORM tables and form routes, file uploads, charts, live fields, invalid appointment dates, source previews and streamed notifications.

`npm run test:runtime` runs the actual service worker in Node with a mocked static network. It checks download byte progress, split gzip chunks, concurrent boot messages, network exclusions, request limits, and a build restart while an SSE stream is open. `npm run test:launch` checks that the launcher waits for a click, displays progress, retries failed startup, and preserves deep links.

`npm run test:source` exercises the actual drawer script with a simulated DOM: inert source rendering, syntax highlighting, file switching and copying, focus restoration, page swaps, cancelled requests and recovery after a failed load.

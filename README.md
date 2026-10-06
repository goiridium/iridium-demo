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

## Native server

```sh
go run . -addr 127.0.0.1:8080
```

The native build retains the disk SQLite database and local upload driver. A fresh database seeds the demo account; an existing database keeps its existing users. Native passwords use the normal bcrypt cost. Optional base64 `IRIDIUM_APP_KEY` and `IRIDIUM_APP_ENCRYPTION_KEY` values keep native sessions stable across restarts; otherwise each run generates fresh keys.

## Verification

`npm run build` runs `go vet` and `go test` before producing the static artifact. Native tests exercise real HTTP login, CSRF rejection, product creation/editing/deletion, password preservation, and upload ownership and byte limits. `npm run test:wasm` instantiates the compiled binary in Node with the browser runtime, measures startup, and exercises the real GORM tables and form routes, file uploads, charts, live fields, and streamed notifications.

`npm run test:runtime` runs the actual service worker in Node with a mocked static network. It checks download byte progress, split gzip chunks, concurrent boot messages, network exclusions, request limits, and a build restart while an SSE stream is open. `npm run test:launch` checks that the launcher waits for a click, displays progress, retries failed startup, and preserves deep links.

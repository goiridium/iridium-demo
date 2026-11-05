# Iridium Demo

Northwind Store is a working showcase of Iridium v0.1.0-alpha.19 plus its unreleased display and key-value fields (main at `6b5344c`), and of the [iridium-widget-gallery](https://github.com/goiridium/iridium-widget-gallery) plugin. It runs either as a native Go server or entirely in a browser service worker. The browser build uses pure-Go SQLite through ncruces/go-sqlite3 and gormlite, keeping the same GORM resources, forms, authentication, background work and SSE updates.

To publish it, see [DEPLOY.md](DEPLOY.md).

## Static browser build

Use Go 1.27 or newer and Node 22 or newer. The private Iridium modules must already be available in your Go module cache, or accessible through your configured GitHub credentials.

```sh
export GOPRIVATE='github.com/iridiumgo/*,github.com/goiridium/*'
npm run build
npm run test:wasm
npm run test:runtime
npm run test:launch
npm run test:source
npm run preview
```

The build runs native `go test ./...` with its standard vet checks, then compiles WASM. These steps run sequentially, using Go's normal core count. It writes `dist/`, including a hashed, gzipped WASM file, the matching `wasm_exec.js`, Iridium assets, catalogue illustrations, the loader, service worker, manifest, and Pages configuration. The uncompressed binary stays in `.cache/`; it is not deployed. The build stops if the compressed WASM exceeds Cloudflare Pages' 25 MiB file limit. It is about 18.3 MiB; each new form or table model type adds roughly half a MiB, so watch the build's size line. Set `GOPROXY=off` to build entirely from the module cache.

The preview is a plain static server at `http://localhost:8791/admin`. It has no Go backend. Any static server with an SPA fallback to `index.html` can serve `dist/`; service workers require HTTPS or localhost.

The first-visit launch page explains WebAssembly and waits for **Download & launch** before starting the WASM download. It shows the compressed size, received bytes, percentage, and startup state, with a retry button if startup fails. Open `/runtime/launch.html` to revisit the launch screen. The loader preserves deep links and defaults `/` to `/admin`. Existing `/runtime/*` and `/static/assets/*` files are served directly. The service worker sends every other same-origin request to the Go handler. The Pages SPA fallback uses `index.html`; do not add a top-level `404.html`. Hashed WASM is immutable, while the worker and manifest use `no-cache`.

## Demo account and data

Sign in with **demo@goiridium.dev**, password **iridium-demo**. The login page fills in both credentials, shows them, and explains the browser lifetime. Signing in still uses the real authentication flow.

The browser demo defaults to dark mode. The header switches between light and dark mode and between sidebar and top navigation. **Appearance** in the account menu, and the palette row on **Explore Iridium**, switch between five themes: Northwind (Iridium's built-in theme), Ocean, Forest, Graphite and Rose. Each has light and dark variants, and the choice is saved in the browser.

Sign out and use **maria@northwind.dev**, with the same password, to try the staff role. Staff can work with the store; account management, deletions, bulk product archiving and order cancellation require an administrator. The server checks these permissions on direct requests as well as hiding the controls.

Each browser keeps its database, login session and uploaded files in its service worker's memory. Tabs in the same browser profile and origin share that worker. Data resets when the browser stops or restarts the worker, or loads a new build. A visible tab sends keep-alive messages, but the browser still controls the worker's lifetime. There is no persistence or shared server data.

Uploads are limited to 5 MiB each and 64 MiB total. Temporary uploads belong to their form draft, expire after 30 minutes, and become readable only after saving the record. Browser signing and encryption keys are fixed public demo constants; they are not production secrets. Browser passwords use bcrypt's minimum cost to keep startup fast. The real login and form authentication remain active.

## A store that keeps moving

A background goroutine runs the **fulfilment floor** for the life of the process, in the native server and in the browser's service worker alike. Six packing benches claim orders in processing, pick, pack and label them, then ship them with a carrier and tracking number. When benches sit idle, the dispatcher releases the oldest pending order. A new web order arrives roughly every 45 seconds while fewer than five are pending; priority orders also reach the administrator's inbox. Shipments are delivered, and their orders completed, two minutes later.

Every change pushes an SSE refresh, so the floor, the order tables and the activity log update in every open tab without polling. Releasing an order yourself, from its row, the inbox or the floor, earns a notification when it ships. An order's edit form warns if the floor ships it while you are editing. **Pause floor** stops the simulation. Set `DEMO_FLOOR=off` to start without it.

## Explore the application

Start with **Overview**, a dashboard built from the [iridium-widget-gallery](https://github.com/goiridium/iridium-widget-gallery) plugin: KPI tiles with sparklines and changes against the previous 30 days, a status board of the six packing benches, gauges for the day, the order pipeline as one coloured bar, a feed of the latest activity, best sellers, stock meters, a tracker of each carrier's recent shipments, a calendar heatmap of busy days, quick links, and a checklist that ticks itself off as you try the store. The widgets read the store on every request and several poll to stay current. Their buttons run Go callbacks: **Take a web order** places an order and refreshes the feed, pipeline and floor; each working bench can be expedited and the floor paused; and while products are below their reorder point a callout offers to restock them, then hides itself. Iridium's own charts and a live order table sit beneath. **Explore Iridium** provides a guided tour with links to each working example and its implementation.

- **Control room:** a multiview built with the [iridium_layout_manager](https://github.com/asosick/iridium_layout_manager) plugin. A new session starts from a default arrangement of live tables, stats, charts and a dynamic block over two pages; unlock it to add, drag, resize or remove widgets. The arrangement is kept in the session.
- **Warehouse:** navigation three levels deep, Warehouse, then a hall, then an aisle. Every aisle link opens one record page chosen by its route parameters. The form edits an in-memory layout through a slice driver, Previous and Next step between aisles, and a live table shows each bin's stock. Closing an aisle moves its bins to the hall's open aisles.
- **System logs** (native server only): the [iridium-logger](https://github.com/asosick/iridium-logger) plugin streams the server's own logfmt files, store events and HTTP requests, with level toggles, search and download. The browser build has no filesystem, so it leaves the page out.
- **Fulfilment floor:** a Live table over in-memory benches with progress bars, stage badges, highlighted priority rows and an expedite action. A second live table lists the orders in processing and the bench holding each.
- **Receive stock:** an upload form above two tables. Choose a supplier and upload a delivery note (a sample CSV for the chosen supplier is one click away). The file is parsed as soon as it finishes uploading: a preview table, served by a slice driver, checks every line for unknown SKUs, invalid quantities, duplicates, cost changes, archived products and products new to the supplier. A live summary beside the form explains what will happen. Receiving asks for confirmation when lines will be skipped, then adds stock, updates unit costs, links new products to the supplier and records the delivery.
- **Activity log:** a date picker chooses which day to load. It is a table filter whose value the table's `DriverFn` reads, loading that day's entries into a slice driver, as an app would open one day's log file. Only days with entries can be picked; the picker defaults to today and shows the chosen day. Today's entries arrive live.
- **Record pages:** every View page is a form of Iridium's display fields instead of a disabled edit form. Values read as what they are: money, dates, coloured status and tier badges, check and cross icons, colour swatches, pictures and round avatars, mail and phone links, copyable SKUs and references, a table of key-value pairs, and repeaters of line items. Dotted names (`Customer.Name`, `Category.Name`, `Supplier.Name`) show related records, and `State` shows computed values such as a product's sale price and margin. An order's page adds a **Journey** stepper from the widget gallery that polls as the floor packs the order and releases a pending one; customer and supplier pages add KPI tiles.
- **Suppliers:** a many-to-many relationship with products. A supplier's page lists its products, with a modal to link more and a row action to unlink, plus its deliveries (has-many). A product's page shows the other side. The form validates live: duplicate emails, lead-time advice, and a cross-field rule keeping low-rated suppliers from being preferred. Trading terms (account, payment, Incoterms) are a key-value field with draggable rows.
- **Deliveries:** the receiving history, with a dotted `Supplier.Name` relationship column and a read-only view of each delivery's lines.
- **Table settings:** the gear on the order table opens settings saved to your account: row density, infinite scrolling or page controls, live updates, remembered filters, status-coloured rows, removable columns, column reordering, multi-column sorting, sort labels, and the row menu's position and right-click opening. Each maps to one of Iridium's per-request table options, so one definition renders differently for each user. The activity log and deliveries scroll infinitely by default.
- **Products:** illustrated catalogue, search, sorting, pagination, price/category/stock filters, resizable and hideable columns, inline status editing, create and edit forms in modals over the table (clicking a row edits it; View opens the product page and its full edit page), a quick-edit modal, restocking, featured products, bulk actions, SKU and margin columns. The form validates the SKU as you type, suggests one when a category is picked, warns about low stock, and shows a live margin panel from the price, cost and discount; saving below cost asks for confirmation. Specifications are a key-value field: add, remove and drag rows of keys and values, saved in order as JSON in one column; a repeated key is refused.
- **Categories:** a hierarchy with colour swatches, parent filters and live name-to-slug filling that preserves a manually chosen slug. Cyclic category ancestry is rejected.
- **Customers:** loyalty tiers, contact details, avatars and a table of each customer's orders. Customers are created and edited in modals over the table: clicking a row edits it, and View opens the customer's page.
- **Orders:** a live order list with status-tinted rows and a grouped row menu, a three-step wizard with remote customer/product search, repeatable line items, duplication, reordering and collapse controls, live discounted prices, quantity validation, a final total review, priority flags, notes, status actions and bulk operations.
- **Shipments:** create and edit pages nested beneath an order, tracking numbers, carrier selection and a delivery action. A request-scoped driver binds new shipments to their parent and prevents access through a different order's URL.
- **Team:** role filters, account creation, password-preserving edits and profile uploads, with administrator-only management and protection against deleting the signed-in account.
- **Notifications:** immediate toasts and persisted inbox entries with working **View order** and **Mark processing** buttons. SSE delivers notifications through the same browser runtime.

Statistics and charts query the current database when their page renders. Row and bulk actions refresh their tables. Deletion actions retain products, categories, customers, orders and suppliers that still have related records and explain how to proceed. Catalogue illustrations are bundled SVGs, so the seeded store does not depend on remote image services.

Every page has a **View code** button in its header. The drawer shows the actual embedded Go files for that particular page, its shared resource schema and its widgets. File tabs, Go syntax highlighting and **Copy code** make the examples usable without leaving the application. The login page also exposes its implementation. The source endpoint accepts only catalogue IDs; it cannot read arbitrary files or configuration.

Resources use Iridium's published APIs: generated aliases for Iridium's builders, the GORM and slice drivers, panel table/form/record pages, native columns and filters, form schemas and `FormSubmit.Save`, live fields and validation, action callbacks, confirmation dialogs, statistics/chart/table widgets, display fields, key-value fields, SSE table refreshes, record-change advisories, themes and notifications. There is no patched framework or local module replacement.

The custom extensions are identified in the source preview: the overview's welcome banner and the tour cards use `CustomPanelPage.Content`; the overview's dashboard and the record pages' stepper and KPI tiles come from the widget gallery plugin; the order review, receiving summary and margin panel read the form draft through custom field components; and the login introduction uses a custom `View` around the native login form. The source drawer is custom JavaScript/CSS attached with `HeaderComponents` and Iridium's asset registration API. A small panel interaction script prevents the inbox opener's click from also dismissing the inbox. It also uses Alpine's initialisation hook to give each native chart a single component scope, so navigating away releases its theme listener. This script loads before Alpine starts. The WebAssembly bridge, service worker, launcher and in-memory upload store are demo infrastructure.

## Native server

```sh
go run . -addr 127.0.0.1:8080
```

The native build retains the disk SQLite database and local upload driver, and writes log files to `storage/logs` for the System logs page. A fresh database seeds 30 products, 12 customers, 12 team members, six suppliers, a category hierarchy, 15 orders, sample shipments and deliveries, and two weeks of activity. An existing database keeps its data and gains SKUs, costs, suppliers and activity it lacks. Native passwords use the normal bcrypt cost. Optional base64 `IRIDIUM_APP_KEY` and `IRIDIUM_APP_ENCRYPTION_KEY` values keep native sessions stable across restarts; otherwise each run generates fresh keys.

## Verification

`npm run build` runs `go test ./...` before producing the static artifact. Native tests exercise real HTTP login, CSRF rejection, CRUD and restocking, live slug and price filling, order totals and status advancement, nested shipment creation/editing, forged parent rejection, administrator restrictions, referenced-record deletion protection, refreshed statistics, actual source previews, password preservation, and upload ownership and byte limits. They also upload and receive a delivery note through its live preview and confirmation, load the activity log by day, step the fulfilment floor until it ships every order in processing, check supplier validation and product linking, create and edit in modals, save per-user table settings, walk and edit the warehouse aisles, render the control room, stream the log files, follow notification buttons to their order, check every theme token has a dark value, render every record page as display fields, save and reject key-value rows, run the overview's web-order and restock buttons, and release a pending order from its journey.

`npm run test:wasm` instantiates the compiled binary in Node with the browser runtime (with the floor switched off), measures startup, and exercises the real resource pages, GORM tables, search/filter/sort/pagination, uploads and publication, charts, live fields, repeaters and order totals, invalid quantities, nested shipments, source previews and streamed notifications. These checks submit the rendered forms and inspect their downstream effects.

`npm run test:runtime` runs the actual service worker in Node with a mocked static network. It checks download byte progress, split gzip chunks, concurrent boot messages, network exclusions, request limits, and a build restart while an SSE stream is open. `npm run test:launch` checks that the launcher waits for a click, displays progress, retries failed startup, and preserves deep links.

`npm run test:source` exercises the actual drawer script with a simulated DOM: inert source rendering, syntax highlighting, file switching and copying, focus restoration, page swaps, cancelled requests and recovery after a failed load.

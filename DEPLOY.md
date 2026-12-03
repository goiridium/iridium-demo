# Deploying the demo

The demo is a static site served by a Cloudflare Worker with static assets. Each visitor downloads the Go application as
WebAssembly, and a service worker runs it, with its SQLite database, in their browser. The Worker has no script of its
own: no database bindings, secrets or server code. Every visitor gets their own copy of the store, so nobody sees anyone
else's changes.

`wrangler.jsonc` describes the Worker: its name, the `dist/` directory it serves and the custom domain it answers on.

## 1. Check the Iridium version

`go.mod` names the Iridium release the demo is built with. When moving to a newer one, read the core's `MIGRATING.md`
for the breaking changes. Move the Iridium add-ons (widget gallery, layout manager, logger) to their releases for the
same Iridium version in the same `go get`, or the module won't resolve.

Keep `go.mod` free of `replace` lines when you deploy. A local replacement builds on your machine but nowhere else.
`dist/runtime/manifest.json` records the Iridium version each build used.

## 2. Tools and access

- Go (the version in `go.mod`) and Node 22 or newer.
- A Cloudflare account that can edit the Worker serving the demo's domain. Sign in once with `npx wrangler login`.

## 3. Build and check

```sh
npm run build
npm run test:wasm
npm run test:runtime
npm run test:launch
npm run test:source
npm run preview
```

- `npm run build` runs the Go tests, compiles the WASM and writes the deployable site to `dist/`.
- Cloudflare serves no static asset larger than 25 MiB, so the build stops if the compressed WASM would exceed that.
  Each new form or table model type adds roughly half a MiB; watch the build's size line.
- `npm run preview` serves `dist/` at http://localhost:8791/admin, with the same routing the Worker uses. Click
  **Download & launch** and sign in with the prefilled credentials.

## 4. Deploy

```sh
npx wrangler deploy
```

This uploads the contents of `dist/` as a new version of the Worker and makes it live on the custom domain. Only files
that changed are uploaded.

## 5. Check the live site

1. Open the demo. The launcher shows the download size. Launch it and sign in.
2. Open `/runtime/manifest.json` and confirm the Iridium version and WASM file name.
3. Visit **Fulfilment floor** and watch a bench progress, and open **Receive stock** and upload the sample note.

Returning visitors pick up the new build automatically. The service worker sees a new WASM hash and restarts, which also
resets that browser's copy of the store; this is expected.

## What the deployment contains

`dist/_headers` and `dist/_redirects` are part of the upload:

- **Caching:** the hashed `runtime/iridium.<hash>.wasm.gz` is cached as immutable. The service worker, manifest and
  runtime scripts are served `no-cache`, so a deploy takes effect on the next visit.
- **Routing:** `/admin` and `/admin/*` are served `index.html`, which starts the service worker and then hands every
  request to the Go handler.
- **HTTPS:** service workers require it, and the custom domain always serves over HTTPS.

## Rolling back

Cloudflare keeps every version of the Worker. `npx wrangler deployments list` shows them, and
`npx wrangler rollback <version-id>` makes an earlier one live again. The Worker's **Deployments** tab in the dashboard
does the same. Visitors receive that build on their next visit.

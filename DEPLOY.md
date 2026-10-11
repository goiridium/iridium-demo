# Deploying the demo

The demo is published as static files on Cloudflare Pages. Each visitor downloads the Go application as WebAssembly, and a service worker runs it, with its SQLite database, in their browser. Nothing runs on a server: no Pages Functions, Workers, database bindings or secrets are needed. Every visitor gets their own copy of the store, so nobody sees anyone else's changes.

## 1. Check the Iridium version

`go.mod` requires `github.com/iridiumgo/iridium v0.1.0-alpha.6`. That release carries the fixes the demo relies on: the spacing below header widgets, and the date filter's per-request defaults and display. Keep `go.mod` free of `replace` lines when you deploy. A local replacement builds on your machine but nowhere else. `dist/runtime/manifest.json` records the Iridium version each build used.

## 2. Tools and access

- Go 1.27 or newer and Node 22 or newer.
- Read access to the private module `github.com/iridiumgo/iridium`:

  ```sh
  export GOPRIVATE='github.com/iridiumgo/*,github.com/goiridium/*'
  git config --global url."git@github.com:".insteadOf "https://github.com/"
  ```

  The second line lets `go` fetch over your SSH key. With the module already in your cache, `GOPROXY=off` builds offline.
- A Cloudflare account that can edit the Pages project serving demo.goiridium.dev.

## 3. Build and check

```sh
npm run build
npm run test:wasm
npm run test:runtime
npm run test:launch
npm run test:source
npm run preview
```

- `npm run build` runs the Go tests, compiles the WASM and writes the deployable site to `dist/`. That is about 66 files and 24 MB.
- The build stops if the compressed WASM would exceed Pages' 25 MiB per-file limit. Today it is about 23.6 MiB, and each new form or table model type adds roughly half a MiB, so watch the build's size line.
- `npm run preview` serves `dist/` at http://localhost:8791/admin, the same way Pages will. Click **Download & launch** and sign in with the prefilled credentials.

## 4. Upload to Pages

Choose one of these. Each uploads the contents of `dist/` as a new deployment. Pages' own build step is not used, because its build image would need Go 1.27 and access to the private Iridium module.

### Wrangler (recommended)

```sh
npx wrangler login
npx wrangler pages deploy dist --project-name <pages-project> --branch main
```

- Replace `<pages-project>` with the name of the Pages project behind demo.goiridium.dev. `npx wrangler pages project list` shows it.
- A deploy to the production branch (`main`) goes live on the custom domain.
- To get a preview URL first, use another branch name, for example `--branch preview`.
- For a brand-new project, create it once first: `npx wrangler pages project create <pages-project> --production-branch main`.

### Dashboard

1. Open **Workers & Pages**, then the project.
2. Choose **Create deployment** and drag the `dist` folder in. Upload its contents; the folder itself must not become an extra path level.
3. Deploy to the production environment.

### GitHub Actions

To deploy on every push to `main`, give a workflow these:

- Go 1.27 and Node 22.
- A read-only deploy key or token for `iridiumgo/iridium`.
- `CLOUDFLARE_API_TOKEN`, with the **Cloudflare Pages: Edit** permission.
- `CLOUDFLARE_ACCOUNT_ID`.

```yaml
name: Deploy demo
on:
  push:
    branches: [main]
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: '1.27' }
      - uses: actions/setup-node@v4
        with: { node-version: '22' }
      - name: Private Go modules
        run: git config --global url."https://x-access-token:${{ secrets.IRIDIUM_MODULE_TOKEN }}@github.com/".insteadOf "https://github.com/"
      - run: npm run build
        env:
          GOPRIVATE: github.com/iridiumgo/*,github.com/goiridium/*
      - run: npm run test:wasm && npm run test:runtime && npm run test:launch && npm run test:source
      - uses: cloudflare/wrangler-action@v3
        with:
          apiToken: ${{ secrets.CLOUDFLARE_API_TOKEN }}
          accountId: ${{ secrets.CLOUDFLARE_ACCOUNT_ID }}
          command: pages deploy dist --project-name <pages-project> --branch main
```

## 5. Check the live site

1. Open https://demo.goiridium.dev. The launcher shows the download size. Launch it and sign in.
2. Open https://demo.goiridium.dev/runtime/manifest.json and confirm the Iridium version and WASM file name.
3. Visit **Fulfilment floor** and watch a bench progress, and open **Receive stock** and upload the sample note.

Returning visitors pick up the new build automatically. The service worker sees a new WASM hash and restarts, which also resets that browser's copy of the store; this is expected.

## What the deployment contains

`dist/_headers` and `dist/_redirects` are part of the upload:

- **Caching:** the hashed `iridium.<hash>.wasm.gz` is cached as immutable. The service worker, manifest and runtime scripts are served `no-cache`, so a deploy takes effect on the next visit.
- **Routing:** `/admin` and `/admin/*` fall back to `index.html`, which starts the service worker and then hands every request to the Go handler.
- **No `404.html`:** don't add a top-level `404.html`, or Pages will stop using the SPA fallback.
- **HTTPS:** service workers require it. Pages always serves over HTTPS.

## Rolling back

Pages keeps every deployment. Under the project's **Deployments** tab, open an earlier production deployment and choose **Rollback to this deployment**. Visitors receive that build on their next visit.

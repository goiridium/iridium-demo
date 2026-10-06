// Builds a static Pages artifact using the cached private Iridium module.
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import zlib from 'node:zlib';

const root = path.resolve(import.meta.dirname, '..');
const dist = path.join(root, 'dist');
const cache = path.join(root, '.cache');
const env = { ...process.env, GOWORK: 'off', GOMAXPROCS: '2', GOFLAGS: '-p=1 -mod=readonly',
  GOPRIVATE: [process.env.GOPRIVATE, 'github.com/iridiumgo/*', 'github.com/goiridium/*'].filter(Boolean).join(',') };
const go = (args, extra = {}) => execFileSync('go', args, { cwd: root, env: { ...env, ...extra }, encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] });
const started = Date.now();
fs.mkdirSync(cache, { recursive: true });
if (!process.argv.includes('--skip-checks')) {
  process.stdout.write('Checking native code…\n');
  go(['vet', './...']);
  process.stdout.write(go(['test', './...']));
}
process.stdout.write('Building browser WASM…\n');
go(['build', '-trimpath', '-ldflags=-s -w', '-o', path.join(cache, 'iridium.wasm'), '.'], { GOOS: 'js', GOARCH: 'wasm', CGO_ENABLED: '0' });
const wasm = fs.readFileSync(path.join(cache, 'iridium.wasm'));
const gz = zlib.gzipSync(wasm, { level: 9 });
if (gz.length > 25 * 1048576) throw new Error('Compressed WASM exceeds the Cloudflare Pages 25 MiB file limit');
const hash = createHash('sha256').update(gz).digest('hex').slice(0, 16);
const name = `iridium.${hash}.wasm.gz`;
fs.rmSync(dist, { recursive: true, force: true });
fs.cpSync(path.join(root, 'public'), dist, { recursive: true });
const rt = path.join(dist, 'runtime');
fs.copyFileSync(path.join(dist, 'index.html'), path.join(rt, 'launch.html'));
fs.writeFileSync(path.join(rt, name), gz);
const goroot = go(['env', 'GOROOT']).trim();
fs.copyFileSync(path.join(goroot, 'lib/wasm/wasm_exec.js'), path.join(rt, 'wasm_exec.js'));
const [irDir, irVersion] = go(['list', '-m', '-f', '{{.Dir}}\n{{.Version}}', 'github.com/iridiumgo/iridium']).trim().split('\n');
const assets = path.join(dist, 'static/assets');
fs.cpSync(path.join(irDir, 'static/assets'), assets, { recursive: true, filter: src => !/\.(br|gz)$/.test(src) });
for (const [p, directory] of walk(assets)) fs.chmodSync(p, directory ? 0o755 : 0o644);
fs.writeFileSync(path.join(rt, 'manifest.json'), JSON.stringify({ wasm: name, iridium: irVersion, go: go(['version']).trim(), rawBytes: wasm.length, gzipBytes: gz.length }, null, 2) + '\n');
const worker = path.join(dist, 'sw.js');
fs.writeFileSync(worker, fs.readFileSync(worker, 'utf8').replace('__IRIDIUM_BUILD__', hash));
for (const [p, directory] of walk(dist)) if (!directory && fs.statSync(p).size > 25 * 1048576) throw new Error(`${p} exceeds the Pages file limit`);
const mb = n => (n / 1048576).toFixed(2) + ' MiB';
console.log(`Iridium ${irVersion}: ${mb(wasm.length)} raw → ${mb(gz.length)} gzip; ${((Date.now()-started)/1000).toFixed(1)}s build`);

function* walk(directory) {
  yield [directory, true];
  for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
    const p = path.join(directory, entry.name);
    if (entry.isDirectory()) yield* walk(p);
    else yield [p, false];
  }
}

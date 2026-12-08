// Exercises worker routing, concurrent startup and restart with the real WASM.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import { webcrypto } from 'node:crypto';

const root = path.resolve(import.meta.dirname, '..');
let manifest = JSON.parse(fs.readFileSync(path.join(root, 'dist/runtime/manifest.json')));
const gzip = fs.readFileSync(path.join(root, 'dist/runtime', manifest.wasm));
const handlers = new Map();
let downloads = 0;
// The browser kept a 404 for a build it asked for before the edge had it.
let cachedNotFound = false;
globalThis.crypto ??= webcrypto;
globalThis.self = globalThis;
globalThis.location = new URL('http://localhost');
globalThis.addEventListener = (name, handler) => handlers.set(name, handler);
globalThis.importScripts = () => vm.runInThisContext(fs.readFileSync(path.join(root, 'dist/runtime/wasm_exec.js'), 'utf8'));
globalThis.fetch = async (url, options = {}) => {
  if (url === '/runtime/manifest.json') return Response.json(manifest);
  assert.equal(url, '/runtime/' + manifest.wasm, 'Only the runtime goes to the network');
  if (cachedNotFound && options.cache !== 'reload') return new Response('Not found', { status: 404 });
  downloads++;
  let offset = 0;
  return new Response(new ReadableStream({ pull(controller) {
    if (offset === gzip.length) return controller.close();
    const end = Math.min(gzip.length, offset === 0 ? 1 : offset + 65536);
    controller.enqueue(gzip.subarray(offset, end));
    offset = end;
  } }));
};
vm.runInThisContext(fs.readFileSync(path.join(root, 'dist/sw.js'), 'utf8'));

async function boot() {
  let pending;
  let reply;
  const progress = [];
  handlers.get('message')({ data: 'boot', waitUntil(value) { pending = value; }, source: { postMessage(value) {
    if (value.type === 'iridium-progress') progress.push(value);
    else reply = value;
  } } });
  await pending;
  assert.equal(reply.type, 'iridium-ready', reply.message);
  return { ...reply, progress };
}

function request(route, options) {
  let response;
  handlers.get('fetch')({ request: new Request('http://localhost' + route, options), respondWith(value) { response = value; } });
  return response;
}

let reader;
try {
  const [first, second] = await Promise.all([boot(), boot()]);
  assert.equal(first.instance, second.instance, 'Concurrent boot messages must share one database');
  assert.equal(downloads, 1);
  for (const boot of [first, second]) {
    const received = boot.progress.filter(p => p.phase === 'download');
    assert.equal(received[0].loaded, 0);
    assert(received.some(p => p.loaded > 0 && p.loaded < gzip.length), 'Visitors must see intermediate download progress');
    assert.equal(received.at(-1).loaded, gzip.length, 'Progress must count the compressed bytes actually received');
    assert(received.every((p, i) => p.total === gzip.length && (i === 0 || p.loaded >= received[i-1].loaded)));
    assert.equal(boot.progress.at(-1).phase, 'starting', 'Download completion must move to Go startup');
  }
  for (const route of ['/sw.js', '/runtime/manifest.json', '/runtime/launch.html', '/runtime/launch.css', '/runtime/source.js', '/runtime/source.css', '/static/assets/example.js', '/cdn-cgi/challenge-platform/scripts/jsd/main.js']) {
    assert.equal(request(route), undefined, route + ' must bypass Go');
  }
  const login = await request('/admin/login');
  assert.equal(login.status, 200);
  assert((await login.text()).includes('demo@goiridium.dev'));
  assert.equal((await request('/admin/products')).status, 303);
  assert.equal((await request('/admin/login', { method: 'POST', body: new Uint8Array(6 * 1048576 + 1) })).status, 413);
  const stream = await request('/admin/ir/sse');
  assert.equal(stream.status, 200);
  reader = stream.body.getReader();
  assert.equal((await reader.read()).done, false);
  manifest = { ...manifest, wasm: 'iridium.0000000000000000.wasm.gz' };
  cachedNotFound = true;
  const restarted = await boot();
  assert.notEqual(first.instance, restarted.instance, 'A new build must restart Go');
  assert.equal(downloads, 2);
  while (!(await reader.read()).done) {}
  console.log('Worker: download byte progress, split gzip header, boot deduplication, routing, request limits and restart with active SSE, past a cached 404, passed');
} finally {
  await reader?.cancel();
  globalThis.irStop?.();
  await vm.runInThisContext('execution');
}

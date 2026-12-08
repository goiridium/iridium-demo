// Runs the Go HTTP handler in a service worker, adapted from iridium-specs.
const BUILD = '__IRIDIUM_BUILD__';
const RT = '/runtime/';
importScripts(RT + 'wasm_exec.js');

let booting;
let running = '';
let execution;
let refreshing;
const bootClients = new Set();
let progress;

function report(phase, loaded, total) {
  progress = { type: 'iridium-progress', phase, loaded, total };
  for (const client of bootClients) client.postMessage(progress);
}

async function latest() {
  const response = await fetch(RT + 'manifest.json', { cache: 'no-cache' });
  if (!response.ok) throw new Error(`manifest.json: ${response.status}`);
  const manifest = await response.json();
  if (!/^iridium\.[a-f0-9]{16}\.wasm\.gz$/.test(manifest.wasm)) throw new Error('Invalid runtime manifest');
  return manifest;
}

function boot() { return booting ?? start(latest()); }

function refresh() {
  return refreshing ??= refreshRuntime().finally(() => { refreshing = undefined; });
}

async function refreshRuntime() {
  const manifest = await latest();
  if (booting) {
    await booting;
    if (running === manifest.wasm) return booting;
    self.irStop?.();
    await execution;
  }
  return start(manifest);
}

function start(manifest) {
  booting = (async () => {
    const started = performance.now();
    const m = await manifest;
    running = m.wasm;
    report('download', 0, m.gzipBytes);
    let response = await fetch(RT + m.wasm);
    // The WASM is cached as immutable, and the host applies that header to a
    // 404 too. A browser that asked for a new build before it reached the
    // edge keeps that 404, so ask the server once more past the cache.
    if (response.status === 404) response = await fetch(RT + m.wasm, { cache: 'reload' });
    if (!response.ok) throw new Error(`${m.wasm}: ${response.status}`);
    // Inspect the payload because a server may already have decoded gzip.
    const reader = response.body.getReader();
    let first = await reader.read();
    // A network chunk may split the gzip header.
    while (!first.done && first.value.length < 2) {
      const next = await reader.read();
      if (next.done) break;
      const prefix = new Uint8Array(first.value.length + next.value.length);
      prefix.set(first.value);
      prefix.set(next.value, first.value.length);
      first = { value: prefix, done: false };
    }
    if (first.done || !first.value.length) throw new Error('Empty WASM response');
    const compressed = first.value[0] === 0x1f && first.value[1] === 0x8b;
    let loaded = first.value.length;
    const total = compressed ? m.gzipBytes : m.rawBytes;
    let reportedAt = performance.now();
    report('download', loaded, total);
    const body = new ReadableStream({
      start(controller) { controller.enqueue(first.value); },
      async pull(controller) {
        const chunk = await reader.read();
        if (chunk.done) {
          report('starting', loaded, total);
          controller.close();
        } else {
          loaded += chunk.value.length;
          // Limit UI messages while counting every received network byte.
          if (performance.now() - reportedAt >= 50 || loaded === total) {
            report('download', loaded, total);
            reportedAt = performance.now();
          }
          controller.enqueue(chunk.value);
        }
      },
      cancel(reason) { return reader.cancel(reason); },
    });
    const wasm = new Response(compressed ? body.pipeThrough(new DecompressionStream('gzip')) : body, {
      headers: { 'Content-Type': 'application/wasm' },
    });
    const go = new Go();
    const { instance } = await WebAssembly.instantiateStreaming(wasm, go.importObject);
    const instantiated = performance.now();
    self.irHandle = undefined;
    let exited = false;
    execution = go.run(instance).finally(() => {
      exited = true;
      // wasm_exec's wake-up timers outlive main unless they are cleared.
      for (const timer of go._scheduledTimeouts.values()) clearTimeout(timer);
      go._scheduledTimeouts.clear();
    });
    execution.catch(() => {});
    while (!self.irHandle) {
      if (exited) throw new Error('Iridium exited while starting');
      if (performance.now() - started > 90_000) throw new Error('Iridium startup timed out');
      await new Promise(resolve => setTimeout(resolve, 1));
    }
    return { ...m, build: BUILD, instance: self.irInstanceID, totalMs: Math.round(performance.now() - started), goMs: Math.round(performance.now() - instantiated) };
  })().catch(error => {
    booting = undefined;
    running = '';
    progress = undefined;
    throw error;
  });
  return booting;
}

self.addEventListener('install', event => event.waitUntil(self.skipWaiting()));
self.addEventListener('activate', event => event.waitUntil(self.clients.claim()));

self.addEventListener('message', event => {
  if (event.data !== 'boot') return;
  if (event.source) {
    bootClients.add(event.source);
    if (progress) event.source.postMessage(progress);
  }
  event.waitUntil(refresh().then(
    manifest => event.source?.postMessage({ type: 'iridium-ready', ...manifest }),
    error => event.source?.postMessage({ type: 'iridium-error', message: error.message }),
  ).finally(() => bootClients.delete(event.source)));
});

self.addEventListener('fetch', event => {
  const url = new URL(event.request.url);
  if (url.origin !== location.origin) return;
  // Cloudflare serves /cdn-cgi/ itself, such as the bot-detection script it adds to the launch page.
  if (url.pathname === '/sw.js' || url.pathname.startsWith(RT) || url.pathname.startsWith('/static/assets/') || url.pathname.startsWith('/cdn-cgi/')) return;
  event.respondWith(handle(event.request));
});

async function handle(request) {
  try {
    await (refreshing ?? boot());
    const body = request.method === 'GET' || request.method === 'HEAD' ? null : new Uint8Array(await request.arrayBuffer());
    if (body && body.byteLength > 6 * 1048576) return new Response('Request is too large', { status: 413 });
    const response = await self.irHandle(request.method, request.url, [...request.headers], body);
    const headers = new Headers(response.headers);
    if ([301, 302, 303, 307, 308].includes(response.status) && headers.has('Location')) {
      return Response.redirect(new URL(headers.get('Location'), request.url), response.status);
    }
    return new Response(request.method === 'HEAD' || [204, 205, 304].includes(response.status) ? null : response.body, {
      status: response.status, headers,
    });
  } catch (error) {
    return new Response(`Iridium failed to answer: ${error.message}`, {
      status: 503, headers: { 'Content-Type': 'text/plain; charset=utf-8' },
    });
  }
}

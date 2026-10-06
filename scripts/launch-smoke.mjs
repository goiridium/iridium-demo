// Exercises the browser handshake and launcher together without compiling Go.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';

const root = path.resolve(import.meta.dirname, '..');
const client = fs.readFileSync(path.join(root, 'public/runtime/client.js'), 'utf8');
const loader = fs.readFileSync(path.join(root, 'public/runtime/loader.js'), 'utf8');
const tick = () => new Promise(resolve => setImmediate(resolve));

class Events {
  listeners = new Map();
  addEventListener(type, listener) {
    if (!this.listeners.has(type)) this.listeners.set(type, new Set());
    this.listeners.get(type).add(listener);
  }
  removeEventListener(type, listener) { this.listeners.get(type)?.delete(listener); }
  dispatchEvent(event) {
    for (const listener of this.listeners.get(event.type) ?? []) listener(event);
  }
}
class Element extends Events {
  attributes = new Map();
  dataset = {};
  textContent = '';
  disabled = false;
  hidden = true;
  setAttribute(name, value) { this.attributes.set(name, value); }
  removeAttribute(name) { this.attributes.delete(name); }
}

function browser(route = '/', instance = '') {
  const url = new URL(route, 'http://localhost');
  const nodes = new Map(['launch', 'launch-label', 'download', 'starting', 'progress', 'percent', 'download-detail', 'download-size'].map(name => [`[data-${name}]`, new Element()]));
  const window = new Events();
  const serviceWorker = new Events();
  serviceWorker.controller = null;
  serviceWorker.startMessages = () => {};
  let registrations = 0;
  let boots = 0;
  let reloads = 0;
  const redirects = [];
  const worker = new Events();
  worker.state = 'activated';
  worker.postMessage = message => { if (message === 'boot') boots++; };
  serviceWorker.register = async () => { registrations++; return { active: worker, update: async () => {} }; };
  const context = vm.createContext({ window, navigator: { serviceWorker }, URL,
    document: { currentScript: { src: 'http://localhost/runtime/client.js' + (instance ? '?instance=' + instance : '') }, documentElement: new Element(), querySelector: selector => nodes.get(selector), addEventListener() {} },
    location: { href: url.href, pathname: url.pathname, search: url.search, hash: url.hash, replace: value => redirects.push(value), reload: () => reloads++ },
    CustomEvent: class { constructor(type, { detail }) { this.type = type; this.detail = detail; } },
    fetch: async () => Response.json({ gzipBytes: 1048576 }),
    setTimeout: (fn, ms) => setTimeout(fn, ms).unref(), clearTimeout, setInterval() {},
  });
  vm.runInContext(client, context);
  if (!instance) vm.runInContext(loader, context);
  const message = (data, source = worker) => serviceWorker.dispatchEvent({ type: 'message', source, data });
  return { nodes, window, redirects, message, get registrations() { return registrations; }, get boots() { return boots; }, get reloads() { return reloads; },
    click: () => [...nodes.get('[data-launch]').listeners.get('click')][0](),
    claim: () => { serviceWorker.controller = worker; serviceWorker.dispatchEvent({ type: 'controllerchange' }); },
    ready: (instance = 'current') => message({ type: 'iridium-ready', instance, totalMs: 500, goMs: 400 }),
  };
}

for (const [route, destination] of [['/?from=launch#demo', '/admin?from=launch#demo'], ['/runtime/launch.html', '/admin'], ['/admin/login?next=products#form', 'http://localhost/admin/login?next=products#form']]) {
  const page = browser(route);
  await tick();
  assert.equal(page.registrations, 0, 'The first visit must wait for the launch button');
  assert.equal(page.boots, 0, 'The app must not download before launch');
  assert.match(page.nodes.get('[data-download-size]').textContent, /1.0 MiB/);
  const launching = page.click();
  await tick();
  assert.equal(page.boots, 1);
  assert(page.nodes.get('[data-launch]').disabled);
  page.message({ type: 'iridium-error', message: 'Wrong worker' }, {});
  page.message({ type: 'iridium-progress', phase: 'download', loaded: 262144, total: 1048576 });
  assert.equal(page.nodes.get('[data-progress]').value, 25);
  assert.equal(page.nodes.get('[data-percent]').textContent, '25%');
  assert.match(page.nodes.get('[data-download-detail]').textContent, /0.3 MiB \/ 1.0 MiB/);
  page.message({ type: 'iridium-progress', phase: 'starting', loaded: 1048576, total: 1048576 });
  assert.equal(page.nodes.get('[data-starting]').textContent, 'Starting Iridium…');
  page.ready();
  await tick();
  assert.equal(page.redirects.length, 0, 'The destination must wait for worker control');
  page.claim();
  await launching;
  assert.equal(page.redirects[0], destination, 'Launch must preserve the intended path, query and fragment');
}

const retry = browser();
const failed = retry.click();
await tick();
retry.message({ type: 'iridium-error', message: 'Download interrupted' });
await failed;
assert.equal(retry.nodes.get('[data-starting]').textContent, 'Download interrupted');
assert.equal(retry.nodes.get('[data-launch]').disabled, false);
assert.equal(retry.nodes.get('[data-launch-label]').textContent, 'Try again');
const again = retry.click();
await tick();
assert.equal(retry.boots, 2, 'Retry must start a new handshake');
retry.claim();
retry.ready();
await again;
assert.equal(retry.redirects[0], '/admin');

const stale = browser('/admin/login', 'previous');
await tick();
assert.equal(stale.boots, 1, 'Rendered Go pages must reconnect automatically');
stale.ready('new-session');
await tick();
assert.equal(stale.reloads, 1, 'A previous session must reload before accepting input');
console.log('Launcher: deferred download, progress, worker control, deep links, retry and session restart passed');

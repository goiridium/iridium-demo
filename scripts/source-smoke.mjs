// Exercises the actual drawer script through navigation, file changes and asynchronous loading.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';

class Element {
  constructor(tag) {
    this.tagName = tag;
    this.children = [];
    this.listeners = new Map();
    this.attributes = new Map();
    this.dataset = {};
    this.text = '';
  }
  get textContent() { return this.text + this.children.map(node => node.textContent).join(''); }
  set textContent(value) { this.text = String(value); this.children = []; }
  set innerHTML(_) { throw new Error('Source must never be inserted as HTML'); }
  get parentElement() { return this.parent; }
  contains(node) { for (let current = node; current; current = current.parent) if (current === this) return true; return false; }
  get isConnected() { return this.root || this.parent?.isConnected || false; }
  append(...nodes) { for (const node of nodes) { node.parent = this; this.children.push(node); } }
  replaceChildren(...nodes) { this.text = ''; this.children = []; this.append(...nodes); }
  setAttribute(name, value) { this.attributes.set(name, String(value)); }
  addEventListener(name, callback) {
    const listeners = this.listeners.get(name) || [];
    this.listeners.set(name, [...listeners, callback]);
  }
  async emit(name, event = {}) { for (const callback of this.listeners.get(name) || []) await callback(event); }
  closest(selector) { return selector === '[data-demo-source]' && this.dataset.demoSource ? this : this.parent?.closest(selector); }
  showModal() { this.open = true; }
  close() { this.open = false; this.emit('close'); }
  focus() { this.focused = true; }
  getBoundingClientRect() { return { left: 400, right: 1000, top: 0, bottom: 800 }; }
}

const document = new Element('document');
document.body = new Element('body');
document.body.root = true;
const classes = new Set();
document.documentElement = { classList: { add: name => classes.add(name), remove: name => classes.delete(name) } };
document.createElement = tag => new Element(tag);
document.createTextNode = value => Object.assign(new Element('#text'), { text: value });
const pending = [];
let clipboard = '';
const context = vm.createContext({
  window: {}, document, AbortController,
  navigator: { clipboard: { writeText: async value => { clipboard = value; } } },
  fetch: (url, options) => new Promise((resolve, reject) => {
    options.signal.addEventListener('abort', () => reject(new Error('Aborted')));
    pending.push({ url, resolve, reject, signal: options.signal });
  }),
});
const script = fs.readFileSync(new URL('../public/runtime/source.js', import.meta.url), 'utf8');
vm.runInContext(script, context);
vm.runInContext(script, context);
assert.equal(document.listeners.get('click').length, 1, 'SPA script loading must not duplicate handlers');
const settle = () => new Promise(resolve => setImmediate(resolve));
const walk = node => [node, ...node.children.flatMap(walk)];
const find = className => walk(document.body).find(node => node.className === className);
const trigger = page => {
  const node = new Element('button');
  node.dataset.demoSource = page;
  document.body.append(node);
  return node;
};
const click = node => document.emit('click', { target: node, preventDefault() {} });
const respond = (request, page) => request.resolve({ ok: true, json: async () => page });
const unsafe = 'package demo\n// a comment\nfunc Page() string { return "<script>alert(1)</script>" }\n';
const page = {
  title: 'Products / list', description: 'Native resource table', custom: '',
  files: [{ path: 'products/list.go', code: unsafe }, { path: 'products/product_resource.go', code: 'package products\nconst stock = 10\n' }],
};

const first = trigger('products-list');
await click(first);
assert.equal(pending[0].url, '/admin/demo/source/products-list');
assert(find('demo-source-drawer').open && classes.has('demo-source-open'));
assert.equal(find('demo-source-toolbar').children[1].disabled, true, 'Copy must wait for source');
respond(pending[0], page);
await settle();
const code = find('demo-source-code').children[0];
assert.equal(code.textContent, unsafe, 'Highlighted code must preserve its exact source');
assert(!walk(code).some(node => node.tagName === 'script'), 'Example markup must remain inert text');
assert(walk(code).some(node => node.className === 'demo-source-keyword'));
const files = find('demo-source-files');
await files.children[1].emit('click');
assert.equal(code.textContent, page.files[1].code);
assert.equal(files.children[1].attributes.get('aria-current'), 'true');
assert.equal(files.children[0].attributes.get('aria-current'), 'false');
await find('demo-source-toolbar').children[1].emit('click');
assert.equal(clipboard, page.files[1].code, 'Copy must follow the selected file');

const widget = new Element('div');
document.body.append(widget);
await document.emit('htmx:before:swap', { detail: { ctx: { target: widget } } });
assert(find('demo-source-drawer').open, 'A polling widget swap must not close the drawer');
await document.emit('htmx:before:swap', { detail: { ctx: { target: document.body } } });
assert(!find('demo-source-drawer').open && !classes.has('demo-source-open'));
assert(first.focused, 'Closing must return focus to the page button');
await click(first);
const cancelled = pending[1];
find('demo-source-drawer').close();
await settle();
assert(cancelled.signal.aborted, 'Closing must cancel the pending source request');
respond(cancelled, page);
await settle();
assert(!find('demo-source-drawer').open, 'A delayed request must not reopen a closed drawer');

const next = trigger('orders-edit');
find('demo-source-drawer').scrollTop = 900;
await click(next);
assert.equal(find('demo-source-drawer').scrollTop, 0, 'On a phone the whole drawer scrolls; another page must start at the top');
assert.equal(pending[2].url, '/admin/demo/source/orders-edit');
respond(pending[2], { ...page, title: 'Orders / edit', custom: 'Custom extension explained here' });
await settle();
assert.equal(find('demo-source-header').children[0].children[1].textContent, 'Orders / edit');
assert.equal(find('demo-source-custom').hidden, false);
await find('demo-source-drawer').emit('click', { target: find('demo-source-drawer'), clientX: 50, clientY: 20 });
assert(!find('demo-source-drawer').open, 'Clicking the backdrop must close the drawer');

await click(next);
pending[3].reject(new Error('Offline'));
await settle();
assert.equal(find('demo-source-description').textContent, 'The source could not be loaded.');
assert.equal(find('demo-source-toolbar').children[1].disabled, true);
find('demo-source-drawer').close();
await click(next);
respond(pending[4], page);
await settle();
assert.equal(code.textContent, unsafe, 'Reopening must recover from an earlier failed request');
find('demo-source-drawer').close();
console.log('Source drawer: safe highlighting, file switching, copy, focus, navigation, abort and retry passed');

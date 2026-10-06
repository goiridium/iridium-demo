// Exercises the built Go handler in Node using the browser's WASM runtime.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import { webcrypto } from 'node:crypto';
const root = path.resolve(import.meta.dirname, '..');
globalThis.crypto ??= webcrypto;
vm.runInThisContext(fs.readFileSync(path.join(root, 'dist/runtime/wasm_exec.js'), 'utf8'));
const bytes = fs.readFileSync(path.join(root, '.cache/iridium.wasm'));
const go = new Go();
const start = performance.now();
const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
const instantiated = performance.now();
const running = go.run(instance).finally(() => {
  for (const timer of go._scheduledTimeouts.values()) clearTimeout(timer);
  go._scheduledTimeouts.clear();
});
let csrf = '';
let streamReader;
const encode = new TextEncoder();
const decode = s => s.replace(/&#(?:x([a-f0-9]+)|(\d+));/gi, (_, h, d) => String.fromCodePoint(parseInt(h ?? d, h ? 16 : 10))).replace(/&quot;/g, '"').replace(/&amp;/g, '&').replace(/&lt;/g, '<').replace(/&gt;/g, '>');
const attrs = tag => Object.fromEntries([...tag.matchAll(/([\w:-]+)="([^"]*)"/g)].map(m => [m[1], decode(m[2])]));
function form(html) {
  const tag = html.match(/<form\b[^>]*hx-post="[^"]+"[^>]*>/)?.[0];
  assert(tag, 'A real Iridium form must render');
  const body = html.slice(html.indexOf(tag) + tag.length, html.indexOf('</form>', html.indexOf(tag)));
  const fields = new URLSearchParams();
  for (const match of body.matchAll(/<input\b[^>]*>/g)) {
    const a = attrs(match[0]);
    if (!a.name || a.name === 'q' || /\bdisabled(?:\s|>)/.test(match[0]) || ['file', 'checkbox'].includes(a.type) || a.type === 'radio' && !/\schecked(?:\s|>)/.test(match[0])) continue;
    fields.append(a.name, a.value ?? '');
  }
  for (const match of body.matchAll(/<textarea\b([^>]*)>([\s\S]*?)<\/textarea>/g)) {
    const a = attrs(match[1]);
    if (a.name) fields.append(a.name, decode(match[2]).replace(/^\r?\n/, ''));
  }
  return { action: attrs(tag)['hx-post'], fields, body };
}
async function request(route, method = 'GET', data, extra = []) {
  const headers = [...extra];
  if (method !== 'GET') headers.push(['X-CSRF-Token', csrf], ['HX-Request', 'true'], ['HX-Current-URL', 'http://localhost' + route.split('/form/')[0]]);
  if (data instanceof URLSearchParams) headers.push(['Content-Type', 'application/x-www-form-urlencoded']);
  const result = await irHandle(method, 'http://localhost' + route, headers, data == null ? null : data instanceof Uint8Array ? data : encode.encode(data.toString()));
  const responseHeaders = new Headers(result.headers);
  if (responseHeaders.has('X-CSRF-Token')) csrf = responseHeaders.get('X-CSRF-Token');
  const body = new Uint8Array(await new Response(result.body).arrayBuffer());
  return { status: result.status, headers: responseHeaders, body, html: new TextDecoder().decode(body) };
}
const rows = html => [...html.matchAll(/<tr\b([^>]*data-row-id="\d+"[^>]*)>([\s\S]*?)<\/tr>/g)].map(m => ({ id: attrs(m[1])['data-row-id'], text: decode(m[2].replace(/<[^>]*>/g, ' ').replace(/\s+/g, ' ')) }));
async function table(resource, values = {}) {
  const result = await request('/admin/' + resource + '?' + new URLSearchParams(values));
  assert.equal(result.status, 200);
  return rows(result.html);
}
async function submit(f, changes, extra = [], route = f.action) {
  for (const [k, v] of Object.entries(changes)) f.fields.set(k, v);
  const result = await request(route, 'POST', f.fields, extra);
  assert.equal(result.status, 200, result.html.slice(0, 500));
  assert(!result.headers.has('X-Iridium-Validation'), 'Submitted fields must pass validation');
  return result;
}
async function remove(resource, id, action) {
  const page = await request(`/admin/${resource}/${id}/view`);
  const button = [...page.html.matchAll(/<button\b[^>]*>/g)].map(m => attrs(m[0])).find(a => a['hx-post']?.startsWith(`/admin/${resource}/${id}/`) && a['hx-post'].includes('/' + action));
  assert(button, 'The record delete action must render');
  const response = await request(button['hx-post'], 'POST', new URLSearchParams());
  assert.equal(response.status, 200);
  assert.equal(JSON.parse(response.headers.get('HX-Location')).path, '/admin/' + resource, 'Delete must return to its resource list');
  assert.equal((await request(`/admin/${resource}/${id}/edit`)).status, 404, 'Deleted records must be unavailable');
}
try {
  while (typeof irHandle !== 'function') {
    assert(performance.now() - start < 10_000, 'WASM must start promptly');
    await new Promise(resolve => setTimeout(resolve, 5));
  }
  const boot = { instantiate_ms: +(instantiated - start).toFixed(1), go_boot_ms: +(performance.now() - instantiated).toFixed(1), total_ms: +(performance.now() - start).toFixed(1) };
  console.log('Boot:', JSON.stringify(boot));
  assert(boot.total_ms < 2000, 'Local boot must stay below two seconds');
  const anonymous = await request('/admin/products');
  assert.equal(anonymous.status, 303);
  assert.equal(anonymous.headers.get('Location'), '/admin/login');
  const login = await request('/admin/login');
  assert.equal(login.status, 200);
  assert(login.html.includes('demo@goiridium.dev') && login.html.includes('service worker restarts'));
  const loginForm = form(login.html);
  assert.equal(loginForm.fields.get('Email'), 'demo@goiridium.dev');
  assert.equal(loginForm.fields.get('Password'), 'iridium-demo');
  const signedIn = await request(loginForm.action, 'POST', loginForm.fields);
  assert.equal(signedIn.status, 200, signedIn.html);
  assert.equal(signedIn.headers.get('HX-Redirect'), '/admin');
  for (const route of ['/admin/users', '/admin/products', '/admin/appointments', '/admin/users/create', '/admin/products/create', '/admin/appointments/create', '/admin/products/1/edit', '/admin/appointments/1/edit', '/admin']) {
    const page = await request(route);
    fs.writeFileSync(path.join(root, '.cache', route.slice(1).replaceAll('/', '-') + '.html'), page.html);
    assert.equal(page.status, 200, `${route}: ${page.html.slice(0, 500)}`);
    assert(!page.html.includes('<p>We encountered an error rendering'), `${route} must render all components`);
    for (const resource of ['users', 'products', 'appointments']) {
      assert(page.html.includes(`href="/admin/${resource}"`), `${route} must keep navigation pointing to the resource list`);
    }
    console.log('Rendered:', route);
  }
  const dashboard = await request('/admin');
  const chart = attrs(dashboard.html.match(/<div\b[^>]*id="chart-appointment-status"[^>]*>/)[0]);
  assert.deepEqual(JSON.parse(chart['data-chart-series'])[0].data, [24, 6, 0]);
  for (const resource of ['users', 'products', 'appointments']) {
    const createAction = await request(`/admin/${resource}/header-actions/create`, 'POST', new URLSearchParams());
    assert.equal(createAction.status, 200);
    assert.equal(JSON.parse(createAction.headers.get('HX-Location')).path, `/admin/${resource}/create`);
    const first = await table(resource);
    const second = await table(resource, { page: '2' });
    assert.equal(first.length, 10);
    assert.equal(second.length, 10);
    assert(!second.some(r => first.some(a => a.id === r.id)), resource + ' must paginate');
    const sortKey = resource === 'appointments' ? 'Title' : 'Name';
    const ascending = await table(resource, { [`sort[${sortKey}]`]: 'asc' });
    const descending = await table(resource, { [`sort[${sortKey}]`]: 'desc' });
    assert.notDeepEqual(ascending.map(r => r.id), descending.map(r => r.id), resource + ' must sort');
  }
  assert.equal((await table('users', { search: 'Jane' })).length, 1);
  assert.equal((await table('users', { 'filter[hello]': 'true' }))[0].id, '3');
  assert.equal((await table('products', { search: 'Laptop Pro' }))[0].id, '1');
  assert.equal((await table('products', { 'filter[price_greater_than]': '1000' })).length, 1);
  assert.equal((await table('appointments', { search: 'Product Demo' }))[0].id, '1');
  assert.equal((await table('appointments', { 'filter[start_date]': '2100-01-01' })).length, 0);
  console.log('Tables: search, sort, filter and pagination passed');

  const stream = await irHandle('GET', 'http://localhost/admin/ir/sse', [], null);
  assert.equal(stream.status, 200);
  assert(stream.body instanceof ReadableStream);
  streamReader = stream.body.getReader();
  let events = '';
  const reading = (async () => {
    for (;;) {
      const chunk = await streamReader.read();
      if (chunk.done) break;
      events += new TextDecoder().decode(chunk.value);
    }
  })();

  const productForm = form((await request('/admin/products/create')).html);
  const png = Uint8Array.from(Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+a5ioAAAAASUVORK5CYII=', 'base64'));
  const upload = new FormData();
  upload.set('_iridium_state', productForm.fields.get('_iridium_state'));
  upload.set('ImageURL', new Blob([png], { type: 'image/png' }), 'smoke.png');
  const uploadRequest = new Request('http://localhost', { method: 'POST', body: upload });
  const uploaded = await request(productForm.action.replace('/action?', '/upload?'), 'POST', new Uint8Array(await uploadRequest.arrayBuffer()), [['Content-Type', uploadRequest.headers.get('Content-Type')], ['Upload-File-Name', 'ImageURL']]);
  assert.equal(uploaded.status, 200, uploaded.html);
  assert.match(uploaded.html, /^[a-f0-9-]{36}$/);
  assert.equal((await request('/admin/media/products/' + uploaded.html)).status, 404, 'An unsaved upload must stay private');
  await submit(productForm, { Name: 'WASM smoke product', Description: 'Created through its form', Price: '42.75', Stock: '7', ImageURL: uploaded.html });
  const createdProducts = await table('products', { search: 'WASM smoke product' });
  assert.equal(createdProducts.length, 1);
  const productID = createdProducts[0].id;
  const savedImage = await request('/admin/media/products/' + uploaded.html);
  assert.equal(savedImage.status, 200);
  assert.deepEqual(savedImage.body, png);
  const productEdit = form((await request(`/admin/products/${productID}/edit`)).html);
  await submit(productEdit, { Name: 'WASM edited product', Price: '0', Stock: '0', ImageURL: uploaded.html });
  assert.equal((await table('products', { search: 'WASM smoke product' })).length, 0);
  assert.equal((await table('products', { search: 'WASM edited product' }))[0].id, productID);
  await remove('products', productID, 'delete');

  const userForm = form((await request('/admin/users/create')).html);
  await submit(userForm, { Name: 'WASM smoke user', Email: 'wasm-smoke@example.com', Password: 'smoke-password', Roles: 'user' });
  const createdUsers = await table('users', { search: 'WASM smoke user' });
  assert.equal(createdUsers.length, 1);
  const userID = createdUsers[0].id;
  const userView = await request(`/admin/users/${userID}/view`);
  const editButton = [...userView.html.matchAll(/<button\b[^>]*>/g)].map(m => attrs(m[0])).find(a => a.name === 'edit' && a['hx-post']?.startsWith(`/admin/users/${userID}/`));
  assert(editButton, 'Users must have a visible edit action');
  const editAction = await request(editButton['hx-post'], 'POST', new URLSearchParams());
  assert.equal(JSON.parse(editAction.headers.get('HX-Location')).path, `/admin/users/${userID}/edit`);
  const userEdit = form((await request(`/admin/users/${userID}/edit`)).html);
  await submit(userEdit, { Name: 'WASM edited user', Password: '' });
  assert.equal((await table('users', { search: 'WASM smoke user' })).length, 0);
  assert.equal((await table('users', { search: 'WASM edited user' }))[0].id, userID);
  await remove('users', userID, 'delete-account');

  const appointmentForm = form((await request('/admin/appointments/create')).html);
  appointmentForm.fields.set('Title', 'WASM live appointment');
  appointmentForm.fields.set('Status', 'scheduled');
  const live = await submit(appointmentForm, {}, [['X-Iridium-Field', 'Title']], appointmentForm.action.replace('/action?', '/live?'));
  const liveForm = form(live.html);
  assert.equal(liveForm.fields.get('Description'), 'Title updated to: WASM live appointment');
  await submit(liveForm, { UserID: '1', StartTime: '2026-10-06T10:00:00.000', EndTime: '2026-10-06T11:00:00.000', Status: 'scheduled' });
  const createdAppointments = await table('appointments', { search: 'WASM live appointment' });
  assert.equal(createdAppointments.length, 1);
  const appointmentID = createdAppointments[0].id;
  const appointmentEdit = form((await request(`/admin/appointments/${appointmentID}/edit`)).html);
  await submit(appointmentEdit, { Title: 'WASM edited appointment', Status: 'completed' });
  assert.equal((await table('appointments', { search: 'WASM edited appointment' }))[0].id, appointmentID);
  const updatedChart = attrs((await request('/admin')).html.match(/<div\b[^>]*id="chart-appointment-status"[^>]*>/)[0]);
  assert.deepEqual(JSON.parse(updatedChart['data-chart-series'])[0].data, [24, 7, 0]);
  await remove('appointments', appointmentID, 'hello');
  await new Promise(resolve => setTimeout(resolve, 20));
  assert(events.includes('Created product!') && events.includes('Updated product!') && events.includes('Deleted product!'), 'SSE must deliver the real workflow notifications');
  await streamReader.cancel();
  await reading;
  streamReader = undefined;
  console.log('Forms: create, edit, delete, live updates, uploads and SSE toasts passed');
} finally {
  await streamReader?.cancel();
  if (typeof irStop === 'function') irStop();
  await running;
}

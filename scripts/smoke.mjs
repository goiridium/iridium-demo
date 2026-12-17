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
// The fulfilment floor would change orders while the checks run.
go.env = { DEMO_FLOOR: 'off' };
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
    if (!a.name || a.name === 'q' || /\bdisabled(?:\s|>)/.test(match[0]) || ['file', 'checkbox'].includes(a.type) || a.type === 'radio' && !/\schecked(?:\s|>)/.test(match[0]) || a['data-iridium-structural-trigger']) continue;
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
const rows = html => [...html.matchAll(/<tr\b([^>]*data-row-id="\d+"[^>]*)>([\s\S]*?)<\/tr>/g)].map(m => ({ id: attrs(m[1])['data-row-id'], html: m[2], text: decode(m[2].replace(/<[^>]*>/g, ' ').replace(/\s+/g, ' ')) }));
// A KPI tile from the widget gallery's Metrics widget on the overview.
const metricValue = (html, label) => {
  const tile = html.match(new RegExp('<span class="irwg-metric-label">' + label + '</span>[\\s\\S]*?(<div class="irwg-metric-value"[^>]*>)'));
  assert(tile, `Metric ${label} must render`);
  return attrs(tile[1])['data-count-to'];
};
const stock = row => Number(decode(row.html.match(/data-col-key="Stock"[^>]*>([\s\S]*?)<\/td>/)[1]).replace(/<[^>]*>/g, '').match(/\d+/)[0]);
async function rowAction(resource, id, name, search) {
  const row = (await table(resource, { search })).find(row => row.id === id);
  assert(row, `The ${resource} row must be visible`);
  const button = [...row.html.matchAll(/<button\b[^>]*>/g)].map(m => attrs(m[0])).find(button => button.name === name && button['hx-post']);
  assert(button, `The ${name} row action must render`);
  const result = await request(button['hx-post'], 'POST', new URLSearchParams());
  assert.equal(result.status, 200, result.html);
  assert(result.headers.get('HX-Trigger').includes('refresh-table'));
}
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
  assert.equal(anonymous.headers.get('Location'), '/admin/login?return=%2Fadmin%2Fproducts');
  const login = await request('/admin/login');
  assert.equal(login.status, 200);
  assert(login.html.includes('demo@goiridium.dev') && login.html.includes('service worker restarts'));
  const loginForm = form(login.html);
  assert.equal(loginForm.fields.get('Email'), 'demo@goiridium.dev');
  assert.equal(loginForm.fields.get('Password'), 'iridium-demo');
  assert(login.html.includes('data-demo-source="login"'));
  const signedIn = await request(loginForm.action, 'POST', loginForm.fields);
  assert.equal(signedIn.status, 200, signedIn.html);
  assert.equal(signedIn.headers.get('HX-Redirect'), '/admin');
  const resources = ['customers', 'products', 'categories', 'orders', 'team'];
  const routes = ['/admin', '/admin/showcase', ...[...resources, 'suppliers'].flatMap(r => ['', '/create', '/1/edit', '/1/view'].map(part => '/admin/' + r + part)), '/admin/orders/1/view/shipments/create', '/admin/orders/1/view/shipments/1/edit', '/admin/receive', '/admin/floor', '/admin/activity', '/admin/control-room', '/admin/warehouse/halls/1/aisles/1'];
  for (const route of routes) {
    const page = await request(route);
    fs.writeFileSync(path.join(root, '.cache', route.slice(1).replaceAll('/', '-') + '.html'), page.html);
    assert.equal(page.status, 200, `${route}: ${page.html.slice(0, 500)}`);
    assert(!page.html.includes('<p>We encountered an error rendering'), `${route} must render all components`);
    for (const resource of resources) assert(page.html.includes(`href="/admin/${resource}"`), `${route} must preserve navigation`);
    const previewID = page.html.match(/data-demo-source="([^"]+)"/)?.[1];
    assert(previewID, `${route} must expose its source`);
    const preview = await request('/admin/demo/source/' + previewID);
    assert.equal(preview.status, 200);
    for (const file of JSON.parse(preview.html).files) assert.equal(file.code, fs.readFileSync(path.join(root, file.path), 'utf8'));
  }
  // The gallery's category bar lists each status's count in its legend.
  const pipeline = html => [...html.slice(html.indexOf('id="irwg-pipeline"')).matchAll(/irwg-legend-value">(\d+)</g)].slice(0, 5).map(m => Number(m[1]));
  assert.deepEqual(pipeline((await request('/admin')).html), [3, 4, 4, 3, 1]);
  for (const [resource, secondCount, sortKey] of [['products', 10, 'Name'], ['customers', 2, 'Name'], ['orders', 5, 'OrderNumber'], ['team', 2, 'Name']]) {
    // Customers and products create in a modal; their icon action opens the full page.
    const createRoute = ['customers', 'products'].includes(resource) ? 'create-page' : 'create';
    const createAction = await request(`/admin/${resource}/header-actions/${createRoute}`, 'POST', new URLSearchParams());
    assert.equal(createAction.status, 200);
    assert.equal(JSON.parse(createAction.headers.get('HX-Location')).path, `/admin/${resource}/create`);
    const first = await table(resource);
    const second = await table(resource, { page: '2' });
    assert.equal(first.length, 10);
    assert.equal(second.length, secondCount);
    assert(!second.some(r => first.some(a => a.id === r.id)), resource + ' must paginate');
    const ascending = await table(resource, { [`sort[${sortKey}]`]: 'asc' });
    const descending = await table(resource, { [`sort[${sortKey}]`]: 'desc' });
    assert.notDeepEqual(ascending.map(r => r.id), descending.map(r => r.id), resource + ' must sort');
  }
  assert.deepEqual((await table('team', { 'filter[role]': 'admin' })).map(row => row.id), ['1']);
  assert.equal((await table('team', { 'filter[role]': 'staff' })).length, 10);
  assert.equal((await table('customers', { search: 'Acme' })).length, 1);
  assert.equal((await table('products', { search: 'Laptop Pro' }))[0].id, '1');
  assert.equal((await table('products', { 'filter[price_greater_than]': '1000' })).length, 1);
  const lowStock = await table('products', { 'filter[low_stock]': 'true' });
  assert(lowStock.length > 0 && lowStock.every(row => stock(row) < 25));
  assert.equal((await table('orders', { 'filter[status]': 'pending' })).length, 3);
  const customerOrders = rows((await request('/admin/customers/1/view')).html);
  assert.deepEqual(customerOrders.map(row => row.id).sort(), ['1', '13']);
  console.log('Pages, source previews, charts, related tables, search, sort, filters and pagination passed');

  const stream = await irHandle('GET', 'http://localhost/admin/ir/sse', [['Accept', 'text/event-stream']], null);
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

  const relationWarnings = [
    ['products', 'delete-product', 'This product belongs to an order'],
    ['categories', 'delete-category', 'This category is still in use'],
    ['customers', 'delete-customer', 'This customer has order history'],
    ['orders', 'delete-order', 'This order has shipments'],
  ];
  for (const [resource, action] of relationWarnings) {
    const refused = await request(`/admin/${resource}/1/view/header-actions/${action}`, 'POST', new URLSearchParams());
    assert.equal(refused.status, 200, refused.html);
    assert.equal(refused.headers.get('HX-Location'), null);
    assert.equal((await request(`/admin/${resource}/1/view`)).status, 200, 'Related records must remain available');
  }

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
  await submit(productForm, { Name: 'WASM smoke product', SKU: 'WSM-001', Cost: '20.00', Description: 'Created through its form', Price: '42.75', Stock: '7', CategoryID: '1', Status: 'active', ImageURL: uploaded.html });
  const createdProducts = await table('products', { search: 'WASM smoke product' });
  assert.equal(createdProducts.length, 1);
  const productID = createdProducts[0].id;
  const inventoryBefore = Number(metricValue((await request('/admin')).html, 'Inventory value').replace(/[^\d.]/g, ''));
  await rowAction('products', productID, 'restock', 'WASM smoke product');
  assert.equal(stock((await table('products', { search: 'WASM smoke product' }))[0]), 17);
  const inventoryAfter = Number(metricValue((await request('/admin')).html, 'Inventory value').replace(/[^\d.]/g, ''));
  assert.equal(+(inventoryAfter - inventoryBefore).toFixed(2), 427.5, 'Restocking must update the live dashboard inventory');
  const valuation = await request('/admin/products/table/bulk-actions/inventory-value', 'POST', new URLSearchParams([['ids', productID], ['ids', '2']]));
  assert.equal(valuation.status, 200, valuation.html);
  const savedImage = await request('/admin/media/products/' + uploaded.html);
  assert.equal(savedImage.status, 200);
  assert.deepEqual(savedImage.body, png);
  const productEdit = form((await request(`/admin/products/${productID}/edit`)).html);
  await submit(productEdit, { Name: 'WASM edited product', Price: '0', Stock: '0', ImageURL: uploaded.html });
  assert.equal((await table('products', { search: 'WASM smoke product' })).length, 0);
  assert.equal((await table('products', { search: 'WASM edited product' }))[0].id, productID);
  await remove('products', productID, 'delete');

  const categoryForm = form((await request('/admin/categories/create')).html);
  categoryForm.fields.set('Name', 'WASM live category');
  categoryForm.fields.set('Slug', '');
  const liveCategory = await submit(categoryForm, {}, [['X-Iridium-Field', 'Name']], categoryForm.action.replace('/action?', '/live?'));
  const categoryDraft = form(liveCategory.html);
  assert.equal(categoryDraft.fields.get('Slug'), 'wasm-live-category');
  await submit(categoryDraft, { Color: '#0284c7' });
  assert.equal((await table('categories', { search: 'WASM live category' })).length, 1);

  const customerForm = form((await request('/admin/customers/create')).html);
  await submit(customerForm, { Name: 'WASM customer', Email: 'wasm@example.com', Tier: 'gold' });
  const customerID = (await table('customers', { search: 'WASM customer' }))[0].id;
  const orderForm = form((await request('/admin/orders/create')).html);
  const invalid = new URLSearchParams(orderForm.fields);
  invalid.set('CustomerID', customerID);
  invalid.set('OrderNumber', 'NW-WASM-TEST');
  invalid.set('Items[0].ProductID', '1');
  invalid.set('Items[0].Quantity', '0');
  invalid.set('Items[0].UnitPrice', '9.99');
  const rejected = await request(orderForm.action, 'POST', invalid);
  assert.equal(rejected.status, 422);
  assert.equal(rejected.headers.get('X-Iridium-Validation'), 'true');
  assert(!rejected.html.includes('error rendering') && !rejected.html.includes('form model is unavailable'), 'Validation must preserve the editable form');
  assert(form(rejected.html).fields.get('Items[0].Quantity') === '0', 'Invalid quantity input must remain available for correction');
  assert.equal((await table('orders', { search: 'NW-WASM-TEST' })).length, 0);
  const orderLive = await submit(orderForm, { CustomerID: customerID, OrderNumber: 'NW-WASM-TEST', 'Items[0].ProductID': '1' }, [['X-Iridium-Field', 'Items[0].ProductID']], orderForm.action.replace('/action?', '/live?'));
  const orderDraft = form(orderLive.html);
  assert.equal(orderDraft.fields.get('Items[0].UnitPrice'), '1234.99');
  const quantityLive = await submit(orderDraft, { 'Items[0].Quantity': '3', 'Items[0].UnitPrice': '9.99' }, [['X-Iridium-Field', 'Items[0].Quantity']], orderForm.action.replace('/action?', '/live?'));
  assert(quantityLive.html.includes('$29.97'), 'Changing the quantity must refresh the review before submission');
  const placed = await submit(form(quantityLive.html), { Status: 'pending', Priority: 'true' });
  const orderID = (await table('orders', { search: 'NW-WASM-TEST' }))[0].id;
  assert.equal(JSON.parse(placed.headers.get('HX-Location')).path, `/admin/orders/${orderID}/view`);
  const orderView = await request(`/admin/orders/${orderID}/view`);
  assert(orderView.html.includes('$29.97 CAD'));
  assert(orderView.html.includes('WASM customer') && orderView.html.includes('Laptop Pro'), 'The saved order must display related names');
  const review = await request(`/admin/orders/${orderID}/edit`);
  assert(review.html.includes('aria-label="Order review"') && review.html.includes('$29.97'), 'The final step must review the saved line-item total');
  const beforeAdvance = pipeline((await request('/admin')).html);
  await rowAction('orders', orderID, 'advance', 'NW-WASM-TEST');
  const afterAdvance = pipeline((await request('/admin')).html);
  assert.equal(afterAdvance[0], beforeAdvance[0] - 1);
  assert.equal(afterAdvance[1], beforeAdvance[1] + 1);
  const nested = `/admin/orders/${orderID}/view/shipments`;
  const shipmentForm = form((await request(nested + '/create')).html);
  const forgedShipment = new URLSearchParams(shipmentForm.fields);
  forgedShipment.set('OrderID', '1');
  assert.equal((await request(shipmentForm.action, 'POST', forgedShipment)).status, 400);
  await submit(shipmentForm, { Carrier: 'Canada Post', TrackingNumber: 'WASM-TRACK-01', Status: 'pending' });
  const shipmentRows = rows((await request(`/admin/orders/${orderID}/view`)).html);
  assert.equal(shipmentRows.length, 1);
  assert(shipmentRows[0].text.includes('WASM-TRACK-01'));
  const shipmentID = shipmentRows[0].id;
  const shipmentEdit = form((await request(nested + `/${shipmentID}/edit`)).html);
  await submit(shipmentEdit, { TrackingNumber: 'WASM-TRACK-UPDATED', Status: 'in_transit' });
  assert(rows((await request(`/admin/orders/${orderID}/view`)).html)[0].text.includes('WASM-TRACK-UPDATED'));
  assert.equal((await request(`/admin/orders/1/view/shipments/${shipmentID}/edit`)).status, 404);
  assert.notEqual((await request(shipmentEdit.action.replace(nested, '/admin/orders/1/view/shipments'), 'POST', shipmentEdit.fields)).status, 200);
  console.log('Order repeater, live prices, totals, validation, status changes and scoped shipment CRUD passed');

  const userForm = form((await request('/admin/team/create')).html);
  await submit(userForm, { Name: 'WASM staff', Email: 'wasm-staff@example.com', Password: 'smoke-password', Roles: 'staff' });
  const userID = (await table('team', { search: 'WASM staff' }))[0].id;
  const userEdit = form((await request(`/admin/team/${userID}/edit`)).html);
  await submit(userEdit, { Name: 'WASM edited staff', Password: '' });
  assert.equal((await table('team', { search: 'WASM edited staff' }))[0].id, userID);
  await remove('team', userID, 'delete-account');
  await new Promise(resolve => setTimeout(resolve, 20));
  assert(events.includes('Product created') && events.includes('Product updated') && events.includes('Deleted '), 'SSE must carry workflow feedback');
  assert(events.includes('selected inventory'));
  for (const [, , warning] of relationWarnings) assert(events.includes(warning), 'Refused deletions must explain the relationship over SSE');
  console.log('Product uploads, restocking, bulk actions, edits, team CRUD and streamed notifications passed');
  await streamReader.cancel();
  await reading;
  streamReader = undefined;
  // The demo opens on the Northwind Store. The Fleet monitor's sampler runs
  // in the service worker, so its live tables change between two requests.
  const landing = await request('/');
  assert.equal(landing.status, 303);
  assert.equal(landing.headers.get('Location'), '/admin', 'The demo must open on the Northwind Store');
  for (const route of ['/ops/overview', '/ops/hosts', '/ops/hosts/1', '/ops/sensors', '/ops/alerts', '/ops/rules', '/ops/import']) {
    const page = await request(route);
    assert.equal(page.status, 200, route);
    assert(page.html.includes(' | Iridium demo</title>'), `${route} must name the demo in its title`);
  }
  const firstSample = (await request('/ops/hosts')).html.match(/<tbody[\s\S]*<\/tbody>/)[0];
  await new Promise(resolve => setTimeout(resolve, 4500));
  const laterSample = (await request('/ops/hosts')).html.match(/<tbody[\s\S]*<\/tbody>/)[0];
  assert.notEqual(firstSample, laterSample, 'The sampler must move the readings in the browser build');
  const importPage = await request('/ops/import');
  assert(importPage.html.includes('Inventory file (CSV)') && !importPage.html.includes("don't work in the browser"), 'The import page must offer its upload without a warning');
  const sample = await request('/ops/import/header-actions/load-sample', 'POST', new URLSearchParams());
  assert.equal(sample.status, 200);
  assert((await request('/ops/import/summary')).html.includes('3 of 9 hosts need fixing'));
  const wizard = form((await request('/ops/import')).html);
  wizard.fields.set('_iridium_confirmation', 'confirmed');
  const added = await request(wizard.action, 'POST', wizard.fields);
  assert.equal(added.status, 200, added.html);
  assert((await request('/ops/hosts')).html.includes('web-05'), 'Imported hosts must join the fleet');
  console.log('Landing page, Fleet live sampler and host import passed');
  const signedOut = await request('/admin/menu/menu-actions/logout', 'POST', new URLSearchParams());
  assert.equal(signedOut.headers.get('HX-Redirect'), '/admin/login');
  assert.equal((await request('/admin/products')).status, 303, 'Signing out must clear the authenticated session');
  const staffLogin = form((await request('/admin/login')).html);
  await submit(staffLogin, { Email: 'maria@northwind.dev', Password: 'iridium-demo' });
  const staffTeam = await request('/admin/team');
  assert.equal(staffTeam.status, 200);
  assert(!staffTeam.html.includes('Invite Member'));
  assert.equal((await request('/admin/team/create')).status, 403);
  for (const route of ['/admin/products/1/view/header-actions/delete-product', '/admin/categories/1/view/header-actions/delete-category', '/admin/products/table/bulk-actions/archive', '/admin/orders/table/bulk-actions/cancel-selected']) {
    assert.equal((await request(route, 'POST', new URLSearchParams({ids:'1'}))).status, 403, 'Staff permissions must also protect direct requests');
  }
  console.log('Sign-out, staff sign-in and server-enforced role restrictions passed');
  console.log('Forms: create, edit, delete, live updates, uploads and SSE toasts passed');
} finally {
  await streamReader?.cancel();
  if (typeof irStop === 'function') irStop();
  await running;
}

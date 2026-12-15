//go:build !(js && wasm)

package main

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/goiridium/iridium-demo/database"
	gallery "github.com/goiridium/iridium-widget-gallery"
	"github.com/goiridium/iridium/core/iridium"
	"golang.org/x/crypto/bcrypt"
)

// testHandler builds the demo on the open test database. Its broker closes
// with the test.
func testHandler(t *testing.T) (http.Handler, *iridium.IridiumApp) {
	t.Helper()
	h, app, err := buildHandler()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Broker().Close)
	return h, app
}

var inputTags = regexp.MustCompile(`<input\b[^>]*>`)
var formTag = regexp.MustCompile(`<form\b[^>]*hx-post="[^"]+"[^>]*>`)
var attributePairs = regexp.MustCompile(`([\w:-]+)="([^"]*)"`)

func attributes(tag string) map[string]string {
	values := map[string]string{}
	for _, m := range attributePairs.FindAllStringSubmatch(tag, -1) {
		values[m[1]] = html.UnescapeString(m[2])
	}
	return values
}

func browserForm(t *testing.T, page string) (string, url.Values) {
	t.Helper()
	tag := formTag.FindString(page)
	if tag == "" {
		t.Fatal("the page did not render its form")
	}
	start := strings.Index(page, tag) + len(tag)
	end := strings.Index(page[start:], "</form>") + start
	values := url.Values{}
	for _, input := range inputTags.FindAllString(page[start:end], -1) {
		a := attributes(input)
		if a["name"] == "" || a["name"] == "q" || a["type"] == "file" || a["type"] == "radio" || a["type"] == "checkbox" {
			continue
		}
		// Repeater structural triggers travel on their own htmx request, not
		// with the form submission, so a real browser never submits them.
		if a["type"] == "hidden" && a["data-iridium-structural-trigger"] != "" {
			continue
		}
		values.Add(a["name"], a["value"])
	}
	for _, m := range regexp.MustCompile(`<textarea\b([^>]*)>([\s\S]*?)</textarea>`).FindAllStringSubmatch(page[start:end], -1) {
		if name := attributes(m[1])["name"]; name != "" {
			values.Add(name, strings.TrimPrefix(html.UnescapeString(m[2]), "\n"))
		}
	}
	return attributes(tag)["hx-post"], values
}

func setField(t *testing.T, values url.Values, field, value string) {
	t.Helper()
	for name := range values {
		if name == field || strings.HasSuffix(name, "/"+field) {
			values.Set(name, value)
			return
		}
	}
	t.Fatalf("field %s is absent from the rendered form (have %s)", field, strings.Join(sliceKeys(values), ", "))
}

func sliceKeys(values url.Values) []string {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	return keys
}

func TestLoginAndResourceWorkflow(t *testing.T) {
	db, err := database.InitDB(filepath.Join(t.TempDir(), "demo.db"))
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	h, _ := testHandler(t)
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	csrf := ""
	request := func(method, route string, values url.Values, useCSRF bool, extra ...[2]string) (*http.Response, string) {
		t.Helper()
		var body io.Reader
		if values != nil {
			body = strings.NewReader(values.Encode())
		}
		r, err := http.NewRequest(method, server.URL+route, body)
		if err != nil {
			t.Fatal(err)
		}
		if values != nil {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("HX-Request", "true")
			r.Header.Set("HX-Current-URL", server.URL+strings.Split(route, "/form/")[0])
		}
		if useCSRF {
			r.Header.Set("X-CSRF-Token", csrf)
		}
		for _, header := range extra {
			r.Header.Set(header[0], header[1])
		}
		res, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if token := res.Header.Get("X-CSRF-Token"); token != "" {
			csrf = token
		}
		return res, string(data)
	}

	// Anonymous access redirects to the login page, which returns to the
	// page asked for once the user signs in.
	res, _ := request("GET", "/admin/products", nil, false)
	if res.StatusCode != 303 || res.Header.Get("Location") != "/admin/login?return=%2Fadmin%2Fproducts" {
		t.Fatalf("anonymous resource access was not redirected to login: %d %q", res.StatusCode, res.Header.Get("Location"))
	}

	// The source preview embeds the real files and refuses non-catalogue IDs.
	res, page := request("GET", "/admin/demo/source/dashboard", nil, false)
	var source sourcePage
	if res.StatusCode != 200 || json.Unmarshal([]byte(page), &source) != nil || source.Custom == "" {
		t.Fatal("the public dashboard source did not identify its custom content")
	}
	for _, file := range source.Files {
		original, err := os.ReadFile(file.Path)
		if err != nil || file.Code != string(original) {
			t.Fatalf("the preview did not embed the actual source of %s", file.Path)
		}
	}
	for _, id := range []string{"config_wasm.go", "main_test.go", "..%2Fconfig_native.go"} {
		res, _ = request("GET", "/admin/demo/source/"+id, nil, false)
		if res.StatusCode != 404 {
			t.Fatalf("the source endpoint accepted a non-catalogue path %q", id)
		}
	}

	// The login page fills in the demo credentials and enforces CSRF.
	res, page = request("GET", "/admin/login", nil, false)
	if res.StatusCode != 200 || csrf == "" {
		t.Fatal("the login page did not issue a CSRF token")
	}
	action, values := browserForm(t, page)
	if values.Get("Email") != database.DemoEmail || values.Get("Password") != database.DemoPassword {
		t.Fatalf("the rendered demo credentials were not filled in: email=%q, password filled=%t", values.Get("Email"), values.Get("Password") == database.DemoPassword)
	}
	res, _ = request("POST", action, values, false)
	if res.StatusCode != 403 {
		t.Fatalf("login without CSRF succeeded: %d", res.StatusCode)
	}
	res, page = request("POST", action, values, true)
	if res.StatusCode != 200 || res.Header.Get("HX-Redirect") != "/admin" {
		t.Fatalf("real login failed: %d %s", res.StatusCode, page)
	}

	// Every page renders with navigation, its source button and a working preview.
	resources := []string{"customers", "products", "categories", "orders", "team"}
	for _, route := range []string{"/admin", "/admin/showcase", "/admin/customers", "/admin/products", "/admin/categories", "/admin/orders", "/admin/team",
		"/admin/customers/create", "/admin/products/create", "/admin/categories/create", "/admin/orders/create", "/admin/team/create",
		"/admin/customers/1/edit", "/admin/products/1/edit", "/admin/categories/1/edit", "/admin/orders/1/edit", "/admin/team/1/edit",
		"/admin/customers/1/view", "/admin/products/1/view", "/admin/categories/1/view", "/admin/orders/1/view", "/admin/team/1/view"} {
		res, page = request("GET", route, nil, false)
		if res.StatusCode != 200 || strings.Contains(page, "<p>We encountered an error rendering") {
			t.Fatalf("%s failed to render: %d", route, res.StatusCode)
		}
		for _, resource := range resources {
			if !strings.Contains(page, `href="/admin/`+resource+`"`) {
				t.Fatalf("%s lost the %s list navigation", route, resource)
			}
		}
		preview := regexp.MustCompile(`data-demo-source="([^"]+)"`).FindStringSubmatch(page)
		if len(preview) != 2 {
			t.Fatalf("%s did not render its source button", route)
		}
		res, payload := request("GET", "/admin/demo/source/"+preview[1], nil, false)
		if res.StatusCode != 200 || json.Unmarshal([]byte(payload), &source) != nil || len(source.Files) == 0 {
			t.Fatalf("%s did not have a working source preview", route)
		}
		for _, file := range source.Files {
			original, err := os.ReadFile(file.Path)
			if err != nil || file.Code != string(original) {
				t.Fatalf("%s showed stale source for %s", route, file.Path)
			}
		}
	}

	// Header actions navigate to the matching create pages.
	// Customers and products create in a modal; their icon action opens the full page.
	for _, action := range []string{"customers/header-actions/create-page", "products/header-actions/create-page", "categories/header-actions/create", "orders/header-actions/create"} {
		res, _ = request("POST", "/admin/"+action, url.Values{}, true)
		assertNavigation(t, res, "/admin/"+strings.Split(action, "/")[0]+"/create")
	}

	// Categories: the live name field fills in an empty slug.
	_, page = request("GET", "/admin/categories/create", nil, false)
	action, values = browserForm(t, page)
	setField(t, values, "Name", "Native Live Category")
	setField(t, values, "Slug", "")
	liveRoute := strings.Replace(action, "/action?", "/live?", 1)
	res, page = request("POST", liveRoute, values, true, [2]string{"X-Iridium-Field", "Name"})
	if res.StatusCode != 200 {
		t.Fatalf("a fresh category could not resolve its live name: %d %s", res.StatusCode, page)
	}
	_, liveValues := browserForm(t, page)
	if liveValues.Get("Slug") != "native-live-category" {
		t.Fatalf("the live name did not generate a slug: %q", liveValues.Get("Slug"))
	}
	setField(t, liveValues, "Name", "Native changed category")
	res, page = request("POST", liveRoute, liveValues, true, [2]string{"X-Iridium-Field", "Name"})
	if res.StatusCode != 200 {
		t.Fatalf("live name with a written slug failed: %d %s", res.StatusCode, page)
	}
	_, liveValues = browserForm(t, page)
	if liveValues.Get("Slug") != "native-live-category" {
		t.Fatal("a live name overwrote the visitor's slug")
	}

	// Products: create through the form, restock via a row action, edit and delete.
	var productCategory database.Category
	if err := db.First(&productCategory).Error; err != nil {
		t.Fatal(err)
	}
	_, page = request("GET", "/admin/products/create", nil, false)
	action, values = browserForm(t, page)
	setField(t, values, "Name", "Native workflow product")
	setField(t, values, "SKU", "TST-901")
	setField(t, values, "Cost", "21.50")
	setField(t, values, "Price", "42.75")
	setField(t, values, "Stock", "7")
	setField(t, values, "CategoryID", stringID(productCategory.ID))
	values.Set("Status", "active")
	values.Set("DiscountPct", "10")
	res, page = request("POST", action, values, true)
	if res.StatusCode != 200 {
		t.Fatalf("product create failed: %d %s", res.StatusCode, page)
	}
	var product database.Product
	if err := db.Where("name = ?", "Native workflow product").First(&product).Error; err != nil {
		t.Fatalf("submitted product was not saved: %v; %s", err, page)
	}
	if product.Price != 42.75 || product.Stock != 7 || product.DiscountPct != 10 || product.SKU != "TST-901" || product.Cost != 21.50 {
		t.Fatalf("submitted product values were lost: %+v", product)
	}
	_, page = request("GET", "/admin/products?search=Native+workflow+product", nil, false)
	res, _ = request("POST", rowAction(t, page, stringID(product.ID), "restock"), url.Values{}, false)
	if res.StatusCode != 403 {
		t.Fatal("restocking without a CSRF token was accepted")
	}
	res, response := request("POST", rowAction(t, page, stringID(product.ID), "restock"), url.Values{}, true)
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("HX-Trigger"), "refresh-table") {
		t.Fatalf("restocking did not refresh the table: %d %s", res.StatusCode, response)
	}
	if err := db.First(&product, product.ID).Error; err != nil || product.Stock != 17 {
		t.Fatalf("the restock action did not persist the stock change: %+v %v", product, err)
	}
	var inventory float64
	if err := db.Model(&database.Product{}).Select("SUM(price * stock)").Scan(&inventory).Error; err != nil {
		t.Fatal(err)
	}
	_, page = request("GET", "/admin", nil, false)
	if got := metricValue(t, page, "Inventory value"); got != "$"+gallery.FormatNumber(inventory, 2) {
		t.Fatalf("the dashboard kept stale inventory after restocking: %s", got)
	}
	_, page = request("GET", "/admin/products/"+stringID(product.ID)+"/edit", nil, false)
	action, values = browserForm(t, page)
	setField(t, values, "Price", "0")
	setField(t, values, "Stock", "0")
	res, page = request("POST", action, values, true)
	if res.StatusCode != 200 {
		t.Fatalf("product edit failed: %d %s", res.StatusCode, page)
	}
	if err := db.First(&product, product.ID).Error; err != nil {
		t.Fatal(err)
	}
	if product.Price != 0 || product.Stock != 0 {
		t.Fatalf("zero-valued edits were not saved: %+v", product)
	}
	_, page = request("GET", "/admin/products/"+stringID(product.ID)+"/view", nil, false)
	var deleteRoute string
	for _, tag := range regexp.MustCompile(`<button\b[^>]*>`).FindAllString(page, -1) {
		if route := attributes(tag)["hx-post"]; strings.Contains(route, "/delete") {
			deleteRoute = route
			break
		}
	}
	if deleteRoute == "" {
		t.Fatal("the product delete action did not render")
	}
	res, page = request("POST", deleteRoute, url.Values{}, true)
	if res.StatusCode != 200 {
		t.Fatalf("product delete failed: %d %s", res.StatusCode, page)
	}
	assertNavigation(t, res, "/admin/products")
	var remaining int64
	if err := db.Model(&database.Product{}).Where("id = ?", product.ID).Count(&remaining).Error; err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatal("the delete action left its product in the database")
	}

	// Orders: create through the wizard with a repeater line item; the total is
	// derived from the items, then the row action advances the status.
	var customer database.Customer
	if err := db.First(&customer).Error; err != nil {
		t.Fatal(err)
	}
	var orderProduct database.Product
	if err := db.First(&orderProduct).Error; err != nil {
		t.Fatal(err)
	}
	_, page = request("GET", "/admin/orders/create", nil, false)
	action, values = browserForm(t, page)
	setField(t, values, "CustomerID", stringID(customer.ID))
	setField(t, values, "OrderNumber", "NW-TEST-01")
	values.Set("Status", "pending")
	setField(t, values, "Items[0].ProductID", stringID(orderProduct.ID))
	res, page = request("POST", strings.Replace(action, "/action?", "/live?", 1), values, true, [2]string{"X-Iridium-Field", "Items[0].ProductID"})
	if res.StatusCode != 200 {
		t.Fatalf("the product live field failed: %d %s", res.StatusCode, page)
	}
	_, values = browserForm(t, page)
	if values.Get("Items[0].UnitPrice") != fmt.Sprintf("%.2f", orderProduct.Price*(1-orderProduct.DiscountPct/100)) {
		t.Fatal("selecting an order product did not fill its discounted unit price")
	}
	values.Set("Status", "pending")
	setField(t, values, "Items[0].Quantity", "3")
	setField(t, values, "Items[0].UnitPrice", "9.99")
	res, page = request("POST", strings.Replace(action, "/action?", "/live?", 1), values, true, [2]string{"X-Iridium-Field", "Items[0].Quantity"})
	if res.StatusCode != 200 || !strings.Contains(page, "$29.97") {
		t.Fatalf("changing the quantity did not update the order review: %d %s", res.StatusCode, page)
	}
	_, values = browserForm(t, page)
	values.Set("Priority", "true")
	res, page = request("POST", action, values, true)
	if res.StatusCode != 200 {
		t.Fatalf("order create failed: %d %s", res.StatusCode, page)
	}
	var order database.Order
	if err := db.Where("order_number = ?", "NW-TEST-01").First(&order).Error; err != nil {
		t.Fatalf("submitted order was not saved: %v; %s", err, page)
	}
	if len(order.Items) != 1 || order.Items[0].Quantity != 3 || order.Items[0].UnitPrice != 9.99 || order.Total != 29.97 {
		t.Fatalf("the wizard did not persist its repeater line item: %+v", order)
	}
	if !order.Priority {
		t.Fatal("the wizard did not persist the priority switch")
	}
	_, page = request("GET", "/admin/orders?search=NW-TEST-01", nil, false)
	res, response = request("POST", rowAction(t, page, stringID(order.ID), "advance"), url.Values{}, true)
	if res.StatusCode != 200 {
		t.Fatalf("advancing an order failed: %d %s", res.StatusCode, response)
	}
	if err := db.First(&order, order.ID).Error; err != nil || order.Status != "processing" {
		t.Fatalf("the advance action did not move the order: %+v %v", order, err)
	}
	if len(order.Items) != 1 || order.Items[0].Name != orderProduct.Name || order.Total != 29.97 {
		t.Fatal("advancing an order lost its line items or total")
	}

	// A shipment created through a nested page belongs to its route's order;
	// a forged field and a different parent route cannot move or edit it.
	nestedBase := "/admin/orders/" + stringID(order.ID) + "/view/shipments"
	_, page = request("GET", nestedBase+"/create", nil, false)
	action, values = browserForm(t, page)
	setField(t, values, "Carrier", "Canada Post")
	setField(t, values, "TrackingNumber", "NW-NATIVE-TRACKING")
	values.Set("Status", "pending")
	forged := url.Values{}
	for key, value := range values {
		forged[key] = append([]string(nil), value...)
	}
	forged.Set("OrderID", "1")
	res, _ = request("POST", action, forged, true)
	if res.StatusCode != 400 {
		t.Fatalf("a shipment draft accepted a forged parent field: %d", res.StatusCode)
	}
	res, page = request("POST", action, values, true)
	if res.StatusCode != 200 {
		t.Fatalf("shipment create failed at %s: %d %s", action, res.StatusCode, page)
	}
	var createdShipment database.Shipment
	if err := db.Where("tracking_number = ?", "NW-NATIVE-TRACKING").First(&createdShipment).Error; err != nil || createdShipment.OrderID != order.ID {
		t.Fatalf("nested shipment saved under the wrong order: %+v %v", createdShipment, err)
	}
	_, page = request("GET", nestedBase+"/"+stringID(createdShipment.ID)+"/edit", nil, false)
	action, values = browserForm(t, page)
	setField(t, values, "TrackingNumber", "NW-NATIVE-UPDATED")
	values.Set("Status", "in_transit")
	res, page = request("POST", action, values, true)
	if res.StatusCode != 200 {
		t.Fatalf("shipment edit failed: %d %s", res.StatusCode, page)
	}
	if err := db.First(&createdShipment, createdShipment.ID).Error; err != nil || createdShipment.TrackingNumber != "NW-NATIVE-UPDATED" || createdShipment.Status != "in_transit" {
		t.Fatalf("shipment edit was not persisted: %+v %v", createdShipment, err)
	}
	res, _ = request("GET", "/admin/orders/1/view/shipments/"+stringID(createdShipment.ID)+"/edit", nil, false)
	if res.StatusCode != 404 {
		t.Fatalf("another order exposed the shipment edit page: %d", res.StatusCode)
	}
	res, _ = request("POST", strings.Replace(action, nestedBase, "/admin/orders/1/view/shipments", 1), values, true)
	if res.StatusCode == 200 {
		t.Fatal("a forged parent route accepted a shipment update")
	}
	// The order view page renders its nested shipments table and the nested
	// shipment edit page resolves through the order's route.
	_, page = request("GET", "/admin/orders/1/view", nil, false)
	if !strings.Contains(page, "Shipments") {
		t.Fatal("the order view did not render its shipments table widget")
	}
	if !strings.Contains(page, customer.Name) || !strings.Contains(page, orderProduct.Name) {
		t.Fatal("the order view rendered IDs instead of customer and product names")
	}
	// Referenced records remain available, with a useful warning from the action.
	for _, blocked := range []struct {
		route string
		model any
	}{
		{"/admin/products/1/view/header-actions/delete-product", &database.Product{}},
		{"/admin/categories/1/view/header-actions/delete-category", &database.Category{}},
		{"/admin/customers/1/view/header-actions/delete-customer", &database.Customer{}},
		{"/admin/orders/1/view/header-actions/delete-order", &database.Order{}},
	} {
		res, response = request("POST", blocked.route, url.Values{}, true)
		if res.StatusCode != 200 || res.Header.Get("HX-Location") != "" {
			t.Fatalf("referenced record deletion did not keep the current record available: %d %s", res.StatusCode, response)
		}
		var count int64
		if err := db.Model(blocked.model).Where("id = ?", 1).Count(&count).Error; err != nil || count != 1 {
			t.Fatalf("the action removed a referenced record: %d %v", count, err)
		}
	}
	var shipment database.Shipment
	if err := db.Where("order_id = ?", 1).First(&shipment).Error; err == nil {
		res, page = request("GET", "/admin/orders/1/view/shipments/"+stringID(shipment.ID)+"/edit", nil, false)
		if res.StatusCode != 200 || strings.Contains(page, "<p>We encountered an error rendering") {
			t.Fatalf("the nested shipment edit page failed to render: %d", res.StatusCode)
		}
	}

	// Team: editing an account keeps its password hash intact.
	var account database.User
	if err := db.Where("email = ?", database.DemoEmail).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	hash := account.PasswordHash
	_, page = request("GET", "/admin/team/"+stringID(account.ID)+"/edit", nil, false)
	action, values = browserForm(t, page)
	setField(t, values, "Name", "Renamed Demo Admin")
	setField(t, values, "Password", "")
	res, page = request("POST", action, values, true)
	if res.StatusCode != 200 {
		t.Fatalf("user edit failed: %d %s", res.StatusCode, page)
	}
	if err := db.First(&account, account.ID).Error; err != nil {
		t.Fatal(err)
	}
	if account.Name != "Renamed Demo Admin" || account.PasswordHash != hash || bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(database.DemoPassword)) != nil {
		t.Fatal("editing a user changed or lost its password hash")
	}
	res, _ = request("POST", "/admin/team/1/view/header-actions/delete-account", url.Values{}, true)
	if res.StatusCode != 403 {
		t.Fatalf("an admin could delete their signed-in account: %d", res.StatusCode)
	}
	res, page = request("POST", "/admin/menu/menu-actions/logout", url.Values{}, true)
	if res.StatusCode != 200 || res.Header.Get("HX-Redirect") != "/admin/login" {
		t.Fatalf("signing out did not return to login: %d %s %s", res.StatusCode, res.Header.Get("HX-Redirect"), page)
	}
	res, _ = request("GET", "/admin/products", nil, false)
	if res.StatusCode != 303 || res.Header.Get("Location") != "/admin/login?return=%2Fadmin%2Fproducts" {
		t.Fatalf("signing out left the authenticated session usable: %d %q", res.StatusCode, res.Header.Get("Location"))
	}
}

// TestStaffRoleAccess signs in as a staff account and checks that admin-only
// pages and actions are locked away while read access still works.
func TestStaffRoleAccess(t *testing.T) {
	db, err := database.InitDB(filepath.Join(t.TempDir(), "demo.db"))
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	h, _ := testHandler(t)
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	csrf := ""
	request := func(method, route string, values url.Values, useCSRF bool) (*http.Response, string) {
		t.Helper()
		var body io.Reader
		if values != nil {
			body = strings.NewReader(values.Encode())
		}
		r, err := http.NewRequest(method, server.URL+route, body)
		if err != nil {
			t.Fatal(err)
		}
		if values != nil {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("HX-Request", "true")
			r.Header.Set("HX-Current-URL", server.URL+route)
		}
		if useCSRF {
			r.Header.Set("X-CSRF-Token", csrf)
		}
		res, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, _ := io.ReadAll(res.Body)
		if token := res.Header.Get("X-CSRF-Token"); token != "" {
			csrf = token
		}
		return res, string(data)
	}

	res, page := request("GET", "/admin/login", nil, false)
	action, values := browserForm(t, page)
	setField(t, values, "Email", "maria@northwind.dev")
	setField(t, values, "Password", database.DemoPassword)
	res, _ = request("POST", action, values, true)
	if res.StatusCode != 200 {
		t.Fatalf("staff login failed: %d", res.StatusCode)
	}

	// Read pages render.
	res, _ = request("GET", "/admin/products", nil, false)
	if res.StatusCode != 200 {
		t.Fatalf("staff could not read products: %d", res.StatusCode)
	}

	// Admin-only pages answer 403.
	for _, route := range []string{"/admin/team/create", "/admin/team/1/edit"} {
		res, _ = request("GET", route, nil, false)
		if res.StatusCode != 403 {
			t.Fatalf("staff accessed admin-only page %s: %d", route, res.StatusCode)
		}
	}

	// Admin-only record actions are hidden from the staff view.
	_, page = request("GET", "/admin/products/1/view", nil, false)
	if strings.Contains(page, "Delete Product") {
		t.Fatal("the staff view rendered the admin-only delete action")
	}
	// The invite action is hidden from the staff team list.
	_, page = request("GET", "/admin/team", nil, false)
	if strings.Contains(page, "Invite Member") {
		t.Fatal("the staff team list rendered the admin-only invite action")
	}
	for _, route := range []string{"/admin/products/1/view/header-actions/delete-product", "/admin/categories/1/view/header-actions/delete-category", "/admin/customers/1/view/header-actions/delete-customer", "/admin/orders/1/view/header-actions/delete-order", "/admin/products/table/bulk-actions/archive", "/admin/orders/table/bulk-actions/cancel-selected", "/admin/team/1/view/header-actions/delete-account"} {
		res, _ = request("POST", route, url.Values{"ids": {"1"}}, true)
		if res.StatusCode != 403 {
			t.Fatalf("a direct staff request reached an admin action %s: %d", route, res.StatusCode)
		}
	}
}

func rowAction(t *testing.T, page, id, name string) string {
	t.Helper()
	row := regexp.MustCompile(`<tr\b[^>]*data-row-id="` + regexp.QuoteMeta(id) + `"[^>]*>[\s\S]*?</tr>`).FindString(page)
	for _, button := range regexp.MustCompile(`<button\b[^>]*>`).FindAllString(row, -1) {
		if values := attributes(button); values["name"] == name && values["hx-post"] != "" {
			return values["hx-post"]
		}
	}
	t.Fatalf("record %s did not render its %s row action", id, name)
	return ""
}

// metricValue reads a KPI tile from the widget gallery's Metrics widget.
func metricValue(t *testing.T, page, label string) string {
	t.Helper()
	tile := regexp.MustCompile(`<span class="irwg-metric-label">` + regexp.QuoteMeta(label) + `</span>[\s\S]*?(<div class="irwg-metric-value"[^>]*>)`).FindStringSubmatch(page)
	if len(tile) == 2 {
		if value := attributes(tile[1])["data-count-to"]; value != "" {
			return value
		}
	}
	t.Fatalf("metric %s is absent", label)
	return ""
}

func stringID(id uint) string { return strconv.FormatUint(uint64(id), 10) }

func assertNavigation(t *testing.T, response *http.Response, destination string) {
	t.Helper()
	var location struct{ Path string }
	if err := json.Unmarshal([]byte(response.Header.Get("HX-Location")), &location); err != nil {
		t.Fatalf("action did not return a navigation: %v", err)
	}
	if response.StatusCode != http.StatusOK || location.Path != destination {
		t.Fatalf("action navigated to %q with status %d, want %q", location.Path, response.StatusCode, destination)
	}
}

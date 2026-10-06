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

	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium/network/sse"
	"golang.org/x/crypto/bcrypt"
)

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
	t.Fatalf("field %s is absent from the rendered form", field)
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
	server := httptest.NewServer(buildHandler())
	t.Cleanup(server.Close)
	t.Cleanup(sse.GlobalBroker.Close)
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
	res, _ := request("GET", "/admin/products", nil, false)
	if res.StatusCode != 303 || res.Header.Get("Location") != "/admin/login" {
		t.Fatal("anonymous resource access was not redirected to login")
	}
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
	for _, route := range []string{"/admin", "/admin/users", "/admin/products", "/admin/appointments", "/admin/users/create", "/admin/products/create", "/admin/appointments/create", "/admin/users/1/edit", "/admin/products/1/edit", "/admin/appointments/1/edit", "/admin/users/1/view", "/admin/products/1/view", "/admin/appointments/1/view"} {
		res, page = request("GET", route, nil, false)
		if res.StatusCode != 200 || strings.Contains(page, "<p>We encountered an error rendering") {
			t.Fatalf("%s failed to render: %d", route, res.StatusCode)
		}
		for _, resource := range []string{"users", "products", "appointments"} {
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
	for _, resource := range []string{"users", "products", "appointments"} {
		res, _ = request("POST", "/admin/"+resource+"/header-actions/create", url.Values{}, true)
		assertNavigation(t, res, "/admin/"+resource+"/create")
	}
	_, page = request("GET", "/admin/appointments/create", nil, false)
	action, values = browserForm(t, page)
	setField(t, values, "Title", "Native live appointment")
	values.Set("Status", "scheduled")
	liveRoute := strings.Replace(action, "/action?", "/live?", 1)
	res, page = request("POST", liveRoute, values, true, [2]string{"X-Iridium-Field", "Title"})
	if res.StatusCode != 200 {
		t.Fatalf("a fresh appointment could not resolve its live title: %d %s", res.StatusCode, page)
	}
	_, liveValues := browserForm(t, page)
	if !strings.Contains(liveValues.Encode(), url.QueryEscape("Title updated to: Native live appointment")) {
		t.Fatal("a live title did not fill the initially empty description")
	}
	setField(t, liveValues, "Title", "Native changed title")
	setField(t, liveValues, "Description", "Meeting notes written by the visitor")
	res, page = request("POST", liveRoute, liveValues, true, [2]string{"X-Iridium-Field", "Title"})
	if res.StatusCode != 200 {
		t.Fatalf("live title with written notes failed: %d %s", res.StatusCode, page)
	}
	_, liveValues = browserForm(t, page)
	if !strings.Contains(liveValues.Encode(), url.QueryEscape("Meeting notes written by the visitor")) {
		t.Fatal("a live title overwrote the visitor's meeting notes")
	}
	_, page = request("GET", "/admin/products/create", nil, false)
	action, values = browserForm(t, page)
	setField(t, values, "Name", "Native workflow product")
	setField(t, values, "Price", "42.75")
	setField(t, values, "Stock", "7")
	res, page = request("POST", action, values, true)
	if res.StatusCode != 200 {
		t.Fatalf("product create failed: %d %s", res.StatusCode, page)
	}
	var product database.Product
	if err := db.Where("name = ?", "Native workflow product").First(&product).Error; err != nil {
		t.Fatalf("submitted product was not saved: %v; %s", err, page)
	}
	if product.Price != 42.75 || product.Stock != 7 {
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
	if got := statValue(t, page, "Total Inventory Value"); got != fmt.Sprintf("$%.2f CAD", inventory) {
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

	var account database.User
	if err := db.Where("email = ?", database.DemoEmail).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	hash := account.PasswordHash
	_, page = request("GET", "/admin/users/"+stringID(account.ID)+"/edit", nil, false)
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
	var scheduled, completed int64
	db.Model(&database.Appointment{}).Where("status = ?", "scheduled").Count(&scheduled)
	db.Model(&database.Appointment{}).Where("status = ?", "completed").Count(&completed)
	_, page = request("GET", "/admin/appointments?search=Product+Demo", nil, false)
	res, response = request("POST", rowAction(t, page, "1", "complete"), url.Values{}, true)
	if res.StatusCode != 200 {
		t.Fatalf("completing an appointment failed: %d %s", res.StatusCode, response)
	}
	var appointment database.Appointment
	if err := db.First(&appointment, 1).Error; err != nil || appointment.Status != "completed" {
		t.Fatal("the completion action did not save the appointment")
	}
	_, page = request("GET", "/admin/appointments", nil, false)
	if statValue(t, page, "Scheduled") != strconv.FormatInt(scheduled-1, 10) || statValue(t, page, "Completed") != strconv.FormatInt(completed+1, 10) {
		t.Fatal("appointment statistics did not reflect the completion action")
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

func statValue(t *testing.T, page, title string) string {
	t.Helper()
	stat := regexp.MustCompile(`<p class="ir-stat-widget-title">` + regexp.QuoteMeta(title) + `</p>\s*<p\b[^>]*>`).FindString(page)
	if value := attributes(stat)["data-count-to"]; value != "" {
		return value
	}
	t.Fatalf("statistic %s is absent", title)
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

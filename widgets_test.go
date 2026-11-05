//go:build !(js && wasm)

package main

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium-demo/database"
)

// Record pages are forms of display fields: values read as text, badges,
// swatches and tables, with no inputs to edit.
func TestRecordPagesShowDisplayFields(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	pages := map[string][]string{
		"/admin/products/1/view":   {`data-display="key-value"`, "12-core, 4.1 GHz", `data-display="image"`, "Computers"},
		"/admin/orders/1/view":     {`data-display="badge"`, `data-display="repeater"`, "Journey", "/admin/customers/"},
		"/admin/customers/1/view":  {`data-display="badge"`, "mailto:", "Lifetime spend"},
		"/admin/suppliers/1/view":  {"Net 45", "★★★★★", "Value received"},
		"/admin/categories/4/view": {`href="/admin/categories/1/view"`, `data-display="color"`},
		"/admin/team/1/view":       {"Administrator", `data-display="image"`},
		"/admin/deliveries/1/view": {`data-display="repeater"`, "/admin/suppliers/"},
	}
	for route, wants := range pages {
		res, page := s.get(route)
		if res.StatusCode != 200 || strings.Contains(page, "<p>We encountered an error rendering") {
			t.Fatalf("%s failed to render: %d", route, res.StatusCode)
		}
		for _, want := range wants {
			if !strings.Contains(page, want) {
				t.Errorf("%s does not show %q", route, want)
			}
		}
		form := page[strings.Index(page, "<form"):]
		form = form[:strings.Index(form, "</form>")]
		if regexp.MustCompile(`<(input|textarea|select)\b[^>]*name="(Name|Email|Status|Price|Reference)"`).MatchString(form) {
			t.Errorf("%s still renders an input for a displayed value", route)
		}
	}
}

// A key-value field saves its rows in order into one JSON column.
func TestKeyValueFieldsSave(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	_, page := s.get("/admin/suppliers/1/edit")
	action, values := browserForm(t, page)
	if values.Get("Terms[1].Key") != "Payment" {
		t.Fatalf("the seeded terms did not render as key-value rows: %v", values)
	}
	values.Set("Terms[1].Value", "Net 15")
	if res, body := s.post(action, values); res.StatusCode != 200 {
		t.Fatalf("saving the terms failed: %d %s", res.StatusCode, body)
	}
	var supplier database.Supplier
	if err := database.DB.First(&supplier, 1).Error; err != nil {
		t.Fatal(err)
	}
	if len(supplier.Terms) != 5 || supplier.Terms[1].Key != "Payment" || supplier.Terms[1].Value != "Net 15" {
		t.Fatalf("the edited term was not saved in place: %+v", supplier.Terms)
	}

	// Keys must be distinct, so the pairs always convert to a map.
	values.Set("Terms[2].Key", "Payment")
	if res, _ := s.post(action, values); res.StatusCode != 422 {
		t.Fatalf("a repeated key was accepted: %d", res.StatusCode)
	}
	if _, page = s.get("/admin/suppliers/1/view"); !strings.Contains(page, "Net 15") {
		t.Fatal("the supplier page does not show the saved term")
	}
}

// The overview's gallery widgets read the store, and their buttons change it.
func TestOverviewWidgetActions(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	_, page := s.get("/admin")
	for _, want := range []string{"Inventory value", "Bench 1", "Order pipeline", "Best sellers", "Try the store", "Busy days"} {
		if !strings.Contains(page, want) {
			t.Errorf("the overview does not show %q", want)
		}
	}
	route := func(page, suffix string) string {
		t.Helper()
		m := regexp.MustCompile(`hx-post="([^"]*` + regexp.QuoteMeta(suffix) + `)"`).FindStringSubmatch(page)
		if len(m) != 2 {
			t.Fatalf("the %s button did not render", suffix)
		}
		return htmlUnescape(m[1])
	}

	var before, after int64
	database.DB.Model(&database.Order{}).Count(&before)
	res, body := s.post(route(page, "/actions/web-order"), url.Values{})
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("HX-Trigger"), "irwg:refresh") {
		t.Fatalf("taking a web order failed: %d %s", res.StatusCode, body)
	}
	if database.DB.Model(&database.Order{}).Count(&after); after != before+1 {
		t.Fatalf("taking a web order added %d orders", after-before)
	}

	var low int64
	database.DB.Model(&database.Product{}).Where("status = ? AND stock < ?", "active", database.LowStockThreshold).Count(&low)
	if low == 0 || !strings.Contains(page, "below their reorder point") {
		t.Fatal("the seeded store has no low-stock callout to test")
	}
	res, _ = s.post(route(page, "/actions/restock"), url.Values{})
	if res.StatusCode != 200 || res.Header.Get("HX-Reswap") != "delete" {
		t.Fatalf("restocking did not remove the callout: %d %q", res.StatusCode, res.Header.Get("HX-Reswap"))
	}
	if database.DB.Model(&database.Product{}).Where("status = ? AND stock < ?", "active", database.LowStockThreshold).Count(&low); low != 0 {
		t.Fatalf("%d products are still low after restocking", low)
	}
	if _, page = s.get("/admin"); strings.Contains(page, "below their reorder point") {
		t.Fatal("the callout still shows with nothing low")
	}
}

// A pending order's journey releases it to the floor; other orders offer no
// release, and the server refuses one posted for them.
func TestOrderJourneyReleasesAPendingOrder(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	var order database.Order
	if err := database.DB.Where("status = ?", "pending").First(&order).Error; err != nil {
		t.Fatal(err)
	}
	_, page := s.get("/admin/orders/" + stringID(order.ID) + "/view")
	m := regexp.MustCompile(`hx-post="([^"]*/items/release)"`).FindStringSubmatch(page)
	if len(m) != 2 {
		t.Fatal("the pending order's journey has no release button")
	}
	release := htmlUnescape(m[1])
	if res, _ := s.post(release, url.Values{"irwg_item": {"shipped"}}); res.StatusCode != 403 {
		t.Fatalf("a release on another step was accepted: %d", res.StatusCode)
	}
	res, body := s.post(release, url.Values{"irwg_item": {"floor"}})
	if res.StatusCode != 200 || res.Header.Get("HX-Location") == "" {
		t.Fatalf("releasing the order failed: %d %s", res.StatusCode, body)
	}
	if database.DB.First(&order, order.ID); order.Status != "processing" {
		t.Fatalf("the order is %s after its release", order.Status)
	}
	if _, page = s.get("/admin/orders/" + stringID(order.ID) + "/view"); strings.Contains(page, "/items/release") {
		t.Fatal("a released order still offers a release")
	}
}

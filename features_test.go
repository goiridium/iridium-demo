//go:build !(js && wasm)

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/applog"
	"github.com/goiridium/iridium-demo/iridium/floor"
	"github.com/goiridium/iridium-demo/iridium/notify"
	"github.com/goiridium/iridium-demo/iridium/pages/receiving/preview"
	"github.com/goiridium/iridium-demo/iridium/warehouse"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/notification"
)

// session is a signed-in browser against a fresh demo database.
type session struct {
	t      *testing.T
	app    *iridium.IridiumApp
	server *httptest.Server
	client *http.Client
	csrf   string
}

func signIn(t *testing.T, email string) *session {
	t.Helper()
	db, err := database.InitDB(filepath.Join(t.TempDir(), "demo.db"))
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	h, app := testHandler(t)
	s := &session{t: t, app: app, server: httptest.NewServer(h)}
	t.Cleanup(s.server.Close)
	jar, _ := cookiejar.New(nil)
	s.client = &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	_, page := s.get("/admin/login")
	action, values := browserForm(t, page)
	setField(t, values, "Email", email)
	setField(t, values, "Password", database.DemoPassword)
	if res, body := s.post(action, values); res.StatusCode != 200 {
		t.Fatalf("sign in as %s failed: %d %s", email, res.StatusCode, body)
	}
	return s
}

func (s *session) get(route string) (*http.Response, string) {
	s.t.Helper()
	return s.do(http.MethodGet, route, nil, "")
}

func (s *session) post(route string, values url.Values, headers ...[2]string) (*http.Response, string) {
	s.t.Helper()
	return s.do(http.MethodPost, route, strings.NewReader(values.Encode()), "application/x-www-form-urlencoded", headers...)
}

func (s *session) do(method, route string, body io.Reader, contentType string, headers ...[2]string) (*http.Response, string) {
	s.t.Helper()
	r, err := http.NewRequest(method, s.server.URL+route, body)
	if err != nil {
		s.t.Fatal(err)
	}
	if method != http.MethodGet {
		r.Header.Set("Content-Type", contentType)
		r.Header.Set("HX-Request", "true")
		r.Header.Set("HX-Current-URL", s.server.URL+strings.Split(route, "/form/")[0])
		r.Header.Set("X-CSRF-Token", s.csrf)
	}
	for _, h := range headers {
		r.Header.Set(h[0], h[1])
	}
	res, err := s.client.Do(r)
	if err != nil {
		s.t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if token := res.Header.Get("X-CSRF-Token"); token != "" {
		s.csrf = token
	}
	return res, string(data)
}

// upload sends a file to a form's upload route, as FilePond does.
func (s *session) upload(action, state, field, name string, data []byte) string {
	s.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	w.WriteField("_iridium_state", state)
	part, _ := w.CreateFormFile(field, name)
	part.Write(data)
	w.Close()
	res, id := s.do(http.MethodPost, strings.Replace(action, "/action?", "/upload?", 1), &body, w.FormDataContentType(), [2]string{"Upload-File-Name", field})
	if res.StatusCode != 200 || !regexp.MustCompile(`^[a-f0-9-]{36}$`).MatchString(id) {
		s.t.Fatalf("upload failed: %d %s", res.StatusCode, id)
	}
	return id
}

func TestNewPagesRenderWithSource(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	for _, route := range []string{"/admin/receive", "/admin/receive?supplier=1", "/admin/floor", "/admin/activity",
		"/admin/suppliers", "/admin/suppliers/create", "/admin/suppliers/1/edit", "/admin/suppliers/1/view",
		"/admin/deliveries", "/admin/deliveries/1/view", "/admin/products/1/view", "/admin/warehouse/halls/2/aisles/1"} {
		res, page := s.get(route)
		if res.StatusCode != 200 || strings.Contains(page, "<p>We encountered an error rendering") {
			t.Fatalf("%s failed to render: %d", route, res.StatusCode)
		}
		if strings.HasPrefix(route, "/admin/deliveries") {
			continue
		}
		id := regexp.MustCompile(`data-demo-source="([^"]+)"`).FindStringSubmatch(page)
		if len(id) != 2 {
			t.Fatalf("%s did not render its source button", route)
		}
		res, payload := s.get("/admin/demo/source/" + id[1])
		var source sourcePage
		if res.StatusCode != 200 || json.Unmarshal([]byte(payload), &source) != nil || len(source.Files) == 0 {
			t.Fatalf("%s has no working source preview", route)
		}
	}
	// Header widgets are marked so the stylesheet spaces the table below them.
	if _, page := s.get("/admin/products"); !strings.Contains(page, "data-has-widgets") {
		t.Fatal("the product list's header widgets were not marked for spacing")
	}
}

// The upload field parses the CSV as soon as it arrives; the preview table
// shows each line's checks, and receiving updates stock, links the supplier to
// new products and records the delivery.
func TestReceivingAnUploadedDeliveryNote(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	var supplier database.Supplier
	database.DB.Where("name = ?", "Brightline Electronics").First(&supplier)
	supplierID := stringID(supplier.ID)

	_, page := s.get("/admin/receive?supplier=" + supplierID)
	if !strings.Contains(page, "Download a sample for Brightline Electronics") {
		t.Fatal("the supplier from the link was not preselected")
	}
	res, sample := s.get("/admin/receive/sample.csv?supplier=" + supplierID)
	if res.StatusCode != 200 || !strings.HasPrefix(sample, "sku,quantity,unit_cost\n") || !strings.Contains(sample, "XYZ-999") {
		t.Fatalf("the sample note is wrong: %d %q", res.StatusCode, sample)
	}

	action, values := browserForm(t, page)
	fileID := s.upload(action, values.Get("_iridium_state"), "Files", "delivery-note.csv", []byte(sample))
	values.Set("Files", fileID)
	res, live := s.post(strings.Replace(action, "/action?", "/live?", 1), values, [2]string{"X-Iridium-Field", "Files"})
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("HX-Trigger"), "refresh-table") {
		t.Fatalf("the upload did not refresh the preview: %d %s", res.StatusCode, live)
	}
	if !strings.Contains(live, "2 of 7 lines will be skipped") {
		t.Fatal("the live summary did not report the skipped lines")
	}
	_, page = s.get("/admin/receive?supplier=" + supplierID)
	for _, want := range []string{"XYZ-999", "Unknown SKU", "Quantity must be 1 to 10,000", "will be linked"} {
		if !strings.Contains(page, want) {
			t.Fatalf("the preview table is missing %q", want)
		}
	}

	var before []database.Product
	database.DB.Order("id").Find(&before)
	_, values = browserForm(t, live)
	values.Set("Files", fileID)
	res, body := s.post(action, values)
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("HX-Trigger"), `"title":"Some lines will be skipped"`) {
		t.Fatalf("receiving with skipped lines did not ask for confirmation: %d %s", res.StatusCode, res.Header.Get("HX-Trigger"))
	}
	values.Set("_iridium_confirmation", "confirmed")
	if res, body = s.post(action, values); res.StatusCode != 200 {
		t.Fatalf("receiving failed: %d %s", res.StatusCode, body)
	}

	var delivery database.Delivery
	if err := database.DB.Where("supplier_id = ?", supplier.ID).Order("id desc").First(&delivery).Error; err != nil || len(delivery.Lines) != 5 || delivery.Skipped != 2 {
		t.Fatalf("the delivery was not recorded: %+v %v", delivery, err)
	}
	linked := database.SuppliedProductIDs(t.Context(), supplier.ID)
	for _, line := range delivery.Lines {
		var after database.Product
		database.DB.First(&after, line.ProductID)
		var previous database.Product
		for _, p := range before {
			if p.ID == line.ProductID {
				previous = p
			}
		}
		if after.Stock != previous.Stock+line.Quantity || after.Cost != line.UnitCost {
			t.Fatalf("%s was not received: stock %d → %d, cost %.2f", after.SKU, previous.Stock, after.Stock, after.Cost)
		}
		if !linked[line.ProductID] {
			t.Fatalf("%s was not linked to the supplier", after.SKU)
		}
	}
	if preview.For(1) != nil {
		t.Fatal("the preview was kept after receiving")
	}
	var logged int64
	database.DB.Model(&database.Activity{}).Where("message LIKE ?", "Received "+delivery.Reference+"%").Count(&logged)
	if logged != 1 {
		t.Fatal("receiving was not logged")
	}
}

// The day picker is a table filter whose value the DriverFn reads to load
// that day's entries; it defaults to today and shows the chosen day.
func TestActivityLogLoadsOneDay(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	database.LogActivity(t.Context(), "Test", "team", "Entry written by the test", "")

	_, page := s.get("/admin/activity")
	today := time.Now().Format("2006-01-02")
	if !strings.Contains(page, "Entry written by the test") || !strings.Contains(page, `data-picker-default="&#34;`+today+`&#34;"`) {
		t.Fatal("the log did not open on today with its date shown")
	}
	var past database.Activity
	database.DB.Where("at < ?", time.Now().AddDate(0, 0, -3)).Order("at desc").First(&past)
	day := past.At.Local().Format("2006-01-02")
	_, page = s.get("/admin/activity?filter[Date]=" + day)
	if !strings.Contains(page, past.Message) || strings.Contains(page, "Entry written by the test") {
		t.Fatalf("choosing %s did not load that day alone", day)
	}
	if !strings.Contains(page, `data-picker-default="&#34;`+day+`&#34;"`) {
		t.Fatal("the picker did not show the chosen day")
	}
}

// Each step moves the benches on; finished orders ship with a shipment, the
// log records them and whoever released an order hears that it shipped.
func TestFloorShipsOrdersInProcessing(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	var processing []database.Order
	database.DB.Where("status = ?", "processing").Find(&processing)
	if len(processing) == 0 {
		t.Fatal("the seed has no orders in processing")
	}
	notify.Watch(processing[0].ID, 1)

	f := floor.New(rand.New(rand.NewPCG(1, 2)))
	// The app's context carries the notification centre the floor
	// announces shipments through, as the sampler's does.
	ctx := s.app.Context(t.Context())
	for range 30 {
		f.Step(ctx)
	}
	for _, o := range processing {
		var order database.Order
		database.DB.First(&order, o.ID)
		var shipments int64
		database.DB.Model(&database.Shipment{}).Where("order_id = ? AND status = ?", o.ID, "in_transit").Count(&shipments)
		if order.Status != "shipped" || shipments != 1 {
			t.Fatalf("%s was not shipped: %s with %d shipments", order.OrderNumber, order.Status, shipments)
		}
	}
	var logged, told int64
	database.DB.Model(&database.Activity{}).Where("kind = ? AND message LIKE ?", "shipping", "Packed "+processing[0].OrderNumber+"%").Count(&logged)
	database.DB.Model(&database.DatabaseNotification{}).Where("title = ?", processing[0].OrderNumber+" has shipped").Count(&told)
	if logged != 1 || told != 1 {
		t.Fatalf("shipping was logged %d times and announced %d times", logged, told)
	}
	for _, s := range f.Snapshot() {
		if s.OrderID != 0 {
			t.Fatalf("%s still holds an order with nothing left to pack", s.Bench)
		}
	}
}

// The supplier form validates as you type, and the supplier page manages the
// many-to-many link to products.
func TestSupplierValidationAndProductLinks(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	_, page := s.get("/admin/suppliers/create")
	action, values := browserForm(t, page)
	setField(t, values, "Name", "Test Supply Co")
	setField(t, values, "Email", "orders@brightline.example")
	setField(t, values, "Country", "Canada")
	setField(t, values, "LeadTimeDays", "30")
	values.Set("Rating", "2")
	values.Set("Preferred", "true")
	res, body := s.post(strings.Replace(action, "/action?", "/live?", 1), values, [2]string{"X-Iridium-Field", "LeadTimeDays"})
	if res.StatusCode != 200 && res.StatusCode != 422 || !strings.Contains(body, "Over three weeks") {
		t.Fatalf("the lead time hint did not update live: %d", res.StatusCode)
	}
	res, body = s.post(action, values)
	if res.StatusCode != 422 || !strings.Contains(body, "A supplier rated below 3") || !strings.Contains(body, "Another supplier already uses this email.") {
		t.Fatalf("an invalid supplier was not rejected with both messages: %d %v", res.StatusCode, regexp.MustCompile(`ir-validation-message-primary">[^<]*`).FindAllString(body, -1))
	}
	values.Set("Rating", "4")
	setField(t, values, "Email", "orders@testsupply.example")
	if res, body = s.post(action, values); res.StatusCode != 200 {
		t.Fatalf("a valid supplier was rejected: %d %s", res.StatusCode, body)
	}
	var supplier database.Supplier
	if err := database.DB.Where("name = ?", "Test Supply Co").First(&supplier).Error; err != nil || !supplier.Preferred || supplier.LeadTimeDays != 30 {
		t.Fatalf("the supplier was not saved: %+v %v", supplier, err)
	}

	view := "/admin/suppliers/" + stringID(supplier.ID) + "/view"
	_, page = s.get(view)
	modal := regexp.MustCompile(`hx-get="([^"]*link-products[^"]*)"`).FindStringSubmatch(page)
	if len(modal) != 2 {
		t.Fatal("the link products action did not render")
	}
	_, form := s.get(htmlUnescape(modal[1]))
	action, values = browserForm(t, form)
	values["ProductIDs"] = []string{"1", "2"}
	if res, body = s.post(action, values); res.StatusCode != 200 || !strings.Contains(res.Header.Get("HX-Trigger"), "refresh-table") {
		t.Fatalf("linking products failed: %d %s", res.StatusCode, body)
	}
	if linked := database.SuppliedProductIDs(t.Context(), supplier.ID); !linked[1] || !linked[2] || len(linked) != 2 {
		t.Fatalf("the products were not linked: %v", linked)
	}
	_, page = s.get(view)
	if res, _ = s.post(rowAction(t, page, "1", "unlink"), url.Values{}); res.StatusCode != 200 {
		t.Fatalf("unlinking failed: %d", res.StatusCode)
	}
	if linked := database.SuppliedProductIDs(t.Context(), supplier.ID); linked[1] || !linked[2] {
		t.Fatalf("unlinking removed the wrong link: %v", linked)
	}
	if _, page = s.get("/admin/products/2/view"); !strings.Contains(page, "Test Supply Co") {
		t.Fatal("the product page does not list its new supplier")
	}
}

func htmlUnescape(s string) string {
	return strings.NewReplacer("&amp;", "&", "&#34;", `"`, "&quot;", `"`).Replace(s)
}

// Notification buttons run inside the panel; View order must land on the
// order itself, not under a doubled panel path.
func TestNotificationButtonsOpenTheirOrder(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	var admin database.User
	database.DB.Where("email = ?", database.DemoEmail).First(&admin)
	if err := notification.New("Check order").Actions(notification.Invoke(notify.ViewOrder, uint(3))).Persist(s.app.Context(t.Context()), &admin); err != nil {
		t.Fatal(err)
	}
	_, inbox := s.get("/admin/ir/notifications")
	button := regexp.MustCompile(`hx-post="([^"]*view-order/invoke[^"]*)"`).FindStringSubmatch(inbox)
	if len(button) != 2 {
		t.Fatal("the inbox did not render the View order button")
	}
	res, _ := s.post(htmlUnescape(button[1]), url.Values{})
	var location struct{ Path string }
	if err := json.Unmarshal([]byte(res.Header.Get("HX-Location")), &location); err != nil || location.Path != "/admin/orders/3/view" {
		t.Fatalf("View order navigated to %q (%v)", location.Path, err)
	}
}

// A theme stylesheet loads after Iridium's, so a token it sets only in :root
// would override Iridium's dark value: every such token needs a .dark value.
func TestThemesGiveEveryTokenADarkValue(t *testing.T) {
	property := regexp.MustCompile(`(--[\w-]+)\s*:`)
	for _, theme := range []string{"ocean", "forest", "graphite", "rose"} {
		css, err := os.ReadFile("public/runtime/themes/" + theme + ".css")
		if err != nil {
			t.Fatal(err)
		}
		root, dark, ok := strings.Cut(string(css), ".dark {")
		if !ok {
			t.Fatalf("%s has no dark block", theme)
		}
		inDark := map[string]bool{}
		for _, m := range property.FindAllStringSubmatch(dark, -1) {
			inDark[m[1]] = true
		}
		for _, m := range property.FindAllStringSubmatch(root, -1) {
			if m[1] != "--radius" && !inDark[m[1]] {
				t.Errorf("%s sets %s for light mode only", theme, m[1])
			}
		}
	}
}

// Customers and products are created and edited in modals over their tables;
// saving refreshes the table and the dedicated pages stay reachable.
// Seeded records show bundled artwork but keep their upload fields empty, so
// Iridium accepts their saves; an upload field only ever holds upload IDs.
func TestSeededRecordsSaveAndShowTheirArtwork(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	for _, route := range []string{"/admin/products/17/edit", "/admin/customers/1/edit", "/admin/team/2/edit"} {
		_, page := s.get(route)
		action, values := browserForm(t, page)
		if res, body := s.post(action, values); res.StatusCode != 200 {
			t.Fatalf("saving %s unchanged failed: %d %s", route, res.StatusCode, body)
		}
	}
	for route, artwork := range map[string]string{
		"/admin/products":  "/runtime/catalogue/accessory.svg",
		"/admin/customers": "/runtime/catalogue/customer-1.svg",
		"/admin/team":      "/runtime/catalogue/team-2.svg",
	} {
		if _, page := s.get(route); !strings.Contains(page, `src="`+artwork+`"`) {
			t.Fatalf("%s does not show the seeded artwork %s", route, artwork)
		}
	}
}

// A database seeded before Artwork existed has the bundled pictures in its
// upload fields; opening it moves them out.
func TestOldDatabasesMoveArtworkOutOfUploads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo.db")
	db, err := database.InitDB(path)
	if err != nil {
		t.Fatal(err)
	}
	// AutoMigrate leaves the new column NULL on existing rows.
	db.Exec("UPDATE products SET image_url = artwork, artwork = NULL")
	db.Exec("UPDATE customers SET avatar_url = artwork, artwork = NULL")
	db.Exec("UPDATE users SET artwork = NULL")
	pool, _ := db.DB()
	pool.Close()
	if db, err = database.InitDB(path); err != nil {
		t.Fatal(err)
	}
	pool, _ = db.DB()
	t.Cleanup(func() { pool.Close() })
	var product database.Product
	var customer database.Customer
	var user database.User
	db.First(&product, 17)
	db.First(&customer, 1)
	db.Where("email = ?", database.DemoEmail).First(&user)
	if product.ImageURL != "" || product.Artwork != "/runtime/catalogue/accessory.svg" ||
		customer.AvatarURL != "" || customer.Artwork != "/runtime/catalogue/customer-1.svg" ||
		user.Artwork != "/runtime/catalogue/team-1.svg" {
		t.Fatalf("the artwork was not moved: product %q/%q, customer %q/%q, user %q",
			product.ImageURL, product.Artwork, customer.AvatarURL, customer.Artwork, user.Artwork)
	}
}

func TestModalCreateAndEdit(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	_, form := s.get("/admin/customers/header-actions/create/modal/form")
	action, values := browserForm(t, form)
	setField(t, values, "Name", "Modal Customer")
	setField(t, values, "Email", "modal@example.com")
	values.Set("Tier", "silver")
	res, body := s.post(action, values)
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("HX-Trigger"), "refresh-table") {
		t.Fatalf("creating in the modal did not refresh the table: %d %s", res.StatusCode, body)
	}
	var created database.Customer
	if err := database.DB.Where("email = ?", "modal@example.com").First(&created).Error; err != nil || created.Tier != "silver" {
		t.Fatalf("the modal did not create the customer: %+v %v", created, err)
	}

	_, form = s.get("/admin/customers/table/actions/" + stringID(created.ID) + "/row-click/modal/form")
	action, values = browserForm(t, form)
	if values.Get("Name") != "Modal Customer" {
		t.Fatal("the edit modal did not load the row's record")
	}
	setField(t, values, "Name", "Modal Customer Renamed")
	if res, body = s.post(action, values); res.StatusCode != 200 || !strings.Contains(res.Header.Get("HX-Trigger"), "refresh-table") {
		t.Fatalf("editing in the modal failed: %d %s", res.StatusCode, body)
	}
	database.DB.First(&created, created.ID)
	if created.Name != "Modal Customer Renamed" {
		t.Fatalf("the edit modal did not save: %q", created.Name)
	}

	_, form = s.get("/admin/products/table/actions/2/row-click/modal/form")
	if !strings.Contains(form, "MARGIN") || !strings.Contains(form, `name="SKU"`) {
		t.Fatal("the product edit modal is not the full form")
	}
	// Forms stack to one column on phones.
	if !strings.Contains(form, "grid-cols-1 sm:grid-cols-2") || strings.Contains(form, `"grid grid-cols-2`) {
		t.Fatal("the product form does not collapse to one column on phones")
	}
	// The View row action opens the record page, which links to the full edit page.
	for _, resource := range []string{"customers", "products"} {
		res, _ := s.post("/admin/"+resource+"/actions/table/actions/2/view", url.Values{})
		var location struct{ Path string }
		if err := json.Unmarshal([]byte(res.Header.Get("HX-Location")), &location); err != nil || location.Path != "/admin/"+resource+"/2/view" {
			t.Fatalf("the %s View action did not open the record page: %q", resource, res.Header.Get("HX-Location"))
		}
	}
	for _, route := range []string{"/admin/customers/create", "/admin/products/create"} {
		if res, _ := s.get(route); res.StatusCode != 200 {
			t.Fatalf("the dedicated page %s is gone: %d", route, res.StatusCode)
		}
	}
	if _, page := s.get("/admin/products"); strings.Contains(page, `href="/admin/products/create"`) {
		t.Fatal("the create page still appears in the navigation")
	}
}

// Each user's table settings change how the same table definition renders.
func TestTableSettingsArePerUser(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	_, page := s.get("/admin/orders")
	if !strings.Contains(page, `infinite&#34;:false`) || !strings.Contains(page, `data-col-key="CustomerID"`) {
		t.Fatal("the order table did not start with its defaults")
	}
	modal := regexp.MustCompile(`hx-get="([^"]*table-settings[^"]*)"`).FindStringSubmatch(page)
	if len(modal) != 2 {
		t.Fatal("the table settings button did not render")
	}
	_, form := s.get(htmlUnescape(modal[1]))
	action, values := browserForm(t, form)
	values.Set("Infinite", "true")
	values["HiddenColumns"] = []string{"CustomerID"}
	values.Set("Density", "mini")
	res, body := s.post(action, values)
	if res.StatusCode != 200 || res.Header.Get("HX-Redirect") == "" {
		t.Fatalf("saving table settings did not reload the page: %d %s", res.StatusCode, body)
	}
	var admin database.User
	database.DB.Where("email = ?", database.DemoEmail).First(&admin)
	if prefs := admin.TablePrefs["orders"]; !prefs.Infinite || prefs.Density != "mini" || len(prefs.HiddenColumns) != 1 {
		t.Fatalf("the settings were not saved: %+v", prefs)
	}
	_, page = s.get("/admin/orders")
	if !strings.Contains(page, `infinite&#34;:true`) || strings.Contains(page, `data-col-key="CustomerID"`) || !strings.Contains(page, `data-density="mini"`) {
		t.Fatal("the saved settings did not change the table")
	}

	// Another user still sees the defaults.
	var maria database.User
	database.DB.Where("email = ?", "maria@northwind.dev").First(&maria)
	if _, ok := maria.TablePrefs["orders"]; ok {
		t.Fatal("one user's settings reached another account")
	}
}

// The warehouse navigation is three levels deep and every aisle link opens
// one record page; closing an aisle moves its bins to the hall's open aisles.
func TestWarehouseAislesAndBins(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	t.Cleanup(func() {
		warehouse.Mu.Lock()
		warehouse.Halls[2].Aisles[0].Closed = false
		warehouse.Mu.Unlock()
	})
	_, page := s.get("/admin/warehouse/halls/3/aisles/1")
	for _, want := range []string{`href="/admin/warehouse/halls/1/aisles/3"`, "Mezzanine", "M1-01", "Next aisle"} {
		if !strings.Contains(page, want) {
			t.Fatalf("the aisle page is missing %q", want)
		}
	}
	if strings.Contains(page, "Previous aisle") {
		t.Fatal("the first aisle offered a previous aisle")
	}
	// Next and Previous stay inside the panel.
	res, _ := s.post("/admin/warehouse/halls/3/aisles/1/header-actions/next", url.Values{})
	assertNavigation(t, res, "/admin/warehouse/halls/3/aisles/2")
	res, _ = s.post("/admin/warehouse/halls/3/aisles/2/header-actions/previous", url.Values{})
	assertNavigation(t, res, "/admin/warehouse/halls/3/aisles/1")
	before := strings.Count(page, `data-row-id=`)

	action, values := browserForm(t, page)
	values.Set("Closed", "true")
	if res, body := s.post(action, values); res.StatusCode != 200 {
		t.Fatalf("saving the aisle failed: %d %s", res.StatusCode, body)
	}
	_, page = s.get("/admin/warehouse/halls/3/aisles/1")
	if strings.Contains(page, "M1-01") || !strings.Contains(page, "M1 · closed") {
		t.Fatal("closing the aisle did not empty it or relabel its link")
	}
	_, next := s.get("/admin/warehouse/halls/3/aisles/2")
	if strings.Count(next, `data-row-id=`) <= before {
		t.Fatal("the closed aisle's bins did not move to the open aisle")
	}
}

// The control room is a layout-manager multiview: a new session starts from
// the default arrangement of live widgets.
func TestControlRoomStartsFromTheDefaultLayout(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	res, page := s.get("/admin/control-room")
	if res.StatusCode != 200 || strings.Contains(page, "<p>We encountered an error rendering") {
		t.Fatalf("the control room failed to render: %d", res.StatusCode)
	}
	for _, want := range []string{"Packing benches", "Needs attention", "Low stock", "Latest activity"} {
		if !strings.Contains(page, want) {
			t.Fatalf("the default layout is missing %q", want)
		}
	}
}

// On the native server the System logs page streams the server's own log
// files; store events and requests are written as logfmt lines.
func TestSystemLogsStreamTheServerLogs(t *testing.T) {
	dir := t.TempDir()
	if err := applog.Open(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(applog.Close)
	database.OnActivity = func(a database.Activity) {
		applog.Write(applog.StoreFile, "INFO", a.Message, "actor", a.Actor, "area", a.Kind)
	}
	t.Cleanup(func() { database.OnActivity = nil })

	s := signIn(t, database.DemoEmail)
	database.LogActivity(t.Context(), "Test", "team", `Wrote "quoted" text`, "")
	res, page := s.get("/admin/logs")
	if res.StatusCode != 200 || !strings.Contains(page, "/admin/logs/stream") {
		t.Fatalf("the logs page did not render its viewer: %d", res.StatusCode)
	}
	store, _ := os.ReadFile(filepath.Join(dir, applog.StoreFile))
	if !strings.Contains(string(store), `level=INFO msg="Wrote \"quoted\" text" actor=Test area=team`) {
		t.Fatalf("the store log is missing the entry: %s", store)
	}
	requests, _ := os.ReadFile(filepath.Join(dir, applog.HTTPFile))
	if !strings.Contains(string(requests), `msg="GET /admin/logs" status=200`) {
		t.Fatalf("the request log is missing the page view: %s", requests)
	}
}

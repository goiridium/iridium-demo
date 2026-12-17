//go:build !(js && wasm)

package main

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/pages/fleet/provision/inventory"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium/core/notification"
)

var modalRoute = regexp.MustCompile(`hx-get="([^"]*/modal/form[^"]*)"`)

// Every page of the Fleet monitor renders, and so does every modal form it
// links to.
func TestFleetPagesAndModalsRender(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	pages := map[string][]string{
		"/ops/overview": {"Fleet overview", "Mean of hosts up", "Rack A1", "Hottest package", "/ops/overview/lm/settings"},
		"/ops/hosts":    {"web-01", "gpu-03", "Running hot", "Inject fault"},
		"/ops/hosts/2":  {"web-02", "Fan curve", "PREDICTION", "Sensors · live", "Last three minutes"},
		"/ops/sensors":  {"CPU package", "Inlet air", "Past a threshold"},
		"/ops/alerts":   {"Firing ·", "Resolved · last hour", "Acknowledged"},
		"/ops/rules":    {"CPU package critical", "Fan stalled", "New rule"},
	}
	for route, wants := range pages {
		res, page := s.get(route)
		if res.StatusCode != 200 {
			t.Fatalf("GET %s = %d", route, res.StatusCode)
		}
		for _, want := range wants {
			if !strings.Contains(page, want) {
				t.Errorf("%s does not show %q", route, want)
			}
		}
		for _, link := range []string{
			`href="https://github.com/goiridium/iridium"`, `data-sidebar-priority-label="Star on GitHub"`,
			`href="https://goiridium.dev"`, `data-sidebar-priority-label="Back to goiridium.dev"`,
		} {
			if !strings.Contains(page, link) {
				t.Errorf("%s: the sidebar does not have %s", route, link)
			}
		}
		if !strings.Contains(page, "header-actions/switch-demo/modal/form") {
			t.Errorf("%s has no demo switcher", route)
		}
		for _, m := range modalRoute.FindAllStringSubmatch(page, -1) {
			modal := htmlUnescape(m[1])
			if res, body := s.get(modal); res.StatusCode != 200 || !strings.Contains(body, "<form") {
				t.Errorf("modal %s from %s = %d", modal, route, res.StatusCode)
			}
		}
	}
	if res, _ := s.get("/admin/demo/source/fleet-rules"); res.StatusCode != 200 {
		t.Errorf("the rules page has no source: %d", res.StatusCode)
	}
}

// Each panel's switcher offers the other panel first and opens it as a full
// page.
func TestDemoSwitcherMovesBetweenPanels(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	for _, c := range []struct{ from, to string }{{"admin", "ops"}, {"ops/overview", "admin"}} {
		_, page := s.get("/" + c.from)
		m := regexp.MustCompile(`hx-get="([^"]*switch-demo/modal/form[^"]*)"`).FindStringSubmatch(page)
		if len(m) != 2 {
			t.Fatalf("/%s has no demo switcher", c.from)
		}
		_, form := s.get(htmlUnescape(m[1]))
		if !strings.Contains(form, "Northwind Store") || !strings.Contains(form, "Fleet monitor") || !strings.Contains(form, "(you are here)") {
			t.Fatalf("the switcher in /%s does not list both demos", c.from)
		}
		var admin database.User
		database.DB.Where("email = ?", database.DemoEmail).First(&admin)
		if err := notification.New("Something to clear").Persist(s.app.Context(t.Context()), &admin); err != nil {
			t.Fatal(err)
		}
		action, values := browserForm(t, form)
		values.Set(fieldName(t, values, "Panel"), c.to)
		res, body := s.post(action, values)
		if res.StatusCode != 200 || !strings.Contains(res.Header.Get("HX-Redirect")+res.Header.Get("HX-Location"), "/"+c.to) {
			t.Fatalf("switching from /%s did not open /%s: %d %v %s", c.from, c.to, res.StatusCode, res.Header, body)
		}
		if n, _ := notification.CentreFrom(s.app.Context(t.Context())).Count(t.Context(), admin.GetID()); n != 0 {
			t.Fatalf("switching from /%s left %d notifications", c.from, n)
		}
	}
}

// The overview is a layout manager page with its settings on and Zen off,
// and the panel's root opens it.
func TestFleetOverviewIsALayout(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	if res, _ := s.get("/"); res.StatusCode != 303 || res.Header.Get("Location") != "/admin" {
		t.Fatalf("/ = %d %q; the demo should open on the Northwind Store", res.StatusCode, res.Header.Get("Location"))
	}
	for _, root := range []string{"/ops", "/ops/"} {
		if res, _ := s.get(root); res.StatusCode != 303 || res.Header.Get("Location") != "/ops/overview" {
			t.Fatalf("%s = %d %q", root, res.StatusCode, res.Header.Get("Location"))
		}
	}
	_, page := s.get("/ops/overview")
	if !strings.Contains(page, "<title>Fleet overview | Iridium demo</title>") {
		t.Error("the tab title should name the page and the demo, not the store")
	}
	// The overview polls twice a second; the loading bar would never go out.
	if !strings.Contains(page, `data-iridium-loading-bar="off"`) {
		t.Error("the demo should hide Iridium's loading bar")
	}
	if !strings.Contains(page, "/ops/overview/lm/settings") {
		t.Error("the overview has no layout settings")
	}
	if !strings.Contains(page, "/ops/overview/lm/pages/add") {
		t.Error("users cannot add pages to the overview")
	}
	if strings.Contains(strings.ToLower(page), "zen") {
		t.Error("the overview offers Zen mode")
	}
	for _, label := range []string{"Fleet figures", "Rack status", "Open alerts (live table)", "CPU and temperature chart"} {
		if !strings.Contains(page, label) {
			t.Errorf("the block gallery does not offer %q", label)
		}
	}
	// Each block on the page renders through the layout manager's preview.
	for _, kind := range []string{"kpis", "gauges", "racks", "open-alerts", "events", "hottest", "tracker", "chart"} {
		if res, body := s.get("/ops/overview/lm/preview?type=" + kind); res.StatusCode != 200 || len(body) < 100 {
			t.Errorf("the %s block = %d", kind, res.StatusCode)
		}
	}
}

// Signed-out visitors are sent to the Fleet monitor's own login page, asked to
// return to the page they wanted once they sign in.
func TestFleetRequiresSignIn(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	s.client.Jar = nil
	res, _ := s.get("/ops/hosts")
	if res.StatusCode != 303 || res.Header.Get("Location") != "/ops/login?return=%2Fops%2Fhosts" {
		t.Fatalf("signed out /ops/hosts = %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	if res, page := s.get("/ops/login"); res.StatusCode != 200 || !strings.Contains(page, "Fleet monitor demo") {
		t.Fatalf("the Fleet monitor login page = %d", res.StatusCode)
	}
}

// The rule form's preview follows the draft, and saving the rule changes what
// the sampler checks.
func TestFleetRuleFormPreviewsAndSaves(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	_, page := s.get("/ops/rules")
	create := ""
	for _, m := range modalRoute.FindAllStringSubmatch(page, -1) {
		if strings.Contains(m[1], "create") {
			create = htmlUnescape(m[1])
		}
	}
	if create == "" {
		t.Fatal("the New rule button did not render")
	}
	_, form := s.get(create)
	if !strings.Contains(form, "PREVIEW") || !strings.Contains(form, "hosts") {
		t.Fatal("the rule form has no preview")
	}
	action, values := browserForm(t, form)
	setField(t, values, "Name", "Anything warm")
	setField(t, values, "Threshold", "35")
	setField(t, values, "For", "0")
	values.Set(fieldName(t, values, "Metric"), "temp")
	values.Set(fieldName(t, values, "Comparator"), ">")
	values.Set(fieldName(t, values, "Severity"), "info")
	values.Set(fieldName(t, values, "Enabled"), "true")
	res, body := s.post(action, values)
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("HX-Trigger"), "refresh-table") {
		t.Fatalf("creating a rule failed: %d %s", res.StatusCode, regexp.MustCompile(`ir-field-error[^>]*>[^<]*`).FindAllString(body, -1))
	}
	telemetry.Default.Mu.RLock()
	i := slices.IndexFunc(telemetry.Default.Rules, func(r telemetry.Rule) bool { return r.Name == "Anything warm" })
	var rule telemetry.Rule
	if i >= 0 {
		rule = telemetry.Default.Rules[i]
	}
	telemetry.Default.Mu.RUnlock()
	if i < 0 || rule.Threshold != 35 || rule.Metric != "temp" || rule.CreatedBy == "" {
		t.Fatalf("the rule was not saved as entered: %+v", rule)
	}
	t.Cleanup(func() {
		telemetry.Default.Mu.Lock()
		telemetry.Default.Rules = slices.DeleteFunc(telemetry.Default.Rules, func(r telemetry.Rule) bool { return r.ID == rule.ID })
		telemetry.Default.Mu.Unlock()
	})

	// Every running host is warmer than 35 °C, so the next sample fires it.
	telemetry.Default.Step(t.Context(), telemetry.Default.Now().Add(telemetry.Interval))
	fired := 0
	for _, a := range telemetry.Default.AlertsSnapshot() {
		if a.RuleID == rule.ID && a.Open() {
			fired++
		}
	}
	if fired == 0 {
		t.Fatalf("the new rule raised no alerts: %+v", rule)
	}
}

// Injecting a fault from the hosts page raises alerts, and the alerts page's
// acknowledge form records who is on it.
func TestFleetFaultRaisesAlertsToAcknowledge(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	telemetry.Default.ClearFaults(t.Context(), "test")
	_, page := s.get("/ops/hosts")
	// Readings arrive twice a second, so the live dot stays still.
	if !strings.Contains(page, "hideLivePulse") {
		t.Error("the Hosts table should turn off its live pulse")
	}
	inject := ""
	for _, m := range modalRoute.FindAllStringSubmatch(page, -1) {
		if strings.Contains(m[1], "inject") {
			inject = htmlUnescape(m[1])
		}
	}
	if inject == "" {
		t.Fatal("the Inject fault button did not render")
	}
	_, form := s.get(inject)
	action, values := browserForm(t, form)
	values.Set(fieldName(t, values, "HostID"), "5")
	values.Set(fieldName(t, values, "Kind"), "fan")
	if res, body := s.post(action, values); res.StatusCode != 200 {
		t.Fatalf("injecting a fault failed: %d %s", res.StatusCode, body)
	}
	if h, _ := telemetry.Default.Host(5); h.Fault != "Fan failure" {
		t.Fatalf("api-02 has no fan failure: %+v", h)
	}
	now := telemetry.Default.Now()
	for i := range 40 {
		telemetry.Default.Step(t.Context(), now.Add(time.Duration(i+1)*telemetry.Interval))
	}
	var stalled telemetry.Alert
	for _, a := range telemetry.Default.AlertsSnapshot() {
		if a.HostID == 5 && a.Rule == "Fan stalled" && a.Status == telemetry.Firing {
			stalled = a
			break
		}
	}
	if stalled.ID == 0 {
		t.Fatal("a stopped fan raised no Fan stalled alert")
	}
	if h, _ := telemetry.Default.Host(5); h.Status != telemetry.Critical || h.Temp < 85 {
		t.Fatalf("api-02 did not overheat: %s at %.1f °C", h.Status, h.Temp)
	}

	_, form = s.get("/ops/alerts/actions/table/actions/" + stringID(stalled.ID) + "/acknowledge/modal/form")
	action, values = browserForm(t, form)
	setField(t, values, "Note", "Swapping the fan module")
	if res, body := s.post(action, values); res.StatusCode != 200 {
		t.Fatalf("acknowledging failed: %d %s", res.StatusCode, body)
	}
	for _, a := range telemetry.Default.AlertsSnapshot() {
		if a.ID == stalled.ID && (a.Status != telemetry.Acknowledged || a.Note != "Swapping the fan module" || a.AckedBy == "") {
			t.Fatalf("the alert was not acknowledged: %+v", a)
		}
	}

	// A reboot clears the fault, and the alerts resolve as the host cools.
	telemetry.Default.Reboot(t.Context(), 5, "test")
	now = telemetry.Default.Now()
	for i := range 60 {
		telemetry.Default.Step(t.Context(), now.Add(time.Duration(i+1)*telemetry.Interval))
	}
	for _, a := range telemetry.Default.AlertsSnapshot() {
		if a.ID == stalled.ID && a.Open() {
			t.Fatalf("the fan alert is still open after a reboot: %+v", a)
		}
	}
}

// The power and cooling form saves only its settings.
func TestFleetCoolingFormSavesSettings(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	_, form := s.get("/ops/hosts/actions/table/actions/3/cooling/modal/form")
	if !strings.Contains(form, "PREDICTION") {
		t.Fatal("the cooling form has no prediction")
	}
	action, values := browserForm(t, form)
	setField(t, values, "FanFloor", "60")
	setField(t, values, "PowerCap", "200")
	values.Set(fieldName(t, values, "FanProfile"), "performance")
	if res, body := s.post(action, values); res.StatusCode != 200 {
		t.Fatalf("saving the cooling form failed: %d %s", res.StatusCode, body)
	}
	h, _ := telemetry.Default.Host(3)
	if h.FanFloor != 60 || h.PowerCap != 200 || h.FanProfile != "performance" || h.Name != "web-03" {
		t.Fatalf("the settings were not applied: %+v", h)
	}
}

// fieldName finds a field's posted name, which may carry a path prefix. Radio
// and select fields are not inputs browserForm reads, so it adds the name.
func fieldName(t *testing.T, values url.Values, field string) string {
	t.Helper()
	for name := range values {
		if name == field || strings.HasSuffix(name, "/"+field) {
			return name
		}
	}
	for name := range values {
		if i := strings.LastIndex(name, "/"); i >= 0 {
			return name[:i+1] + field
		}
	}
	return field
}

// Every Fleet table has the store's table settings, and hiding a tab or a
// column changes the table for that user.
func TestFleetTableSettings(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	settings := regexp.MustCompile(`hx-get="([^"]*table-settings[^"]*)"`)
	for _, route := range []string{"/ops/hosts", "/ops/sensors", "/ops/alerts", "/ops/rules"} {
		if _, page := s.get(route); !settings.MatchString(page) {
			t.Errorf("%s has no table settings button", route)
		}
	}

	_, page := s.get("/ops/hosts")
	if !strings.Contains(page, `data-col-key="Rack"`) || !strings.Contains(page, ">Maintenance<") {
		t.Fatal("the hosts table did not start with its defaults")
	}
	save := func(tabs ...string) {
		t.Helper()
		_, page := s.get("/ops/hosts")
		_, form := s.get(htmlUnescape(settings.FindStringSubmatch(page)[1]))
		if !strings.Contains(form, "Hide tabs") || strings.Contains(form, "Right-click menu") {
			t.Fatal("the hosts settings should offer tabs and no row menu options")
		}
		action, values := browserForm(t, form)
		values["HiddenTabs"] = tabs
		values["HiddenColumns"] = []string{"Rack"}
		values.Set("Density", "compact")
		if res, body := s.post(action, values); res.StatusCode != 200 || res.Header.Get("HX-Redirect") == "" {
			t.Fatalf("saving the hosts settings failed: %d %s", res.StatusCode, body)
		}
	}
	save(telemetry.Maintenance)
	_, page = s.get("/ops/hosts")
	if strings.Contains(page, `data-col-key="Rack"`) || strings.Contains(page, ">Maintenance<") || !strings.Contains(page, ">Critical<") {
		t.Fatal("the saved settings did not hide the Rack column and the Maintenance tab")
	}
	save(telemetry.Critical, telemetry.Warning, telemetry.Healthy, telemetry.Maintenance)
	if _, page = s.get("/ops/hosts"); strings.Contains(page, ">Critical<") || strings.Contains(page, ">Healthy<") {
		t.Fatal("hiding every tab should remove the tab bar")
	}
}

// The import page loads the sample inventory without an upload, checks each
// host against the fleet, and adds the hosts that pass to the live fleet.
func TestFleetImport(t *testing.T) {
	s := signIn(t, database.DemoEmail)
	var admin database.User
	database.DB.Where("email = ?", database.DemoEmail).First(&admin)
	inventory.Clear(admin.ID)
	t.Cleanup(func() { telemetry.Default.RemoveImported(context.Background(), "test") })
	before := len(telemetry.Default.Snapshot())

	_, page := s.get("/ops/import")
	for _, want := range []string{"Load sample", "/ops/import/sample.csv", "Defaults for new hosts", "No inventory yet", "table-settings"} {
		if !strings.Contains(page, want) {
			t.Fatalf("the import page is missing %q", want)
		}
	}
	res, _ := s.post("/ops/import/header-actions/load-sample", url.Values{})
	if res.StatusCode != http.StatusOK || !strings.Contains(res.Header.Get("HX-Trigger"), inventory.Changed) {
		t.Fatalf("loading the sample = %d %q", res.StatusCode, res.Header.Get("HX-Trigger"))
	}
	if _, summary := s.get("/ops/import/summary"); !strings.Contains(summary, "3 of 9 hosts need fixing") {
		t.Fatalf("the summary did not count the sample: %s", summary)
	}
	_, page = s.get("/ops/import")
	for _, want := range []string{"stor-03", "Another host already has this name", "Address must be in the server room", "Unknown role"} {
		if !strings.Contains(page, want) {
			t.Fatalf("the inventory table is missing %q", want)
		}
	}

	// Fixing an address in the table makes the host ready.
	d := inventory.For(admin.ID)
	d.Mu.Lock()
	d.Lines[7].Address = "10.20.2.47"
	d.Mu.Unlock()
	inventory.Recheck(admin.ID)
	if _, lines := inventory.Lines(admin.ID); lines[7].Status != inventory.Ready {
		t.Fatalf("the fixed host was not rechecked: %+v", lines[7])
	}

	action, values := browserForm(t, page)
	values.Set(fieldName(t, values, "Maintenance"), "true")
	res, body := s.post(action, values)
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("HX-Trigger"), "Some hosts will be skipped") {
		t.Fatalf("adding with skipped hosts did not ask for confirmation: %d %s", res.StatusCode, body)
	}
	values.Set("_iridium_confirmation", "confirmed")
	if res, body = s.post(action, values); res.StatusCode != 200 {
		t.Fatalf("the import failed: %d %s", res.StatusCode, body)
	}
	hosts := telemetry.Default.Snapshot()
	if len(hosts) != before+7 {
		t.Fatalf("the fleet has %d hosts, want %d", len(hosts), before+7)
	}
	last := hosts[len(hosts)-1]
	if !last.Imported || last.Name != "stor-03" || last.Status != telemetry.Maintenance {
		t.Fatalf("the imported host is wrong: %+v", last)
	}
	if _, lines := inventory.Lines(admin.ID); len(lines) != 0 {
		t.Fatal("the inventory was not cleared after the import")
	}
	if n := telemetry.Default.RemoveImported(t.Context(), "test"); n != 7 || len(telemetry.Default.Snapshot()) != before {
		t.Fatalf("removing the imported hosts removed %d", n)
	}
}

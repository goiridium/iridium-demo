package panels

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewShowcase() pages.IPanelPage {
	return pages.NewCustomPanelPage("Explore Iridium", "showcase").
		Title("Explore Iridium").
		Description("Working examples of Iridium features, each with a link to the page and its Go source.").
		NavGroup("Showcase").
		NavOrder(10).
		NavIcon(icons.CodeXml).
		HeaderComponents(preview.Button("showcase")).
		Content(showcaseGuide()).
		ContentSize(enum.PageSize12Xl)
}

func showcaseGuide() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, `<section class="demo-showcase" aria-labelledby="demo-tour-title"><div class="demo-tour-intro"><p class="demo-eyebrow">BUILT WITH IRIDIUM</p><h2 id="demo-tour-title">Try the store</h2><p>Release an order to the floor, receive a delivery or edit a product. Forms validate and changes are saved. New orders arrive and ship on their own while you work. Every page has a <strong>View code</strong> button that shows its Go source.</p><div class="demo-tour-steps"><span><b>1</b> Mark an order processing</span><span aria-hidden="true">→</span><span><b>2</b> Watch a bench pack it</span><span aria-hidden="true">→</span><span><b>3</b> Get told when it ships</span></div><a class="demo-link-primary" href="/admin/orders?filter[status]=pending">Open the order queue <span aria-hidden="true">→</span></a></div><div class="demo-feature-grid">`); err != nil {
			return err
		}
		cards := []struct{ number, title, text, tags, href, link, source string }{
			{"", "Overview dashboard", "The overview is built from the iridium-widget-gallery plugin: KPI tiles with sparklines, a status board of the packing benches, gauges, a pipeline bar, stock meters, a carrier tracker, a heatmap and a checklist that ticks itself off. They poll, and their buttons run Go callbacks.", "Widget gallery plugin · Polling · Widget actions", "/admin", "Open the overview", "dashboard"},
			{"", "Record pages", "View pages are forms of display fields: money, coloured badges, swatches, pictures, related records and line items, laid out in cards. A stepper from the widget gallery shows how far each order has got.", "Display fields · Dotted relations · Display repeaters · Stepper", "/admin/orders/1/view", "Open an order", "orders-view"},
			{"", "Key-value fields", "Give a product its specifications or a supplier its trading terms: rows you add, remove and drag into order, saved as JSON in one column and shown on the record page as a table.", "Key-value field · Reordering · Display key-value", "/admin/products/1/edit", "Edit specifications", "products-edit"},
			{"", "Live fulfilment floor", "Six benches pick, pack and ship orders in processing. Release an order or expedite a bench. Open the order list in a second tab to see its statuses update without a reload.", "Live tables · SSE · Background work · Notifications", "/admin/floor", "Watch the floor", "floor"},
			{"", "Receiving stock", "Download a sample delivery note and upload it. Every line is checked before anything changes; the preview table explains what will be skipped and why.", "File uploads · Preview table · Live summary · Confirmation", "/admin/receive", "Receive a delivery", "receiving"},
			{"", "Activity log by day", "The activity log loads a single day. The date picker is a table filter whose value chooses what the driver loads, and today's entries arrive live.", "Date filter · DriverFn · Slice driver · Live", "/admin/activity", "Read the log", "activity"},
			{"", "Live validation", "Edit a product: the SKU is validated as you type, the margin panel follows price, cost and discount, and saving below cost asks first.", "Live validation · Live hints · Custom fields · Confirmation", "/admin/products/1/edit", "Edit a product", "products-edit"},
			{"", "Many-to-many relationships", "A supplier links to many products and each product to many suppliers. Link and unlink from the supplier page; its deliveries sit alongside.", "Many-to-many · Has-many · Relation tables · Modal forms", "/admin/suppliers/1/view", "Open a supplier", "suppliers-view"},
			{"", "Order wizard", "A three-step wizard with repeatable, reorderable line items. Choose a product to fill its price, set quantities, and review the total before placing it.", "Wizard · Repeaters · Live fields · Calculated totals", "/admin/orders/create", "Create an order", "orders-create"},
			{"", "Product table", "Search and sort products, pin a low-stock filter, resize or hide columns, change a status inline, and quick-edit a record in a modal.", "Search & filters · Inline editing · Modals · Bulk actions", "/admin/products", "Browse products", "products-list"},
			{"", "Nested navigation", "Warehouse, then a hall, then an aisle. Every aisle link opens one record page chosen by its route; edit the layout, step between aisles, and close one to watch its bins move.", "Nested nav groups · Route parameters · Slice drivers", "/admin/warehouse/halls/1/aisles/1", "Walk the warehouse", "warehouse"},
			{"", "Per-user table settings", "Open the order table's settings: density, infinite scrolling, live updates, row colours, columns, sorting and the row menu, saved to your account.", "Per-user settings · Infinite scroll · Row menus", "/admin/orders", "Tune the order table", "orders-list"},
			{"", "Control room", "A multiview from the iridium_layout_manager plugin: live tables, stats and charts you add, drag, resize and spread over several pages.", "Layout manager plugin · Live widgets", "/admin/control-room", "Open the control room", "control-room"},
			{"", "Related records", "Open a customer to see their orders, or an order to manage its shipments on nested pages that can't reach another order's records.", "Related tables · Nested pages · Scoped drivers", "/admin/customers/1/view", "Open a customer", "customers-view"},
		}
		// Cards are numbered in the order they appear.
		for i, card := range cards {
			card.number = fmt.Sprintf("%02d", i+1)
			if _, err := fmt.Fprintf(w, `<article class="demo-feature-card"><span class="demo-feature-number">%s</span><h3>%s</h3><p>%s</p><span class="demo-feature-tags">%s</span><div class="demo-feature-actions"><a href="%s">%s <span aria-hidden="true">→</span></a>`, card.number, templ.EscapeString(card.title), templ.EscapeString(card.text), templ.EscapeString(card.tags), templ.EscapeString(card.href), templ.EscapeString(card.link)); err != nil {
				return err
			}
			if err := preview.Button(card.source).Render(ctx, w); err != nil {
				return err
			}
			if _, err := io.WriteString(w, `</div></article>`); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(w, `</div><div class="demo-personalise"><div><p class="demo-eyebrow">THEMES</p><h3>Colour themes</h3><p>Five palettes, each with light and dark modes. Pick one here or under <strong>Appearance</strong> in the account menu. The choice is saved in this browser.</p></div><div class="demo-theme-options" role="group" aria-label="Colour palette">`); err != nil {
			return err
		}
		for _, theme := range Themes {
			pressed := fmt.Sprintf("$store.theme.current === '%s'", theme.Key)
			if theme.Key == "default" {
				pressed = "!$store.theme.current"
			}
			if _, err := fmt.Fprintf(w, `<button class="demo-theme-btn" type="button" @click="$store.theme.set('%s')" :aria-pressed="%s"><span class="demo-palette" style="background:%s"></span>%s</button>`, theme.Key, pressed, theme.Swatch, templ.EscapeString(theme.Label)); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(w, `</div></div><div class="demo-role-note"><h3>Try a different role</h3><p>The prefilled account is an administrator. Sign out and use <strong>maria@northwind.dev</strong> with password <strong>iridium-demo</strong> to explore as staff. Staff can manage store records; account management and destructive actions require an administrator.</p><a href="/admin/team">Meet the team <span aria-hidden="true">→</span></a></div>`); err != nil {
			return err
		}
		if database.BrowserDemo {
			if _, err := io.WriteString(w, `<p class="demo-local-note">This copy of Northwind runs entirely in your browser. Records and uploads stay in this browser and reset when its service worker restarts. Uploads are limited to 5 MiB each.</p>`); err != nil {
				return err
			}
		}
		_, err := io.WriteString(w, `</section>`)
		return err
	})
}

package panels

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// The guide is custom content inside Iridium's native panel page.
func demoGuide() templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<section class="demo-guide" aria-labelledby="demo-guide-title">
<div class="demo-guide-heading"><div><h2 id="demo-guide-title">Explore the demo</h2><p>Real records, real forms, real actions. Open View code on any page to see the Go that builds it.</p></div><span class="demo-guide-label">Custom page content</span></div>
<div class="demo-guide-grid">
<a class="demo-guide-card" href="/admin/users"><span class="demo-guide-number">01</span><h3>People &amp; access</h3><p>Search people, filter by role, create an account and upload a profile picture. Edit a user without changing their password.</p><span class="demo-guide-link">Explore users &rarr;</span></a>
<a class="demo-guide-card" href="/admin/products"><span class="demo-guide-number">02</span><h3>Inventory</h3><p>Filter low stock, restock a product and calculate the value of selected items. Try the image upload and validation on a new product.</p><span class="demo-guide-link">Explore products &rarr;</span></a>
<a class="demo-guide-card" href="/admin/appointments"><span class="demo-guide-number">03</span><h3>Scheduling</h3><p>Filter appointment status, mark a meeting completed and watch the dashboard chart change. Try live fields and searchable owner selection.</p><span class="demo-guide-link">Explore appointments &rarr;</span></a>
</div><p class="demo-guide-footnote">Tables, forms, validation, confirmations, uploads, statistics, charts and toast notifications use Iridium's public APIs.</p></section>`)
		return err
	})
}

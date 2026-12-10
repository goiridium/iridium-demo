package panels

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// storeOverview is the welcome above the overview's dashboard. The live
// counts and shortcuts it used to carry are gallery widgets now.
func storeOverview() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<section class="demo-overview" aria-label="Store overview">
<div class="demo-welcome"><div><p class="demo-eyebrow">NORTHWIND · OPERATIONS</p><h2>Store overview</h2><p>Northwind is a sample online store. Manage the catalogue and customers, and move orders from pending to shipped.<br>Orders arrive and ship on their own while the demo runs.</p><div class="demo-welcome-links"><a class="demo-link-primary" href="/admin/orders">Open order queue <span aria-hidden="true">→</span></a><a class="demo-link-secondary" href="/admin/showcase">Explore Iridium <span aria-hidden="true">↗</span></a></div></div><div class="demo-welcome-art" aria-hidden="true"><span class="demo-art-orbit"></span><svg viewBox="0 0 180 180" fill="none"><path d="m90 27 61 34-61 35-61-35Z" fill="currentColor" opacity=".22"/><path d="m29 61 61 35v65l-61-35Z" fill="currentColor" opacity=".4"/><path d="m151 61-61 35v65l61-35Z" fill="currentColor" opacity=".7"/><path d="m61 44 61 35v27l-16 9V88L45 53Z" fill="currentColor"/><path d="m43 113 24 14" stroke="currentColor" stroke-width="4" stroke-linecap="round"/></svg><span class="demo-art-caption">THE NORTHWIND COLLECTION</span></div></div>
</section>`)
		return err
	})
}

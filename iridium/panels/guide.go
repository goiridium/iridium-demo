package panels

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-demo/database"
)

// The overview combines live store counts with shortcuts to the next task.
func storeOverview() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		var lowStock, pending, inTransit int64
		if err := database.DB.WithContext(ctx).Model(&database.Product{}).Where("stock < ? AND status = ?", 25, "active").Count(&lowStock).Error; err != nil {
			return err
		}
		if err := database.DB.WithContext(ctx).Model(&database.Order{}).Where("status = ?", "pending").Count(&pending).Error; err != nil {
			return err
		}
		if err := database.DB.WithContext(ctx).Model(&database.Order{}).Where("status = ?", "shipped").Count(&inTransit).Error; err != nil {
			return err
		}
		_, err := fmt.Fprintf(w, `<section class="demo-overview" aria-label="Store overview">
<div class="demo-welcome"><div><p class="demo-eyebrow">NORTHWIND · OPERATIONS</p><h2>Your store, at a glance.</h2><p>A little less admin. A little more getting things done.<br>Manage your catalogue, look after customers, and keep orders moving.</p><div class="demo-welcome-links"><a class="demo-link-primary" href="/admin/orders">Open order queue <span aria-hidden="true">→</span></a><a class="demo-link-secondary" href="/admin/showcase">Explore Iridium <span aria-hidden="true">↗</span></a></div></div><div class="demo-welcome-art" aria-hidden="true"><span class="demo-art-orbit"></span><svg viewBox="0 0 180 180" fill="none"><path d="m90 27 61 34-61 35-61-35Z" fill="currentColor" opacity=".22"/><path d="m29 61 61 35v65l-61-35Z" fill="currentColor" opacity=".4"/><path d="m151 61-61 35v65l61-35Z" fill="currentColor" opacity=".7"/><path d="m61 44 61 35v27l-16 9V88L45 53Z" fill="currentColor"/><path d="m43 113 24 14" stroke="currentColor" stroke-width="4" stroke-linecap="round"/></svg><span class="demo-art-caption">THE NORTHWIND COLLECTION</span></div></div>
<div class="demo-attention"><div class="demo-section-heading"><h3>Keep things moving</h3><span>Live from your store</span></div><div class="demo-attention-grid">
<a href="/admin/orders?filter[status]=pending"><span class="demo-attention-icon">↗</span><div><strong>%d orders to process</strong><span>Review the queue and advance a status.</span></div><span class="demo-attention-arrow" aria-hidden="true">→</span></a>
<a href="/admin/products?filter[low_stock]=true&amp;filter[status]=active"><span class="demo-attention-icon">↓</span><div><strong>%d products running low</strong><span>Restock from a row or use quick edit.</span></div><span class="demo-attention-arrow" aria-hidden="true">→</span></a>
<a href="/admin/orders?filter[status]=shipped"><span class="demo-attention-icon">✓</span><div><strong>%d orders on their way</strong><span>Open an order to manage its shipments.</span></div><span class="demo-attention-arrow" aria-hidden="true">→</span></a>
</div></div></section>`, pending, lowStock, inTransit)
		return err
	})
}

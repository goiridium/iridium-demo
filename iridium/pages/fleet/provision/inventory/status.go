package inventory

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/iridium/telemetry"
	"github.com/goiridium/iridium/core/context/ctxdriver"
)

// StatusURL is the import page's custom route that renders Status, so the
// status line can reload itself without reloading the table.
const StatusURL = "/ops/import/summary"

// Hosts counts hosts in words: "1 host", "3 hosts".
func Hosts(n int) string {
	if n == 1 {
		return "1 host"
	}
	return fmt.Sprintf("%d hosts", n)
}

// statusHook renders the status badges at the start of the inventory
// table's toolbar.
func statusHook(ctx *ctxdriver.Column) (templ.Component, error) {
	return Status(userID(ctx)), nil
}

// badgeColours match the Status column's badges.
var badgeColours = map[string]string{Ready: "#16a34a", Check: "#d97706", Skipped: "#dc2626", Left: "#64748b"}

// Status is a row of badges counting the inventory: ready, check, skipped,
// left out and the room left in the fleet. Its label sums it up for screen
// readers. It listens for the Changed event that the table's cells, the edit
// modal, an upload and Load sample send, and swaps itself for a fresh copy
// from StatusURL.
func Status(id uint) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, lines := Lines(id)
		room := telemetry.Default.Room()
		summary := "No inventory yet"
		var badges strings.Builder
		if len(lines) > 0 {
			ready, check, skipped, left := Counts(lines)
			switch {
			case ready+check == 0:
				summary = "No host can be added yet"
			case skipped > 0:
				summary = fmt.Sprintf("%d of %s need fixing", skipped, Hosts(len(lines)))
			default:
				summary = Hosts(ready+check) + " ready to add"
			}
			for _, b := range []struct {
				status, label string
				n             int
			}{{Ready, "Ready", ready}, {Check, "Check", check}, {Skipped, "Skipped", skipped}, {Left, "Left out", left}} {
				fmt.Fprintf(&badges, `<span class="demo-badge" style="--badge: %s" data-zero="%t">%s <b>%d</b></span>`, badgeColours[b.status], b.n == 0, b.label, b.n)
			}
		}
		fmt.Fprintf(&badges, `<span class="demo-badge demo-badge-plain">Room for <b>%d</b> more</span>`, room)
		_, err := fmt.Fprintf(w, `<div class="demo-badges" role="status" aria-label="%s" title="%s" hx-get="%s" hx-trigger="%s from:body" hx-target="this" hx-swap="outerHTML">%s</div>`,
			templ.EscapeString(summary), templ.EscapeString(summary), StatusURL, Changed, badges.String())
		return err
	})
}

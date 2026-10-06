package preview

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"
)

// Button opens the source drawer without submitting a surrounding form.
func Button(page string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := fmt.Fprintf(w, `<button type="button" class="ir-btn-outline demo-source-trigger" data-demo-source="%s" aria-haspopup="dialog"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><path d="m8 7-5 5 5 5m8-10 5 5-5 5m-3-13-2 16"/></svg>View code</button>`, templ.EscapeString(page))
		return err
	})
}

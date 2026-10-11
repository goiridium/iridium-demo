package widgets

import (
	"context"
	"fmt"
	"io"
	"regexp"

	"github.com/a-h/templ"
)

var hexColour = regexp.MustCompile(`^#[a-fA-F0-9]{6}$`)

// ColorDot renders a small round swatch for a colour value. Empty input
// renders nothing.
func ColorDot(color string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if !hexColour.MatchString(color) {
			_, err := io.WriteString(w, `<span class="demo-color-dot demo-color-dot-empty"></span>`)
			return err
		}
		_, err := fmt.Fprintf(w, `<span class="demo-color-dot" style="background:%s" aria-hidden="true"></span>`, templ.EscapeString(color))
		return err
	})
}

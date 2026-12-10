package panels

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/view/root"
)

// loginCopy is what a panel's sign-in page says about it. Both panels sign in
// to the same session, so signing in to one signs in to the other.
type loginCopy struct {
	panel, brand, eyebrow, title, subtitle, source string
}

// NewLoginPage is the store's sign-in page.
func NewLoginPage() page.IPage {
	return loginPage(loginCopy{
		panel:    "admin",
		brand:    "Northwind Store",
		eyebrow:  "AN IRIDIUM SHOWCASE",
		title:    "Northwind Store demo",
		subtitle: "A sample online store built with Iridium.",
		source:   "login",
	})
}

func loginPage(c loginCopy) page.IPage {
	// Password fields discard retained state, so this public default is a presentation attribute.
	login := example.GetLoginForm().
		Schema(
			example.FormInput("Email").
				HideRequired().
				Email().
				DefaultValue(database.DemoEmail),
			example.FormInput("Password").
				HideRequired().
				Password().
				Attributes(templ.Attributes{"value": database.DemoPassword}),
		)
	return pages.NewStandaloneFormPage("Login", "login", login).
		SkipAuth().
		SkipPanel().
		ViewFn(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			children := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				_, err := fmt.Fprintf(w, `<div data-login-container x-data="global_sse" data-sse-route="&quot;/%s/ir/sse&quot;"><div data-login-brand>%s</div><div data-login-card><div data-login-header><p class="demo-eyebrow">%s</p><h1 data-login-title>%s</h1><p data-login-subtitle>%s<br>Your demo credentials are already filled in.</p><div data-demo-credentials><div><span>Email</span> <strong>%s</strong></div><div><span>Password</span> <strong>%s</strong></div></div>`,
					c.panel, templ.EscapeString(c.brand), templ.EscapeString(c.eyebrow), templ.EscapeString(c.title), templ.EscapeString(c.subtitle), database.DemoEmail, database.DemoPassword)
				if err != nil {
					return err
				}
				if database.BrowserDemo {
					if _, err := io.WriteString(w, `<p data-demo-note>Everything runs in your browser. Your changes and uploads are local to this browser and reset when its service worker restarts. Each upload is limited to 5 MiB.</p>`); err != nil {
						return err
					}
				}
				if _, err := io.WriteString(w, `</div><div data-login-form>`); err != nil {
					return err
				}
				if err := f.Component().Render(ctx, w); err != nil {
					return err
				}
				if _, err := fmt.Fprintf(w, `<button class="ir-btn-primary" type="submit" form="%s">Sign in</button></div></div><div class="demo-login-source">`, templ.EscapeString(f.GetFEID())); err != nil {
					return err
				}
				if err := preview.Button(c.source).Render(ctx, w); err != nil {
					return err
				}
				_, err = io.WriteString(w, `</div></div>`)
				return err
			})
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				return root.Root().Render(templ.WithChildren(ctx, children), w)
			}), nil
		})
}

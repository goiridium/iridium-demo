package panels

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/panel"
)

// Theme is a palette the panel can switch to. Northwind is Iridium's built-in
// theme; the others are stylesheets registered with asset.CSS(...).Theme(key).
type Theme struct {
	Key, Label, Swatch, Description string
}

var Themes = []Theme{
	{"default", "Northwind", "#ea580c", "Iridium's built-in theme: warm amber."},
	{"ocean", "Ocean", "#0284c7", "Deep blue with cool neutrals."},
	{"forest", "Forest", "#16a34a", "Green on tinted surfaces, softer corners."},
	{"graphite", "Graphite", "#334155", "Monochrome and square-cornered."},
	{"rose", "Rose", "#db2777", "Berry pink with generous rounding."},
}

// Appearance is the theme picker's model.
type Appearance struct {
	Theme string
}

func init() {
	batch.RegisterUserType[Appearance]()
}

// appearanceAction opens the theme picker from the user menu. Saving sends the
// iridium:theme trigger, which Iridium's client applies and remembers.
func appearanceAction() *actions.MenuActionResolvable[*ctxpanel.PanelMenu, any] {
	options := make([]collections.Pair[string, string], 0, len(Themes))
	for _, t := range Themes {
		options = append(options, collections.Pair[string, string]{Key: t.Key, Value: t.Label + " · " + t.Description})
	}
	picker := form.New[Appearance](nil).
		Schema(
			fields.NewRadio[Appearance]("Theme").
				Label("Theme").
				Required().
				Description("Light and dark mode stay on the toolbar switch; each theme has both.").
				Options(options),
		).
		Action(func(ctx *ctxform.FormSubmit[Appearance]) error {
			model, err := ctx.FormModel()
			if err != nil {
				return err
			}
			for _, t := range Themes {
				if t.Key == model.Theme {
					ctx.Trigger("iridium:theme", map[string]string{"theme": t.Key})
					notification.New("Switched to " + t.Label).
						Success().
						Send(ctx)
					return nil
				}
			}
			return ctx.Halt("Choose one of the listed themes.")
		})
	return panel.NewMenuAction("appearance").
		Label("Appearance").
		Icon(icons.Palette).
		ModalTitle("Appearance").
		ModalDescription("Pick a palette. Your choice is saved in this browser.").
		ModalForm(picker).
		// On a phone the user menu sits in the sidebar, which covers the modal
		// unless it closes first. closeMobileSidebar does nothing on a desktop.
		Attributes(templ.Attributes{"x-on:click": "closeMobileSidebar()"})
}

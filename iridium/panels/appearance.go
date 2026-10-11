package panels

import (
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/panel"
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
func appearanceAction() *actions.MenuActionResolvable[*ctxPanel.PanelMenu, any] {
	options := make([]collections.Pair[string, string], 0, len(Themes))
	for _, t := range Themes {
		options = append(options, collections.Pair[string, string]{Key: t.Key, Value: t.Label + " · " + t.Description})
	}
	picker := form.NewForm[Appearance](nil).Schema(
		components.NewRadioResolvable[Appearance, string]("Theme").
			Label("Theme").Required().
			Description("Light and dark mode stay on the toolbar switch; each theme has both.").
			Options(options),
	).Action(func(ctx *ctxForm.FormSubmit[Appearance]) error {
		model, err := ctx.FormModel()
		if err != nil {
			return err
		}
		for _, t := range Themes {
			if t.Key == model.Theme {
				ctx.AppendHXTrigger("iridium:theme", map[string]string{"theme": t.Key})
				notification.New("Switched to " + t.Label).Success().Send(ctx)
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
		ModalForm(picker)
}

package panels

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/panel"
)

// demoPanel is one panel the switcher can open.
type demoPanel struct {
	path, name, about string
}

// demoPanels lists the app's panels in the order the switcher shows them.
var demoPanels = []demoPanel{
	{"admin", "Northwind Store", "An online store's back office: orders, products, customers and the packing floor."},
	{OpsPath, "Fleet monitor", "Sixteen simulated servers with live tables, alert rules and fault injection."},
}

// DemoChoice is the switcher form's model.
type DemoChoice struct {
	Panel string
}

// switchDemo is the header action that moves between the app's panels. Both
// panels add it, so each can reach the other. current is the panel it sits in.
func switchDemo(current string) *panel.HeaderAction {
	return panel.NewHeaderAction("switch-demo").
		Label("Switch demo").
		Icon(icons.ArrowLeftRight).
		Priority().
		ModalTitle("Switch demo").
		ModalDescription("Both demos run in this app and share your sign-in. Switching clears your notifications.").
		ModalSubmitLabel("Open").
		ModalForm(switchForm(current)).
		// On a phone the button sits in the sidebar, which covers the modal
		// unless it closes first. closeMobileSidebar does nothing on a desktop.
		Attributes(templ.Attributes{"x-on:click": "closeMobileSidebar()"})
}

func switchForm(current string) *form.FormDefinitionResolvable[DemoChoice] {
	options := make([]collections.Pair[string, string], 0, len(demoPanels))
	descriptions := map[string]string{}
	next := current
	for _, p := range demoPanels {
		name := p.name
		if p.path == current {
			name += " (you are here)"
		} else if next == current {
			next = p.path
		}
		options = append(options, collections.Option(p.path, name))
		descriptions[p.path] = p.about
	}
	return form.New[DemoChoice](nil).
		FillModel(func(*ctxform.FormSubmit[DemoChoice]) (*DemoChoice, error) {
			return &DemoChoice{Panel: next}, nil
		}).
		Schema(
			fields.NewRadio[DemoChoice]("Panel").
				Label("Demo").
				Required().
				Options(options).
				Descriptions(descriptions),
		).
		Action(func(ctx *ctxform.FormSubmit[DemoChoice]) error {
			choice, err := ctx.FormModel()
			if err != nil {
				return err
			}
			for _, p := range demoPanels {
				if p.path == choice.Panel {
					// Each demo starts with an empty inbox: the other demo's
					// notifications would make no sense in it.
					if iu, ok := ctx.User(); ok {
						if centre := notification.CentreFrom(ctx.Request.Context()); centre != nil {
							if err := centre.DeleteAll(ctx.Request.Context(), iu.GetID()); err != nil {
								return err
							}
						}
					}
					// Another panel has its own sidebar and scripts, so load it
					// as a full page.
					ctx.HardRedirectRaw("/" + p.path)
					return nil
				}
			}
			return ctx.Halt("Choose a demo.")
		})
}

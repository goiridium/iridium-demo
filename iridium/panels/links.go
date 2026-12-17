package panels

import (
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/panel"
)

// The links below have a tooltip and an empty label: the sidebar shows the tooltip as
// their text, and a phone's top bar, which has little room, shows only the icon.

// starRepo is the header action that opens Iridium's repository in a new tab.
func starRepo() *panel.HeaderAction {
	return panel.NewHeaderAction("star-repo").
		Label("").
		Tooltip("Star on GitHub").
		Ghost().
		Icon(icons.Star).
		Priority().
		URL("https://github.com/goiridium/iridium").
		OpenInNewTab()
}

// backToSite is the header action that leaves the demo for Iridium's site.
func backToSite() *panel.HeaderAction {
	return panel.NewHeaderAction("back-to-site").
		Label("").
		Tooltip("Back to goiridium.dev").
		Ghost().
		Icon(icons.ArrowLeft).
		Priority().
		URL("https://goiridium.dev")
}

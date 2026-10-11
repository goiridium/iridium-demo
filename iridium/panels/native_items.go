//go:build !(js && wasm)

package panels

import (
	"github.com/iridiumgo/iridium-demo/iridium/applog"
	"github.com/iridiumgo/iridium-demo/iridium/pages/logs"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

// nativeItems are pages only the native server offers: log files need a
// filesystem, which the browser build doesn't have.
func nativeItems() []IPanel.IPanelItem {
	if applog.Dir() == "" {
		return nil
	}
	return []IPanel.IPanelItem{logs.NewLogsPage()}
}

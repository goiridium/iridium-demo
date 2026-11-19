//go:build !(js && wasm)

package panels

import (
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/iridiumgo/iridium-demo/iridium/applog"
	"github.com/iridiumgo/iridium-demo/iridium/pages/logs"
)

// nativeItems are pages only the native server offers: log files need a
// filesystem, which the browser build doesn't have.
func nativeItems() []pages.IPanelItem {
	if applog.Dir() == "" {
		return nil
	}
	return []pages.IPanelItem{logs.NewLogsPage()}
}

//go:build js && wasm

package panels

import "github.com/iridiumgo/iridium/core/page/panel/IPanel"

// The browser build has no filesystem for log files, and leaving the log
// viewer out keeps the WASM download smaller.
func nativeItems() []IPanel.IPanelItem { return nil }

//go:build js && wasm

package panels

import "github.com/goiridium/iridium/core/page/pages"

// The browser build has no filesystem for log files, and leaving the log
// viewer out keeps the WASM download smaller.
func nativeItems() []pages.IPanelItem { return nil }

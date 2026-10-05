//go:build js && wasm

package uploads

import "github.com/iridiumgo/iridium/core/files"

var browserFiles = NewMemoryStore()

func Driver() files.FilePondDriver { return browserFiles }

//go:build js && wasm

package uploads

import "github.com/goiridium/iridium/core/files"

var browserFiles = NewMemoryStore()

func Driver() files.FilePondDriver { return browserFiles }

// ReadDraft returns a temporary upload owned by one form draft.
func ReadDraft(id, directory, owner string) ([]byte, string, error) {
	return browserFiles.ReadDraft(id, directory, owner)
}

// ReadSaved returns a saved upload's bytes.
func ReadSaved(id, directory string) ([]byte, string, error) {
	return browserFiles.ReadSaved(id, directory)
}

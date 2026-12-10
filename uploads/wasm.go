//go:build js && wasm

package uploads

import "github.com/goiridium/iridium/core/files"

var browserFiles = NewMemoryStore()

func Driver() files.FilePondDriver { return browserFiles }

// Hint is an upload field's description. File uploads don't work in the
// browser build, so it says so first.
func Hint(description string) string {
	const warning = "File uploads don't work in the browser (WebAssembly) demo. Run the native server to try them."
	if description == "" {
		return warning
	}
	return warning + " " + description
}

// ReadDraft returns a temporary upload owned by one form draft.
func ReadDraft(id, directory, owner string) ([]byte, string, error) {
	return browserFiles.ReadDraft(id, directory, owner)
}

// ReadSaved returns a saved upload's bytes.
func ReadSaved(id, directory string) ([]byte, string, error) {
	return browserFiles.ReadSaved(id, directory)
}

//go:build !(js && wasm)

package uploads

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/files"
)

func Driver() files.FilePondDriver {
	return files.NewLocalFileUploader(config.Config.RootFileTempStoragePath, config.Config.RootFileStoragePath, false)
}

// Hint is an upload field's description. The native server stores uploads,
// so it is the description as given; the browser build adds a warning.
func Hint(description string) string { return description }

// ReadDraft returns a temporary upload owned by one form draft, so a form can
// read a file before it is saved.
func ReadDraft(id, directory, owner string) ([]byte, string, error) {
	if !validDirectory(directory) || !validOwner(owner) {
		return nil, "", fs.ErrNotExist
	}
	return readLocal(id, filepath.Join(config.Config.RootFileTempStoragePath, directory, ".drafts", owner))
}

// ReadSaved returns a saved upload's bytes.
func ReadSaved(id, directory string) ([]byte, string, error) {
	if !validDirectory(directory) {
		return nil, "", fs.ErrNotExist
	}
	return readLocal(id, filepath.Join(config.Config.RootFileStoragePath, directory))
}

func readLocal(id, directory string) ([]byte, string, error) {
	uploader := files.NewLocalFileUploader(config.Config.RootFileTempStoragePath, config.Config.RootFileStoragePath, false)
	path, name, err := uploader.FindFileByUUID(id, directory)
	if err != nil {
		return nil, "", fs.ErrNotExist
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > MaxFileBytes {
		return nil, "", errors.New("files must be 5 MiB or smaller")
	}
	return data, strings.TrimPrefix(name, id+files.UUID_DELIMITER), nil
}

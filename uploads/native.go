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

// paths are where uploads are kept: the app's config's storage paths (Use),
// or Iridium's defaults until then.
var paths = config.New()

// Use keeps uploads where cfg, the app's config, says. Call it before the
// panels are built: their upload fields take Driver.
func Use(cfg *config.IridiumConfig) {
	paths = cfg
}

func Driver() files.FilePondDriver {
	return files.NewLocalFileUploader(paths.RootFileTempStoragePath, paths.RootFileStoragePath, false)
}

// ReadDraft returns a temporary upload owned by one form draft, so a form can
// read a file before it is saved.
func ReadDraft(id, directory, owner string) ([]byte, string, error) {
	if !validDirectory(directory) || !validOwner(owner) {
		return nil, "", fs.ErrNotExist
	}
	return readLocal(id, filepath.Join(paths.RootFileTempStoragePath, directory, ".drafts", owner))
}

// ReadSaved returns a saved upload's bytes.
func ReadSaved(id, directory string) ([]byte, string, error) {
	if !validDirectory(directory) {
		return nil, "", fs.ErrNotExist
	}
	return readLocal(id, filepath.Join(paths.RootFileStoragePath, directory))
}

func readLocal(id, directory string) ([]byte, string, error) {
	uploader := files.NewLocalFileUploader(paths.RootFileTempStoragePath, paths.RootFileStoragePath, false)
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

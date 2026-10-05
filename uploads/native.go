//go:build !(js && wasm)

package uploads

import (
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/files"
)

func Driver() files.FilePondDriver {
	return files.NewLocalFileUploader(config.Config.RootFileTempStoragePath, config.Config.RootFileStoragePath, false)
}

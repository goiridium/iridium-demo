//go:build js && wasm

package main

import (
	"encoding/base64"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/asset"
	"github.com/google/uuid"
)

var browserInstanceID = uuid.NewString()

func newConfig() *config.IridiumConfig {
	cfg := config.New()
	cfg.AppName = "Iridium demo"
	// The Fleet monitor polls twice a second, which would keep the loading bar
	// across the top of the page lit almost all the time.
	cfg.HideLoadingBar = true
	cfg.InternalLogLevel = config.LogLevelError
	// The app answers from the same machine as the browser, so inputs refresh
	// on every keystroke instead of waiting for the user to pause.
	cfg.InputDebounceMs = 0
	cfg.MultiPartFormSizeBytes = 6 << 20
	cfg.MaxMultiPartFormSizeBytes = 6 << 20
	// Public demo keys keep form checkpoints valid when the worker restarts.
	cfg.AppKey = base64.StdEncoding.EncodeToString([]byte("iridium-demo-browser-signing-key-public-00000000000000000000000000"))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString([]byte("iridium-demo-browser-encrypt-key"))
	secure := false
	cfg.CookieSecure = &secure
	asset.Register(asset.JSURL("browser-runtime", "/runtime/client.js?instance="+browserInstanceID))
	return cfg
}

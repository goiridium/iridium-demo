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
	cfg.AppName = "Northwind Store"
	cfg.InternalLogLevel = config.LogLevelError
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

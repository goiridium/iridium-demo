//go:build !(js && wasm)

package main

import (
	"crypto/rand"
	"encoding/base64"
	"os"

	"github.com/goiridium/iridium/config"
)

func newConfig() *config.IridiumConfig {
	cfg := config.New()
	cfg.AppName = "Iridium demo"
	// The Fleet monitor polls twice a second, which would keep the loading bar
	// across the top of the page lit almost all the time.
	cfg.HideLoadingBar = true
	cfg.AppEnv = config.EnvDevelopment
	cfg.AppPort = "8080"
	cfg.InternalLogLevel = config.LogLevelError
	// The app answers from the same machine as the browser, so inputs refresh
	// on every keystroke instead of waiting for the user to pause.
	cfg.InputDebounceMs = 0
	cfg.AppKey = nativeKey("IRIDIUM_APP_KEY", 64)
	cfg.AppEncryptionKey = nativeKey("IRIDIUM_APP_ENCRYPTION_KEY", 32)
	return cfg
}

// Local runs use fresh keys unless stable keys are supplied for restarts.
func nativeKey(name string, size int) string {
	if key := os.Getenv(name); key != "" {
		return key
	}
	key := make([]byte, size)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	return base64.StdEncoding.EncodeToString(key)
}

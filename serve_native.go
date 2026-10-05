//go:build !(js && wasm)

package main

import (
	"flag"
	"log"
	"net/http"
)

func serve(h http.Handler) {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()
	log.Printf("Iridium demo on http://%s/admin", *addr)
	log.Fatal(http.ListenAndServe(*addr, h))
}

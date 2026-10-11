// Package applog writes the native server's log files: store events and HTTP
// requests, one logfmt line each, which the System logs page streams live.
// The browser build has no filesystem and doesn't enable it.
package applog

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Files the log page offers.
const (
	StoreFile = "store.log"
	HTTPFile  = "http.log"
)

var (
	mu    sync.Mutex
	dir   string
	files = map[string]*os.File{}
)

// Dir is the log directory, or "" when logging is off.
func Dir() string {
	mu.Lock()
	defer mu.Unlock()
	return dir
}

// Open starts writing logs into a directory.
func Open(path string) error {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	for _, name := range []string{StoreFile, HTTPFile} {
		f, err := os.OpenFile(filepath.Join(path, name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		files[name] = f
	}
	dir = path
	return nil
}

// Write appends one logfmt line: time, level, msg, then key/value pairs.
func Write(file, level, msg string, kv ...any) {
	mu.Lock()
	defer mu.Unlock()
	f := files[file]
	if f == nil {
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "time=%s level=%s msg=%s", time.Now().Format(time.RFC3339), level, strconv.Quote(msg))
	for i := 0; i+1 < len(kv); i += 2 {
		fmt.Fprintf(&b, " %v=%s", kv[i], value(kv[i+1]))
	}
	b.WriteByte('\n')
	f.WriteString(b.String())
}

func value(v any) string {
	s := fmt.Sprint(v)
	if s == "" || strings.ContainsAny(s, " \"=") {
		return strconv.Quote(s)
	}
	return s
}

// Requests logs each request except static assets and long-lived streams.
func Requests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasPrefix(path, "/static/") || strings.HasPrefix(path, "/runtime/") || strings.HasSuffix(path, "/sse") || strings.HasSuffix(path, "/stream") {
			next.ServeHTTP(w, r)
			return
		}
		started := time.Now()
		rec := &status{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(rec, r)
		level := "INFO"
		switch {
		case rec.code >= 500:
			level = "ERROR"
		case rec.code >= 400:
			level = "WARN"
		case r.Header.Get("HX-Request") != "" && r.Method == http.MethodGet:
			level = "DEBUG"
		}
		Write(HTTPFile, level, r.Method+" "+path, "status", rec.code, "ms", time.Since(started).Milliseconds())
	})
}

type status struct {
	http.ResponseWriter
	code int
}

func (s *status) WriteHeader(code int) {
	s.code = code
	s.ResponseWriter.WriteHeader(code)
}

// Flush keeps streaming responses working through the wrapper.
func (s *status) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (s *status) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// Close stops logging and closes the files.
func Close() {
	mu.Lock()
	defer mu.Unlock()
	for name, f := range files {
		f.Close()
		delete(files, name)
	}
	dir = ""
}

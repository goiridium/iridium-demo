//go:build js && wasm

package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"sync"
	"syscall/js"
)

// serve exposes h to the service worker as
//
//	irHandle(method, url, headers, body) -> Promise<{status, headers, body}>
//
// body is a Uint8Array, or a ReadableStream once the handler flushes (SSE).
// Responses a service worker builds can't set cookies, so a jar stands in for
// the browser's.
func serve(h http.Handler) {
	jar, _ := cookiejar.New(nil)
	done := make(chan struct{})
	active := make(map[*jsWriter]context.CancelFunc)
	var requests sync.WaitGroup
	stopped := false
	stop := js.FuncOf(func(js.Value, []js.Value) any {
		if !stopped {
			stopped = true
			for _, cancel := range active {
				cancel()
			}
			close(done)
		}
		return nil
	})
	defer stop.Release()
	js.Global().Set("irStop", stop)
	js.Global().Set("irInstanceID", browserInstanceID)
	handle := js.FuncOf(func(_ js.Value, args []js.Value) any {
		method, rawURL, hdrs, body := args[0].String(), args[1].String(), args[2], args[3]
		var payload []byte
		if !body.IsNull() && !body.IsUndefined() {
			payload = make([]byte, body.Get("length").Int())
			js.CopyBytesToGo(payload, body)
		}
		executor := js.FuncOf(func(_ js.Value, p []js.Value) any {
			requests.Add(1)
			go func() {
				defer requests.Done()
				defer func() {
					if err := recover(); err != nil {
						p[1].Invoke(js.Global().Get("Error").New(fmt.Sprint(err)))
					}
				}()
				if stopped {
					p[1].Invoke(js.Global().Get("Error").New("Iridium is restarting"))
					return
				}
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				req := httptest.NewRequest(method, rawURL, bytes.NewReader(payload)).WithContext(ctx)
				for i := 0; i < hdrs.Length(); i++ {
					pair := hdrs.Index(i)
					req.Header.Add(pair.Index(0).String(), pair.Index(1).String())
				}
				req.Header.Del("Cookie")
				req.RequestURI = req.URL.RequestURI()
				u, _ := url.Parse(rawURL)
				for _, c := range jar.Cookies(u) {
					req.AddCookie(c)
				}
				w := &jsWriter{header: http.Header{}, resolve: p[0], cancel: cancel, jar: jar, url: u}
				active[w] = cancel
				defer delete(active, w)
				h.ServeHTTP(w, req)
				w.finish()
			}()
			return nil
		})
		promise := js.Global().Get("Promise").New(executor)
		executor.Release()
		return promise
	})
	defer handle.Release()
	js.Global().Set("irHandle", handle)
	<-done
	js.Global().Set("irHandle", js.Undefined())
	js.Global().Set("irStop", js.Undefined())
	js.Global().Set("irInstanceID", js.Undefined())
	requests.Wait()
}

// jsWriter buffers a response and hands it to JavaScript when the handler
// returns, or as a ReadableStream from the first Flush onwards.
type jsWriter struct {
	header   http.Header
	status   int
	buf      bytes.Buffer
	resolve  js.Value
	cancel   context.CancelFunc
	jar      *cookiejar.Jar
	url      *url.URL
	ctrl     js.Value
	streamed bool
	closed   bool
	cancelFn js.Func
}

func (w *jsWriter) Header() http.Header { return w.header }

func (w *jsWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
}

func (w *jsWriter) Write(b []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	w.buf.Write(b)
	if w.streamed {
		w.push()
	}
	return len(b), nil
}

func (w *jsWriter) Flush() {
	w.WriteHeader(http.StatusOK)
	if !w.streamed {
		w.streamed = true
		src := js.Global().Get("Object").New()
		start := js.FuncOf(func(_ js.Value, a []js.Value) any { w.ctrl = a[0]; return nil })
		src.Set("start", start)
		// the page dropped the response (navigated away, closed the stream)
		w.cancelFn = js.FuncOf(func(js.Value, []js.Value) any { w.closed = true; w.cancel(); return nil })
		src.Set("cancel", w.cancelFn)
		stream := js.Global().Get("ReadableStream").New(src)
		start.Release()
		w.resolve.Invoke(w.result(stream))
	}
	w.push()
}

func (w *jsWriter) push() {
	if !w.closed && w.buf.Len() > 0 {
		w.ctrl.Call("enqueue", toJS(w.buf.Bytes()))
	}
	w.buf.Reset()
}

func (w *jsWriter) finish() {
	if !w.streamed {
		w.WriteHeader(http.StatusOK)
		w.resolve.Invoke(w.result(toJS(w.buf.Bytes())))
		return
	}
	w.push()
	if !w.closed {
		w.closed = true
		w.ctrl.Call("close")
	}
	w.cancelFn.Release()
}

func (w *jsWriter) result(body js.Value) js.Value {
	w.jar.SetCookies(w.url, (&http.Response{Header: w.header}).Cookies())
	headers := js.Global().Get("Array").New()
	for k, vs := range w.header {
		if k == "Set-Cookie" {
			continue
		}
		for _, v := range vs {
			headers.Call("push", js.ValueOf([]any{k, v}))
		}
	}
	out := js.Global().Get("Object").New()
	out.Set("status", w.status)
	out.Set("headers", headers)
	out.Set("body", body)
	return out
}

func toJS(b []byte) js.Value {
	arr := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(arr, b)
	return arr
}

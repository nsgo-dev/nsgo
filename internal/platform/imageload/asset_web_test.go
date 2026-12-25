//go:build js && wasm

package imageload

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"syscall/js"
	"testing"
)

func installMockFetch(t *testing.T, handler func(url string, init js.Value) js.Value) {
	t.Helper()
	g := js.Global()
	origFetch := g.Get("fetch")
	fn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		var u string
		var init js.Value
		if len(args) > 0 {
			u = args[0].String()
		}
		if len(args) > 1 {
			init = args[1]
		}
		return handler(u, init)
	})
	g.Set("fetch", fn)
	t.Cleanup(func() {
		g.Set("fetch", origFetch)
		fn.Release()
	})
}

func makeJSHeaders(t *testing.T, hdrs map[string]string) js.Value {
	t.Helper()
	obj := js.Global().Get("Object").New()
	getFn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		key := args[0].String()
		if v, ok := hdrs[key]; ok {
			return v
		}
		return js.Null()
	})
	t.Cleanup(getFn.Release)
	obj.Set("get", getFn)
	return obj
}

func makeStreamResponse(t *testing.T, status int, hdrs map[string]string, chunks [][]byte, streamErr string) js.Value {
	t.Helper()
	g := js.Global()
	resp := g.Get("Object").New()
	resp.Set("status", status)
	resp.Set("ok", status >= 200 && status < 300)
	resp.Set("headers", makeJSHeaders(t, hdrs))

	idx := 0
	readFn := js.FuncOf(func(_ js.Value, _ []js.Value) any {
		if idx < len(chunks) {
			b := chunks[idx]
			idx++
			arr := g.Get("Uint8Array").New(len(b))
			js.CopyBytesToJS(arr, b)
			step := g.Get("Object").New()
			step.Set("done", false)
			step.Set("value", arr)
			return g.Get("Promise").Call("resolve", step)
		}
		if streamErr != "" {
			return g.Get("Promise").Call("reject", g.Get("Error").New(streamErr))
		}
		step := g.Get("Object").New()
		step.Set("done", true)
		return g.Get("Promise").Call("resolve", step)
	})
	releaseFn := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	cancelFn := js.FuncOf(func(js.Value, []js.Value) any { return g.Get("Promise").Call("resolve") })
	t.Cleanup(func() {
		readFn.Release()
		releaseFn.Release()
		cancelFn.Release()
	})

	reader := g.Get("Object").New()
	reader.Set("read", readFn)
	reader.Set("releaseLock", releaseFn)
	reader.Set("cancel", cancelFn)

	getReaderFn := js.FuncOf(func(js.Value, []js.Value) any { return reader })
	t.Cleanup(getReaderFn.Release)
	body := g.Get("Object").New()
	body.Set("getReader", getReaderFn)
	resp.Set("body", body)
	return resp
}

func TestFetchAssetProgressStreamingKnownTotal(t *testing.T) {
	chunks := [][]byte{[]byte("abcd"), []byte("efg"), []byte("hij")}
	installMockFetch(t, func(u string, _ js.Value) js.Value {
		resp := makeStreamResponse(t, 200, map[string]string{"content-length": "10"}, chunks, "")
		return js.Global().Get("Promise").Call("resolve", resp)
	})
	var got [][2]int64
	data, err := FetchAssetProgress(context.Background(), "https://example.test/app/", "models/a.glb", func(loaded, total int64) {
		got = append(got, [2]int64{loaded, total})
	})
	if err != nil || string(data) != "abcdefghij" {
		t.Fatalf("FetchAssetProgress = %q, %v", data, err)
	}
	want := [][2]int64{{4, 10}, {7, 10}, {10, 10}}
	if !slices.Equal(got, want) {
		t.Fatalf("progress = %v, want %v", got, want)
	}
}

func TestFetchAssetProgressStreamingUnknownTotal(t *testing.T) {
	chunks := [][]byte{[]byte("abcd"), []byte("efghij")}
	installMockFetch(t, func(u string, _ js.Value) js.Value {
		resp := makeStreamResponse(t, 200, nil, chunks, "")
		return js.Global().Get("Promise").Call("resolve", resp)
	})
	var got [][2]int64
	data, err := FetchAssetProgress(context.Background(), "https://example.test/app/", "models/a.glb", func(loaded, total int64) {
		got = append(got, [2]int64{loaded, total})
	})
	if err != nil || string(data) != "abcdefghij" {
		t.Fatalf("FetchAssetProgress = %q, %v", data, err)
	}
	want := [][2]int64{{4, 0}, {10, 0}, {10, 10}}
	if !slices.Equal(got, want) {
		t.Fatalf("progress = %v, want %v", got, want)
	}
}

func TestFetchAssetProgressCompressedIgnoresWireContentLength(t *testing.T) {
	chunks := [][]byte{[]byte("hello "), []byte("world!")}
	installMockFetch(t, func(u string, _ js.Value) js.Value {
		resp := makeStreamResponse(t, 200, map[string]string{
			"content-encoding": "gzip",
			"content-length":   "5",
		}, chunks, "")
		return js.Global().Get("Promise").Call("resolve", resp)
	})
	var got [][2]int64
	data, err := FetchAssetProgress(context.Background(), "https://example.test/app/", "data.bin", func(loaded, total int64) {
		got = append(got, [2]int64{loaded, total})
	})
	if err != nil || string(data) != "hello world!" {
		t.Fatalf("FetchAssetProgress = %q, %v", data, err)
	}
	want := [][2]int64{{6, 0}, {12, 0}, {12, 12}}
	if !slices.Equal(got, want) {
		t.Fatalf("progress = %v, want %v", got, want)
	}
}

func TestFetchAssetProgressEmptyAndArrayBufferFallback(t *testing.T) {
	t.Run("empty stream", func(t *testing.T) {
		installMockFetch(t, func(u string, _ js.Value) js.Value {
			resp := makeStreamResponse(t, 200, map[string]string{"content-length": "0"}, nil, "")
			return js.Global().Get("Promise").Call("resolve", resp)
		})
		var got [][2]int64
		data, err := FetchAssetProgress(context.Background(), "https://example.test/app/", "empty.bin", func(loaded, total int64) {
			got = append(got, [2]int64{loaded, total})
		})
		if err != nil || len(data) != 0 {
			t.Fatalf("empty = %q, %v", data, err)
		}
		if want := [][2]int64{{0, 0}}; !slices.Equal(got, want) {
			t.Fatalf("empty progress = %v, want %v", got, want)
		}
	})

	t.Run("body null falls back to arrayBuffer", func(t *testing.T) {
		g := js.Global()
		installMockFetch(t, func(u string, _ js.Value) js.Value {
			resp := g.Get("Object").New()
			resp.Set("status", 200)
			resp.Set("ok", true)
			resp.Set("body", js.Null())
			abFn := js.FuncOf(func(js.Value, []js.Value) any {
				arr := g.Get("Uint8Array").New(4)
				js.CopyBytesToJS(arr, []byte("test"))
				return g.Get("Promise").Call("resolve", arr.Get("buffer"))
			})
			t.Cleanup(abFn.Release)
			resp.Set("arrayBuffer", abFn)
			return g.Get("Promise").Call("resolve", resp)
		})
		var got [][2]int64
		data, err := FetchAssetProgress(context.Background(), "https://example.test/app/", "buf.bin", func(loaded, total int64) {
			got = append(got, [2]int64{loaded, total})
		})
		if err != nil || string(data) != "test" {
			t.Fatalf("fallback = %q, %v", data, err)
		}
		if want := [][2]int64{{4, 4}}; !slices.Equal(got, want) {
			t.Fatalf("fallback progress = %v, want %v", got, want)
		}
	})
}

func TestFetchAssetProgressErrors(t *testing.T) {
	t.Run("404 is ErrNotExist", func(t *testing.T) {
		installMockFetch(t, func(u string, _ js.Value) js.Value {
			resp := makeStreamResponse(t, 404, nil, nil, "")
			return js.Global().Get("Promise").Call("resolve", resp)
		})
		var called bool
		_, err := FetchAssetProgress(context.Background(), "https://example.test/app/", "missing.bin", func(int64, int64) {
			called = true
		})
		if !errors.Is(err, fs.ErrNotExist) || called {
			t.Fatalf("404 err=%v called=%v", err, called)
		}
	})

	t.Run("mid-stream error", func(t *testing.T) {
		installMockFetch(t, func(u string, _ js.Value) js.Value {
			resp := makeStreamResponse(t, 200, map[string]string{"content-length": "10"}, [][]byte{[]byte("abcd")}, "connection lost")
			return js.Global().Get("Promise").Call("resolve", resp)
		})
		var got [][2]int64
		_, err := FetchAssetProgress(context.Background(), "https://example.test/app/", "broken.bin", func(loaded, total int64) {
			got = append(got, [2]int64{loaded, total})
		})
		if err == nil {
			t.Fatal("expected stream error")
		}
		if want := [][2]int64{{4, 10}}; !slices.Equal(got, want) {
			t.Fatalf("mid-stream progress = %v, want %v", got, want)
		}
	})
}

func TestFetchAssetProgressCanceledMidStream(t *testing.T) {
	g := js.Global()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var canceled bool
	var aborted bool
	installMockFetch(t, func(_ string, init js.Value) js.Value {
		if sig := init.Get("signal"); sig.Type() == js.TypeObject {
			onAbort := js.FuncOf(func(js.Value, []js.Value) any {
				aborted = true
				return nil
			})
			t.Cleanup(onAbort.Release)
			sig.Call("addEventListener", "abort", onAbort)
		}
		resp := g.Get("Object").New()
		resp.Set("status", 200)
		resp.Set("ok", true)
		resp.Set("headers", makeJSHeaders(t, map[string]string{"content-length": "10"}))

		stepNum := 0
		readFn := js.FuncOf(func(js.Value, []js.Value) any {
			stepNum++
			if stepNum == 1 {
				arr := g.Get("Uint8Array").New(4)
				js.CopyBytesToJS(arr, []byte("abcd"))
				step := g.Get("Object").New()
				step.Set("done", false)
				step.Set("value", arr)
				return g.Get("Promise").Call("resolve", step)
			}
			// Never-resolving promise for second chunk; canceled via ctx.
			executor := js.FuncOf(func(js.Value, []js.Value) any { return nil })
			t.Cleanup(executor.Release)
			return g.Get("Promise").New(executor)
		})
		cancelFn := js.FuncOf(func(js.Value, []js.Value) any {
			canceled = true
			return g.Get("Promise").Call("resolve")
		})
		t.Cleanup(func() {
			readFn.Release()
			cancelFn.Release()
		})
		reader := g.Get("Object").New()
		reader.Set("read", readFn)
		reader.Set("cancel", cancelFn)
		getReaderFn := js.FuncOf(func(js.Value, []js.Value) any { return reader })
		t.Cleanup(getReaderFn.Release)
		body := g.Get("Object").New()
		body.Set("getReader", getReaderFn)
		resp.Set("body", body)
		return g.Get("Promise").Call("resolve", resp)
	})

	var got [][2]int64
	_, err := FetchAssetProgress(ctx, "https://example.test/app/", "slow.bin", func(loaded, total int64) {
		got = append(got, [2]int64{loaded, total})
		cancel()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if !aborted || !canceled {
		t.Fatalf("aborted=%v canceled=%v, want both true", aborted, canceled)
	}
	if want := [][2]int64{{4, 10}}; !slices.Equal(got, want) {
		t.Fatalf("progress = %v, want %v", got, want)
	}
}

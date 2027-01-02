//go:build js && wasm

package web

import (
	"slices"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeWebCameraHarness struct {
	md js.Value

	// Controllable stubs
	devices      []map[string]any
	enumCalls    int
	gumCalls     []js.Value
	gumHandler   func(constraints js.Value) js.Value
	listeners    map[string][]js.Value
	activeTracks []js.Value
}

func installFakeMediaDevices(t *testing.T) *fakeWebCameraHarness {
	t.Helper()
	g := js.Global()
	nav := g.Get("navigator")
	if !nav.Truthy() || !g.Get("document").Truthy() {
		t.Skip("run with nsgo test -target web")
	}

	obj := g.Get("Object")
	origDesc := obj.Call("getOwnPropertyDescriptor", nav, "mediaDevices")

	h := &fakeWebCameraHarness{
		listeners: map[string][]js.Value{},
	}
	md := obj.New()

	var fns []js.Func
	addFn := func(name string, fn func(js.Value, []js.Value) any) {
		jf := js.FuncOf(fn)
		fns = append(fns, jf)
		md.Set(name, jf)
	}

	addFn("enumerateDevices", func(_ js.Value, _ []js.Value) any {
		h.enumCalls++
		arr := g.Get("Array").New()
		for _, d := range h.devices {
			arr.Call("push", d)
		}
		return g.Get("Promise").Call("resolve", arr)
	})
	addFn("getUserMedia", func(_ js.Value, args []js.Value) any {
		var c js.Value
		if len(args) > 0 {
			c = args[0]
		}
		h.gumCalls = append(h.gumCalls, c)
		if h.gumHandler != nil {
			return h.gumHandler(c)
		}
		return g.Get("Promise").Call("reject", makeDOMError("NotFoundError", "no camera"))
	})
	addFn("addEventListener", func(_ js.Value, args []js.Value) any {
		if len(args) >= 2 {
			ev := args[0].String()
			h.listeners[ev] = append(h.listeners[ev], args[1])
		}
		return nil
	})
	addFn("removeEventListener", func(_ js.Value, args []js.Value) any {
		if len(args) >= 2 {
			ev := args[0].String()
			fn := args[1]
			list := h.listeners[ev]
			out := list[:0]
			for _, cur := range list {
				if !cur.Equal(fn) {
					out = append(out, cur)
				}
			}
			h.listeners[ev] = out
		}
		return nil
	})

	obj.Call("defineProperty", nav, "mediaDevices", map[string]any{
		"value":        md,
		"configurable": true,
		"writable":     true,
	})
	h.md = md

	t.Cleanup(func() {
		if origDesc.Truthy() {
			obj.Call("defineProperty", nav, "mediaDevices", origDesc)
		} else {
			g.Get("Reflect").Call("deleteProperty", nav, "mediaDevices")
		}
		for _, fn := range fns {
			fn.Release()
		}
	})
	return h
}

func (h *fakeWebCameraHarness) fireDeviceChange() {
	for _, fn := range slices.Clone(h.listeners["devicechange"]) {
		fn.Invoke()
	}
}

func makeDOMError(name, message string) js.Value {
	errObj := js.Global().Get("Object").New()
	errObj.Set("name", name)
	errObj.Set("message", message)
	return errObj
}

// makeFakeMediaStream creates a fake MediaStream with one controllable video
// track whose stop() count and "ended" event can be inspected from Go tests.
func makeFakeMediaStream(t *testing.T) (stream js.Value, track js.Value, fireEnded func()) {
	t.Helper()
	g := js.Global()
	obj := g.Get("Object")

	var trackListeners []js.Value
	var fns []js.Func
	t.Cleanup(func() {
		for _, fn := range fns {
			fn.Release()
		}
	})

	track = obj.New()
	track.Set("kind", "video")
	track.Set("readyState", "live")
	track.Set("stoppedCount", 0)

	stopFn := js.FuncOf(func(this js.Value, _ []js.Value) any {
		this.Set("stoppedCount", this.Get("stoppedCount").Int()+1)
		this.Set("readyState", "ended")
		return nil
	})
	addListenFn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) >= 2 && args[0].String() == "ended" {
			trackListeners = append(trackListeners, args[1])
		}
		return nil
	})
	remListenFn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) >= 2 && args[0].String() == "ended" {
			fn := args[1]
			out := trackListeners[:0]
			for _, cur := range trackListeners {
				if !cur.Equal(fn) {
					out = append(out, cur)
				}
			}
			trackListeners = out
		}
		return nil
	})
	fns = append(fns, stopFn, addListenFn, remListenFn)
	track.Set("stop", stopFn)
	track.Set("addEventListener", addListenFn)
	track.Set("removeEventListener", remListenFn)

	stream = obj.New()
	getTracksFn := js.FuncOf(func(_ js.Value, _ []js.Value) any {
		arr := g.Get("Array").New()
		arr.Call("push", track)
		return arr
	})
	fns = append(fns, getTracksFn)
	stream.Set("getTracks", getTracksFn)
	stream.Set("getVideoTracks", getTracksFn)

	fireEnded = func() {
		track.Set("readyState", "ended")
		for _, fn := range slices.Clone(trackListeners) {
			fn.Invoke()
		}
	}
	return stream, track, fireEnded
}

// makeTestDocument wraps document.createElement so real <video> elements accept
// fake MediaStream objects on srcObject without triggering WebIDL type checks.
func makeTestDocument(t *testing.T) js.Value {
	t.Helper()
	g := js.Global()
	realDoc := g.Get("document")
	wrapper := g.Get("Object").New()
	var fns []js.Func
	t.Cleanup(func() {
		for _, fn := range fns {
			fn.Release()
		}
	})
	createEl := js.FuncOf(func(_ js.Value, args []js.Value) any {
		tag := args[0].String()
		el := realDoc.Call("createElement", tag)
		if tag == "video" {
			g.Get("Object").Call("defineProperty", el, "srcObject", map[string]any{
				"value":        js.Null(),
				"writable":     true,
				"configurable": true,
			})
			playFn := js.FuncOf(func(_ js.Value, _ []js.Value) any {
				return g.Get("Promise").Call("resolve")
			})
			fns = append(fns, playFn)
			el.Set("play", playFn)
		}
		return el
	})
	fns = append(fns, createEl)
	wrapper.Set("createElement", createEl)
	return wrapper
}

func flushMicrotasks() {
	done := make(chan struct{})
	cb := js.FuncOf(func(js.Value, []js.Value) any {
		close(done)
		return nil
	})
	js.Global().Call("setTimeout", cb, 0)
	<-done
	cb.Release()
}

func TestWebCameraEnvLazyProbeAndDeviceChange(t *testing.T) {
	h := installFakeMediaDevices(t)
	h.devices = []map[string]any{
		{"kind": "audioinput", "deviceId": "mic-1", "label": "Built-in Mic"},
		{"kind": "videoinput", "deviceId": "", "label": ""},
		{"kind": "videoinput", "deviceId": "cam-front", "label": "Front Camera"},
		{"kind": "videoinput", "deviceId": "cam-usb", "label": ""},
	}

	s := &surface{doc: js.Global().Get("document")}
	defer s.closeCameraWatch()

	// Before first read, EnvLazyCamera is deferred and enumerateDevices is untouched.
	var initial driver.Environment
	s.cameraEnv(&initial)
	if initial.Lazy&driver.EnvLazyCamera == 0 || h.enumCalls != 0 {
		t.Fatalf("before probe: Lazy=%b enumCalls=%d, want EnvLazyCamera set and 0 calls", initial.Lazy, h.enumCalls)
	}

	// First probe enables CameraPreview and triggers enumerateDevices.
	var probed driver.Environment
	webEnvProbe{s: s}.ProbeEnv(0, driver.EnvLazyCamera, &probed)
	if !probed.CameraPreview {
		t.Fatal("probed.CameraPreview = false, want true")
	}
	if h.enumCalls != 1 {
		t.Fatalf("enumCalls = %d, want 1", h.enumCalls)
	}
	flushMicrotasks()

	want := []driver.CameraDevice{
		{ID: "cam-front", Name: "Front Camera"},
		{ID: "cam-usb", Name: "Camera 2"},
	}
	var after driver.Environment
	s.cameraEnv(&after)
	if after.Lazy&driver.EnvLazyCamera != 0 || !after.CameraPreview || !slices.Equal(after.Cameras, want) {
		t.Fatalf("after enumerateDevices: Lazy=%b preview=%v cameras=%+v, want eager true and %+v",
			after.Lazy, after.CameraPreview, after.Cameras, want)
	}

	// Firing devicechange re-enumerates and updates Cameras.
	h.devices = []map[string]any{
		{"kind": "videoinput", "deviceId": "cam-front", "label": "Front Camera"},
	}
	h.fireDeviceChange()
	flushMicrotasks()

	var updated driver.Environment
	s.cameraEnv(&updated)
	wantUpdated := []driver.CameraDevice{{ID: "cam-front", Name: "Front Camera"}}
	if !slices.Equal(updated.Cameras, wantUpdated) {
		t.Fatalf("after devicechange: cameras=%+v, want %+v", updated.Cameras, wantUpdated)
	}
}

func TestWebCameraPreviewLifecycleStylingAndTrackCleanup(t *testing.T) {
	h := installFakeMediaDevices(t)

	s1, track1, fireEnded1 := makeFakeMediaStream(t)
	s2, track2, _ := makeFakeMediaStream(t)
	streamIdx := 0
	h.gumHandler = func(constraints js.Value) js.Value {
		streamIdx++
		if streamIdx == 1 {
			return js.Global().Get("Promise").Call("resolve", s1)
		}
		return js.Global().Get("Promise").Call("resolve", s2)
	}

	errs := make(chan driver.CameraPreviewError, 4)
	cx := driver.NewNativeContext(func(name string, data any) {
		if e, ok := data.(driver.CameraPreviewError); ok && name == "error" {
			errs <- e
		}
	}, func(driver.Size) {})

	surf := &surface{doc: makeTestDocument(t)}
	comp := surf.newCameraPreview(cx)
	if comp == nil {
		t.Fatal("newCameraPreview returned nil")
	}
	p := comp.(*webCameraPreview)
	video := p.View().(js.Value)

	// Verify <video> attributes and default styling.
	if !video.Get("playsInline").Bool() || !video.Get("muted").Bool() || !video.Get("autoplay").Bool() {
		t.Error("video element must have playsInline, muted, and autoplay enabled")
	}
	if video.Get("style").Get("objectFit").String() != "cover" {
		t.Errorf("default object-fit = %q, want cover", video.Get("style").Get("objectFit").String())
	}

	// Verify resizeMode and mirrored props before the first open runs.
	p.SetProp("device", "")
	p.SetProp("mirrored", true)
	p.SetProp("resizeMode", "contain")
	if got := video.Get("style").Get("transform").String(); got != "scaleX(-1)" {
		t.Errorf("mirrored=true transform = %q, want scaleX(-1)", got)
	}
	if got := video.Get("style").Get("objectFit").String(); got != "contain" {
		t.Errorf("contain objectFit = %q, want contain", got)
	}
	p.SetProp("resizeMode", "stretch")
	if got := video.Get("style").Get("objectFit").String(); got != "fill" {
		t.Errorf("stretch objectFit = %q, want fill", got)
	}
	p.SetProp("mirrored", false)
	if got := video.Get("style").Get("transform").String(); got != "" {
		t.Errorf("mirrored=false transform = %q, want empty", got)
	}

	// Coalesced initial open calls getUserMedia once with video:true.
	flushMicrotasks()
	if len(h.gumCalls) != 1 {
		t.Fatalf("getUserMedia calls = %d, want 1", len(h.gumCalls))
	}
	if !video.Get("srcObject").Equal(s1) {
		t.Fatal("video.srcObject was not bound to first stream")
	}

	// Switching device stops track1 and opens getUserMedia with exact deviceId.
	p.SetProp("device", "cam-back")
	flushMicrotasks()
	if track1.Get("stoppedCount").Int() != 1 {
		t.Errorf("track1 stoppedCount = %d after device switch, want 1", track1.Get("stoppedCount").Int())
	}
	if len(h.gumCalls) != 2 {
		t.Fatalf("getUserMedia calls after switch = %d, want 2", len(h.gumCalls))
	}
	exactID := h.gumCalls[1].Get("video").Get("deviceId").Get("exact").String()
	if exactID != "cam-back" {
		t.Errorf("device switch exact deviceId = %q, want cam-back", exactID)
	}
	if !video.Get("srcObject").Equal(s2) {
		t.Fatal("video.srcObject was not bound to second stream")
	}
	// Ended event from old track1 must be ignored because listener was removed.
	fireEnded1()
	select {
	case e := <-errs:
		t.Fatalf("unexpected error from old track1 ended: %+v", e)
	default:
	}

	// Unmounting stops track2 and clears srcObject.
	p.Close()
	if track2.Get("stoppedCount").Int() != 1 {
		t.Errorf("track2 stoppedCount = %d after Close, want 1", track2.Get("stoppedCount").Int())
	}
	if !video.Get("srcObject").IsNull() {
		t.Error("video.srcObject not cleared on Close")
	}
	if len(h.listeners["devicechange"]) != 0 {
		t.Errorf("devicechange listeners still registered after Close: %d", len(h.listeners["devicechange"]))
	}
}

func TestWebCameraPreviewErrorMappingAndStaleResolutionDrop(t *testing.T) {
	h := installFakeMediaDevices(t)

	errs := make(chan driver.CameraPreviewError, 8)
	cx := driver.NewNativeContext(func(name string, data any) {
		if e, ok := data.(driver.CameraPreviewError); ok && name == "error" {
			errs <- e
		}
	}, func(driver.Size) {})

	waitErr := func() driver.CameraPreviewError {
		t.Helper()
		flushMicrotasks()
		select {
		case e := <-errs:
			return e
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for error")
			return driver.CameraPreviewError{}
		}
	}

	surf := &surface{doc: makeTestDocument(t)}

	// 1. NotAllowedError -> "denied", and devicechange must not retry.
	h.gumHandler = func(js.Value) js.Value {
		return js.Global().Get("Promise").Call("reject", makeDOMError("NotAllowedError", "Permission denied"))
	}
	p := surf.newCameraPreview(cx).(*webCameraPreview)
	if e := waitErr(); e.Reason != "denied" {
		t.Fatalf("NotAllowedError: got %+v, want denied", e)
	}
	callsBefore := len(h.gumCalls)
	h.fireDeviceChange()
	flushMicrotasks()
	if len(h.gumCalls) != callsBefore {
		t.Fatalf("devicechange retried denied preview: calls %d -> %d", callsBefore, len(h.gumCalls))
	}

	// 2. OverconstrainedError -> "not-found", and NotReadableError -> "failed".
	h.gumHandler = func(js.Value) js.Value {
		return js.Global().Get("Promise").Call("reject", makeDOMError("OverconstrainedError", ""))
	}
	p.SetProp("device", "missing-cam")
	if e := waitErr(); e.Reason != "not-found" {
		t.Fatalf("OverconstrainedError: got %+v, want not-found", e)
	}

	h.gumHandler = func(js.Value) js.Value {
		return js.Global().Get("Promise").Call("reject", makeDOMError("NotReadableError", "Camera busy"))
	}
	p.SetProp("device", "busy-cam")
	if e := waitErr(); e.Reason != "failed" || e.Message != "Camera busy" {
		t.Fatalf("NotReadableError: got %+v, want failed/Camera busy", e)
	}

	// 3. Stale getUserMedia resolution arriving after Close stops its tracks immediately.
	var resolveStale js.Value
	staleStream, staleTrack, _ := makeFakeMediaStream(t)
	h.gumHandler = func(js.Value) js.Value {
		var execFn js.Func
		execFn = js.FuncOf(func(_ js.Value, args []js.Value) any {
			resolveStale = args[0]
			execFn.Release()
			return nil
		})
		return js.Global().Get("Promise").New(execFn)
	}
	p.SetProp("device", "late-cam")
	flushMicrotasks()
	p.Close()
	resolveStale.Invoke(staleStream)
	flushMicrotasks()
	if staleTrack.Get("stoppedCount").Int() != 1 {
		t.Errorf("stale stream track stoppedCount = %d after late resolve, want 1", staleTrack.Get("stoppedCount").Int())
	}
	select {
	case e := <-errs:
		t.Errorf("unexpected error after Close: %+v", e)
	default:
	}
}

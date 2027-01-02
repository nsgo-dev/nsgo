//go:build js && wasm

package web

import (
	"fmt"
	"slices"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// webCameraWatch lazily tracks browser video input devices for Env.Cameras and
// updates them on navigator.mediaDevices devicechange events.
type webCameraWatch struct {
	started        bool
	devices        []driver.CameraDevice
	gen            uint64
	listening      bool
	mediaDevices   js.Value
	onDeviceChange js.Func
}

func webMediaDevices() js.Value {
	g := js.Global()
	if !g.Truthy() {
		return js.Undefined()
	}
	nav := g.Get("navigator")
	if !nav.Truthy() {
		return js.Undefined()
	}
	md := nav.Get("mediaDevices")
	if !md.Truthy() || md.Get("getUserMedia").Type() != js.TypeFunction {
		return js.Undefined()
	}
	return md
}

func webCameraPreviewAvailable() bool {
	return webMediaDevices().Truthy()
}

func (s *surface) cameraEnv(env *driver.Environment) {
	if !s.cameraWatch.started {
		env.Lazy |= driver.EnvLazyCamera
		return
	}
	if s.watch.pointerCoarse.Truthy() {
		env.Camera = s.watch.pointerCoarse.Get("matches").Bool()
	}
	env.ScanCode = scanCodeAvailable()
	env.CameraPreview = webCameraPreviewAvailable()
	if env.CameraPreview {
		env.Cameras = slices.Clone(s.cameraWatch.devices)
	}
}

func (s *surface) probeCameraEnv(env *driver.Environment) {
	s.cameraWatch.started = true
	if s.watch.pointerCoarse.Truthy() {
		env.Camera = s.watch.pointerCoarse.Get("matches").Bool()
	}
	env.ScanCode = scanCodeAvailable()
	env.CameraPreview = webCameraPreviewAvailable()
	if env.CameraPreview {
		s.startCameraWatch()
		env.Cameras = slices.Clone(s.cameraWatch.devices)
	} else {
		env.Cameras = nil
	}
}

func (s *surface) startCameraWatch() {
	md := webMediaDevices()
	if !md.Truthy() {
		return
	}
	if !s.cameraWatch.listening && md.Get("addEventListener").Type() == js.TypeFunction {
		s.cameraWatch.listening = true
		s.cameraWatch.mediaDevices = md
		s.cameraWatch.onDeviceChange = js.FuncOf(func(js.Value, []js.Value) any {
			if !s.closed {
				s.refreshCameras()
			}
			return nil
		})
		md.Call("addEventListener", "devicechange", s.cameraWatch.onDeviceChange)
	}
	s.refreshCameras()
}

func (s *surface) refreshCameras() {
	if s.closed {
		return
	}
	md := webMediaDevices()
	if !md.Truthy() || md.Get("enumerateDevices").Type() != js.TypeFunction {
		return
	}
	s.cameraWatch.gen++
	gen := s.cameraWatch.gen
	promise := md.Call("enumerateDevices")
	if !promise.Truthy() || promise.Get("then").Type() != js.TypeFunction {
		return
	}
	then(promise, func(list js.Value) {
		if s.closed || gen != s.cameraWatch.gen {
			return
		}
		devs := parseWebCameraDevices(list)
		if !slices.Equal(devs, s.cameraWatch.devices) {
			s.cameraWatch.devices = devs
			if s.engine != nil {
				s.updateEnv()
			}
		}
	}, func(js.Value) {})
}

func (s *surface) closeCameraWatch() {
	w := &s.cameraWatch
	if w.listening {
		if w.mediaDevices.Truthy() && w.mediaDevices.Get("removeEventListener").Type() == js.TypeFunction {
			w.mediaDevices.Call("removeEventListener", "devicechange", w.onDeviceChange)
		}
		w.onDeviceChange.Release()
		w.onDeviceChange = js.Func{}
		w.mediaDevices = js.Undefined()
		w.listening = false
	}
	w.gen++
}

func parseWebCameraDevices(list js.Value) []driver.CameraDevice {
	if !list.Truthy() {
		return nil
	}
	n := list.Length()
	if n == 0 {
		return nil
	}
	var out []driver.CameraDevice
	seen := map[string]bool{}
	for i := range n {
		item := list.Index(i)
		if !item.Truthy() || item.Get("kind").String() != "videoinput" {
			continue
		}
		id := item.Get("deviceId").String()
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		label := item.Get("label").String()
		if label == "" {
			label = fmt.Sprintf("Camera %d", len(out)+1)
		}
		out = append(out, driver.CameraDevice{ID: id, Name: label})
	}
	return out
}

// webCameraPreview is core.CameraPreview's component on the web: an inline
// muted autoplaying <video> element fed by navigator.mediaDevices.getUserMedia.
type webCameraPreview struct {
	cx        *driver.NativeContext
	doc       js.Value
	video     js.Value
	device    string
	mirrored  bool
	onGranted func()

	opened  int
	pending bool
	denied  bool
	closed  bool

	stream       js.Value
	track        js.Value
	endedSet     bool
	endedFn      js.Func
	deviceChange js.Func
	deviceMD     js.Value
	deviceListen bool
}

func (s *surface) newCameraPreview(cx *driver.NativeContext) driver.NativeComponent {
	doc := s.doc
	if !doc.Truthy() {
		doc = js.Global().Get("document")
	}
	if !doc.Truthy() {
		return nil
	}
	video := doc.Call("createElement", "video")
	video.Set("playsInline", true)
	video.Call("setAttribute", "playsinline", "")
	video.Set("muted", true)
	video.Call("setAttribute", "muted", "")
	video.Set("autoplay", true)
	video.Call("setAttribute", "autoplay", "")
	setStyle(video, map[string]string{
		"width":          "100%",
		"height":         "100%",
		"object-fit":     "cover",
		"background":     "transparent",
		"display":        "block",
		"pointer-events": "none",
	})

	p := &webCameraPreview{
		cx:    cx,
		doc:   doc,
		video: video,
		onGranted: func() {
			if s != nil && !s.closed && s.cameraWatch.started {
				s.refreshCameras()
			}
		},
	}
	p.observeDevices()
	p.scheduleOpen()
	return p
}

func (p *webCameraPreview) View() any { return p.video }

func (p *webCameraPreview) SetProp(name string, value any) {
	if p.closed {
		return
	}
	switch name {
	case "device":
		device, _ := value.(string)
		if device != p.device {
			p.device = device
			p.scheduleOpen()
		}
	case "mirrored":
		p.mirrored, _ = value.(bool)
		p.applyMirror()
	case "resizeMode":
		p.video.Get("style").Set("objectFit", webCameraObjectFit(value))
	}
}

func (*webCameraPreview) Command(string, any) {}

func (p *webCameraPreview) Close() {
	if p.closed {
		return
	}
	p.closed = true
	p.unobserveDevices()
	p.stopStream()
}

func (p *webCameraPreview) applyMirror() {
	if p.mirrored {
		p.video.Get("style").Set("transform", "scaleX(-1)")
	} else {
		p.video.Get("style").Set("transform", "")
	}
}

func (p *webCameraPreview) observeDevices() {
	md := webMediaDevices()
	if !md.Truthy() || md.Get("addEventListener").Type() != js.TypeFunction {
		return
	}
	p.deviceListen = true
	p.deviceMD = md
	p.deviceChange = js.FuncOf(func(js.Value, []js.Value) any {
		p.devicesChanged()
		return nil
	})
	md.Call("addEventListener", "devicechange", p.deviceChange)
}

func (p *webCameraPreview) unobserveDevices() {
	if !p.deviceListen {
		return
	}
	if p.deviceMD.Truthy() && p.deviceMD.Get("removeEventListener").Type() == js.TypeFunction {
		p.deviceMD.Call("removeEventListener", "devicechange", p.deviceChange)
	}
	p.deviceChange.Release()
	p.deviceChange = js.Func{}
	p.deviceMD = js.Undefined()
	p.deviceListen = false
}

func (p *webCameraPreview) devicesChanged() {
	if p.closed || p.pending || p.denied {
		return
	}
	if !p.streamLive() {
		p.scheduleOpen()
	}
}

func (p *webCameraPreview) streamLive() bool {
	if !p.track.Truthy() {
		return false
	}
	state := p.track.Get("readyState")
	return state.Type() == js.TypeString && state.String() == "live"
}

func (p *webCameraPreview) scheduleOpen() {
	if p.pending || p.closed {
		return
	}
	p.pending = true
	scheduleWebTurn(func() {
		p.pending = false
		p.openStream()
	})
}

func scheduleWebTurn(fn func()) {
	g := js.Global()
	if qm := g.Get("queueMicrotask"); qm.Type() == js.TypeFunction {
		var cb js.Func
		cb = js.FuncOf(func(js.Value, []js.Value) any {
			cb.Release()
			fn()
			return nil
		})
		qm.Invoke(cb)
		return
	}
	if prom := g.Get("Promise"); prom.Truthy() && prom.Get("resolve").Type() == js.TypeFunction {
		then(prom.Call("resolve"), func(js.Value) { fn() }, func(js.Value) {})
		return
	}
	var cb js.Func
	cb = js.FuncOf(func(js.Value, []js.Value) any {
		cb.Release()
		fn()
		return nil
	})
	g.Call("setTimeout", cb, 0)
}

func (p *webCameraPreview) openStream() {
	if p.closed {
		return
	}
	p.stopStream()
	p.opened++
	opened := p.opened
	p.denied = false

	md := webMediaDevices()
	if !md.Truthy() {
		p.reportError(driver.CameraPreviewError{
			Reason:  "failed",
			Message: "camera preview is unavailable in this browser",
		})
		return
	}

	var videoConstraint any = true
	if p.device != "" {
		videoConstraint = map[string]any{
			"deviceId": map[string]any{"exact": p.device},
		}
	}
	constraints := map[string]any{
		"video": videoConstraint,
		"audio": false,
	}
	promise := md.Call("getUserMedia", constraints)
	then(promise, func(stream js.Value) {
		if p.closed || p.opened != opened {
			stopPreviewStream(stream)
			return
		}
		p.attachStream(stream, opened)
	}, func(errVal js.Value) {
		if p.closed || p.opened != opened {
			return
		}
		pe := webCameraPreviewError(errorName(errVal), webErrorMessage(errVal), p.device)
		if pe.Reason == "denied" {
			p.denied = true
		}
		p.reportError(pe)
	})
}

func (p *webCameraPreview) attachStream(stream js.Value, opened int) {
	p.stream = stream
	p.video.Set("srcObject", stream)
	if play := p.video.Get("play"); play.Type() == js.TypeFunction {
		if playP := p.video.Call("play"); playP.Truthy() && playP.Get("then").Type() == js.TypeFunction {
			then(playP, func(js.Value) {}, func(js.Value) {})
		}
	}
	if stream.Truthy() && stream.Get("getVideoTracks").Type() == js.TypeFunction {
		tracks := stream.Call("getVideoTracks")
		if tracks.Truthy() && tracks.Length() > 0 {
			track := tracks.Index(0)
			if track.Truthy() && track.Get("addEventListener").Type() == js.TypeFunction {
				p.track = track
				p.endedSet = true
				p.endedFn = js.FuncOf(func(js.Value, []js.Value) any {
					if p.closed || p.opened != opened {
						return nil
					}
					p.stopStream()
					p.reportError(driver.CameraPreviewError{
						Reason:  "failed",
						Message: "the camera stopped",
					})
					return nil
				})
				track.Call("addEventListener", "ended", p.endedFn)
			}
		}
	}
	if p.onGranted != nil {
		p.onGranted()
	}
}

func (p *webCameraPreview) stopStream() {
	if p.endedSet {
		if p.track.Truthy() && p.track.Get("removeEventListener").Type() == js.TypeFunction {
			p.track.Call("removeEventListener", "ended", p.endedFn)
		}
		p.endedFn.Release()
		p.endedFn = js.Func{}
		p.endedSet = false
	}
	p.track = js.Undefined()
	if p.stream.Truthy() {
		stopPreviewStream(p.stream)
		p.stream = js.Undefined()
	}
	if p.video.Truthy() {
		p.video.Set("srcObject", js.Null())
	}
}

func (p *webCameraPreview) reportError(err driver.CameraPreviewError) {
	p.cx.Emit("error", err)
}

func stopPreviewStream(stream js.Value) {
	if !stream.Truthy() || stream.Get("getTracks").Type() != js.TypeFunction {
		return
	}
	tracks := stream.Call("getTracks")
	if !tracks.Truthy() {
		return
	}
	for i := range tracks.Length() {
		if t := tracks.Index(i); t.Truthy() && t.Get("stop").Type() == js.TypeFunction {
			t.Call("stop")
		}
	}
}

func webErrorMessage(e js.Value) string {
	if e.Type() == js.TypeObject && e.Get("message").Type() == js.TypeString {
		return e.Get("message").String()
	}
	return ""
}

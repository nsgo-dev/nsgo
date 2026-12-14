//go:build js && wasm && !nsgominiprogram && !nsgoharmony && !nsgoandroidhost && !nsgotui

package camera

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"syscall/js"
	"time"
)

func webMediaDevices() js.Value {
	nav := js.Global().Get("navigator")
	if !nav.Truthy() {
		return js.Undefined()
	}
	md := nav.Get("mediaDevices")
	if !md.Truthy() || md.Get("getUserMedia").Type() != js.TypeFunction {
		return js.Undefined()
	}
	return md
}

func platformSupported() bool {
	return webMediaDevices().Truthy()
}

func awaitPromise(p js.Value, onResolve, onReject func(js.Value)) {
	var okFn, errFn js.Func
	cleanup := func() {
		okFn.Release()
		errFn.Release()
	}
	okFn = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer cleanup()
		var v js.Value
		if len(args) > 0 {
			v = args[0]
		}
		if onResolve != nil {
			onResolve(v)
		}
		return nil
	})
	errFn = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer cleanup()
		var v js.Value
		if len(args) > 0 {
			v = args[0]
		}
		if onReject != nil {
			onReject(v)
		}
		return nil
	})
	p.Call("then", okFn, errFn)
}

func mapWebCameraError(errVal js.Value) error {
	if !errVal.Truthy() {
		return errors.New("camera: browser camera request failed")
	}
	name := ""
	if n := errVal.Get("name"); n.Type() == js.TypeString {
		name = n.String()
	}
	msg := ""
	if m := errVal.Get("message"); m.Type() == js.TypeString {
		msg = m.String()
	}
	switch name {
	case "NotAllowedError", "PermissionDeniedError", "SecurityError":
		if msg != "" {
			return fmt.Errorf("%w: %s", ErrDenied, msg)
		}
		return ErrDenied
	case "NotFoundError", "DevicesNotFoundError", "OverconstrainedError":
		if msg != "" {
			return fmt.Errorf("%w: %s", ErrNotFound, msg)
		}
		return ErrNotFound
	case "AbortError", "NotReadableError", "TrackStartError":
		if msg != "" {
			return fmt.Errorf("%w: %s", ErrInterrupted, msg)
		}
		return ErrInterrupted
	default:
		if msg != "" {
			return errors.New("camera: " + msg)
		}
		if name != "" {
			return errors.New("camera: " + name)
		}
		return errors.New("camera: browser camera request failed")
	}
}

func platformDevices(done func([]Device, error)) {
	md := webMediaDevices()
	if !md.Truthy() || md.Get("enumerateDevices").Type() != js.TypeFunction {
		done(nil, ErrUnsupported)
		return
	}
	p := md.Call("enumerateDevices")
	awaitPromise(p, func(list js.Value) {
		if !list.Truthy() {
			done(nil, nil)
			return
		}
		n := list.Length()
		var out []Device
		for i := range n {
			item := list.Index(i)
			if !item.Truthy() || item.Get("kind").String() != "videoinput" {
				continue
			}
			id := item.Get("deviceId").String()
			label := item.Get("label").String()
			if label == "" {
				label = fmt.Sprintf("Camera %d", len(out)+1)
			}
			facing := inferFacingFromName(label)
			if item.Get("getCapabilities").Type() == js.TypeFunction {
				caps := item.Call("getCapabilities")
				if caps.Truthy() {
					if fm := caps.Get("facingMode"); fm.Truthy() && fm.Length() > 0 {
						switch fm.Index(0).String() {
						case "user":
							facing = FacingFront
						case "environment":
							facing = FacingBack
						}
					}
				}
			}
			out = append(out, Device{
				ID:      DeviceID(id),
				Name:    label,
				Facing:  facing,
				Default: len(out) == 0,
			})
		}
		done(out, nil)
	}, func(errVal js.Value) {
		done(nil, mapWebCameraError(errVal))
	})
}

type webCameraSession struct {
	opts    Options
	onFrame func(Frame)
	done    func(error)

	mu        sync.Mutex
	stopped   bool
	finished  bool
	stream    js.Value
	track     js.Value
	reader    js.Value
	videoEl   js.Value
	canvas    js.Value
	ctx       js.Value
	endedFn   js.Func
	endedSet  bool
	rafFn     js.Func
	rafSet    bool
	rafID     js.Value
	rvfcFn    js.Func
	rvfcSet   bool
	rvfcID    js.Value
	mirrored  bool
	startTime time.Time
	lastDraw  time.Time
}

func platformFrames(o Options, frame func(Frame), done func(error)) (stop func()) {
	md := webMediaDevices()
	if !md.Truthy() {
		done(ErrUnsupported)
		return func() {}
	}
	s := &webCameraSession{
		opts:    o,
		onFrame: frame,
		done:    done,
	}

	videoConstraints := map[string]any{}
	if o.Device != "" {
		videoConstraints["deviceId"] = map[string]any{"exact": string(o.Device)}
	} else if o.Facing == FacingFront {
		videoConstraints["facingMode"] = "user"
	} else if o.Facing == FacingBack {
		videoConstraints["facingMode"] = "environment"
	}
	if o.Width > 0 && o.Height > 0 {
		videoConstraints["width"] = map[string]any{"ideal": o.Width}
		videoConstraints["height"] = map[string]any{"ideal": o.Height}
	}
	if o.FPS > 0 {
		videoConstraints["frameRate"] = map[string]any{"ideal": o.FPS}
	}
	var videoParam any = videoConstraints
	if len(videoConstraints) == 0 {
		videoParam = true
	}

	p := md.Call("getUserMedia", map[string]any{"video": videoParam, "audio": false})
	awaitPromise(p, func(stream js.Value) {
		s.onStream(stream)
	}, func(errVal js.Value) {
		s.teardown(mapWebCameraError(errVal))
	})
	return func() {
		s.teardown(nil)
	}
}

func (s *webCameraSession) onStream(stream js.Value) {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		stopWebStreamTracks(stream)
		s.finish(nil)
		return
	}
	tracks := stream.Call("getVideoTracks")
	if !tracks.Truthy() || tracks.Length() == 0 {
		s.mu.Unlock()
		stopWebStreamTracks(stream)
		s.teardown(ErrNotFound)
		return
	}
	track := tracks.Index(0)
	s.stream = stream
	s.track = track
	s.startTime = time.Now()
	if track.Get("getSettings").Type() == js.TypeFunction {
		settings := track.Call("getSettings")
		if settings.Truthy() && settings.Get("facingMode").Type() == js.TypeString {
			s.mirrored = settings.Get("facingMode").String() == "user"
		}
	}
	s.endedFn = js.FuncOf(func(js.Value, []js.Value) any {
		s.teardown(ErrInterrupted)
		return nil
	})
	s.endedSet = true
	track.Call("addEventListener", "ended", s.endedFn)
	s.mu.Unlock()

	if procCtor := js.Global().Get("MediaStreamTrackProcessor"); procCtor.Type() == js.TypeFunction {
		s.startTrackProcessor(procCtor, track)
		return
	}
	s.startCanvasFallback(stream)
}

func (s *webCameraSession) startTrackProcessor(procCtor, track js.Value) {
	var proc js.Value
	ok := func() (built bool) {
		defer func() {
			if recover() != nil {
				built = false
			}
		}()
		proc = procCtor.New(map[string]any{"track": track})
		return proc.Truthy()
	}()
	var readable js.Value
	if ok {
		readable = proc.Get("readable")
	}
	if !ok || !readable.Truthy() || readable.Get("getReader").Type() != js.TypeFunction {
		s.mu.Lock()
		stream := s.stream
		s.mu.Unlock()
		s.startCanvasFallback(stream)
		return
	}
	reader := readable.Call("getReader")
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		cancelWebReader(reader)
		return
	}
	s.reader = reader
	s.mu.Unlock()
	s.pumpProcessor(reader)
}

func (s *webCameraSession) pumpProcessor(reader js.Value) {
	s.mu.Lock()
	stopped := s.stopped
	s.mu.Unlock()
	if stopped {
		return
	}
	p := reader.Call("read")
	awaitPromise(p, func(res js.Value) {
		if !res.Truthy() || res.Get("done").Bool() {
			s.mu.Lock()
			wasStopped := s.stopped
			s.mu.Unlock()
			if !wasStopped {
				s.teardown(ErrInterrupted)
			}
			return
		}
		vf := res.Get("value")
		if !vf.Truthy() {
			s.pumpProcessor(reader)
			return
		}
		s.consumeVideoFrame(vf, func() {
			s.pumpProcessor(reader)
		})
	}, func(errVal js.Value) {
		s.mu.Lock()
		wasStopped := s.stopped
		s.mu.Unlock()
		if !wasStopped {
			s.teardown(mapWebCameraError(errVal))
		}
	})
}

func (s *webCameraSession) consumeVideoFrame(vf js.Value, next func()) {
	closeVF := func() {
		if vf.Truthy() && vf.Get("close").Type() == js.TypeFunction {
			vf.Call("close")
		}
	}
	w := vf.Get("codedWidth").Int()
	h := vf.Get("codedHeight").Int()
	if w <= 0 || h <= 0 {
		closeVF()
		next()
		return
	}
	rawFmt := ""
	if f := vf.Get("format"); f.Type() == js.TypeString {
		rawFmt = strings.ToUpper(f.String())
	}
	var srcFmt PixelFormat
	switch rawFmt {
	case "NV12":
		srcFmt = FormatNV12
	case "I420":
		srcFmt = FormatI420
	case "RGBA", "RGBX":
		srcFmt = FormatRGBA
	case "BGRA", "BGRX":
		srcFmt = FormatBGRA
	default:
		// Unsupported native VideoFrame pixel format: convert via RGBA copyTo if supported.
		srcFmt = FormatRGBA
	}
	var copyOpts any
	if rawFmt != "NV12" && rawFmt != "I420" && rawFmt != "RGBA" && rawFmt != "RGBX" && rawFmt != "BGRA" && rawFmt != "BGRX" {
		copyOpts = map[string]any{"format": "RGBA"}
	}

	var allocSize int
	if copyOpts != nil {
		allocSize = vf.Call("allocationSize", copyOpts).Int()
	} else {
		allocSize = vf.Call("allocationSize").Int()
	}
	if allocSize <= 0 {
		closeVF()
		next()
		return
	}
	jsBuf := js.Global().Get("Uint8Array").New(allocSize)
	var copyP js.Value
	if copyOpts != nil {
		copyP = vf.Call("copyTo", jsBuf, copyOpts)
	} else {
		copyP = vf.Call("copyTo", jsBuf)
	}
	ts := time.Since(s.startTime)
	awaitPromise(copyP, func(layouts js.Value) {
		closeVF()
		s.mu.Lock()
		stopped := s.stopped
		onFrame := s.onFrame
		wantFmt := s.opts.Format
		mirrored := s.mirrored
		s.mu.Unlock()
		if stopped || onFrame == nil {
			return
		}
		data := make([]byte, allocSize)
		js.CopyBytesToGo(data, jsBuf)
		var planes []Plane
		if layouts.Truthy() {
			n := layouts.Length()
			planes = make([]Plane, 0, n)
			for i := range n {
				pl := layouts.Index(i)
				rows := h
				if (srcFmt == FormatNV12 || srcFmt == FormatI420) && i > 0 {
					rows = (h + 1) / 2
				}
				planes = append(planes, Plane{
					Offset: pl.Get("offset").Int(),
					Stride: pl.Get("stride").Int(),
					Rows:   rows,
				})
			}
		}
		stride := 0
		if len(planes) > 0 {
			stride = planes[0].Stride
		}
		f := Frame{
			Data:      data,
			Format:    srcFmt,
			Width:     w,
			Height:    h,
			Stride:    stride,
			Planes:    planes,
			Timestamp: ts,
			Mirrored:  mirrored,
		}
		if len(f.Planes) == 0 {
			f = defaultPlanes(f)
		}
		if wantFmt != FormatAny && f.Format != wantFmt {
			f = convertFrame(f, wantFmt)
		}
		onFrame(f)
		next()
	}, func(_ js.Value) {
		closeVF()
		next()
	})
}

func (s *webCameraSession) startCanvasFallback(stream js.Value) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		s.teardown(ErrUnsupported)
		return
	}
	video := doc.Call("createElement", "video")
	video.Set("muted", true)
	video.Set("playsInline", true)
	video.Set("autoplay", true)
	video.Set("srcObject", stream)

	var canvas js.Value
	if oc := js.Global().Get("OffscreenCanvas"); oc.Type() == js.TypeFunction {
		canvas = oc.New(1, 1)
	} else {
		canvas = doc.Call("createElement", "canvas")
	}
	ctx := canvas.Call("getContext", "2d", map[string]any{"willReadFrequently": true})
	if !ctx.Truthy() {
		s.teardown(errors.New("camera: 2D canvas context unavailable"))
		return
	}

	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		video.Set("srcObject", js.Null())
		return
	}
	s.videoEl = video
	s.canvas = canvas
	s.ctx = ctx
	s.mu.Unlock()

	if playP := video.Call("play"); playP.Truthy() && playP.Get("catch").Type() == js.TypeFunction {
		awaitPromise(playP, nil, nil)
	}

	if video.Get("requestVideoFrameCallback").Type() == js.TypeFunction {
		s.mu.Lock()
		if s.stopped {
			s.mu.Unlock()
			return
		}
		s.rvfcFn = js.FuncOf(func(js.Value, []js.Value) any {
			s.drawCanvasFrame()
			s.mu.Lock()
			stopped := s.stopped
			fn := s.rvfcFn
			s.mu.Unlock()
			if !stopped {
				id := video.Call("requestVideoFrameCallback", fn)
				s.mu.Lock()
				if !s.stopped {
					s.rvfcID = id
				}
				s.mu.Unlock()
			}
			return nil
		})
		s.rvfcSet = true
		s.rvfcID = video.Call("requestVideoFrameCallback", s.rvfcFn)
		s.mu.Unlock()
		return
	}

	frameInterval := time.Second / time.Duration(max(s.opts.FPS, 1))
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.rafFn = js.FuncOf(func(js.Value, []js.Value) any {
		now := time.Now()
		s.mu.Lock()
		stopped := s.stopped
		due := s.lastDraw.IsZero() || now.Sub(s.lastDraw) >= frameInterval
		if due {
			s.lastDraw = now
		}
		fn := s.rafFn
		s.mu.Unlock()
		if stopped {
			return nil
		}
		if due {
			s.drawCanvasFrame()
		}
		s.mu.Lock()
		stopped = s.stopped
		s.mu.Unlock()
		if stopped {
			return nil
		}
		id := js.Global().Call("requestAnimationFrame", fn)
		s.mu.Lock()
		if !s.stopped {
			s.rafID = id
		}
		s.mu.Unlock()
		return nil
	})
	s.rafSet = true
	s.rafID = js.Global().Call("requestAnimationFrame", s.rafFn)
	s.mu.Unlock()
}

func (s *webCameraSession) drawCanvasFrame() {
	s.mu.Lock()
	if s.stopped || !s.videoEl.Truthy() || !s.ctx.Truthy() {
		s.mu.Unlock()
		return
	}
	video := s.videoEl
	canvas := s.canvas
	ctx := s.ctx
	onFrame := s.onFrame
	wantFmt := s.opts.Format
	mirrored := s.mirrored
	ts := time.Since(s.startTime)
	s.mu.Unlock()

	if onFrame == nil || video.Get("readyState").Int() < 2 {
		return
	}
	w := video.Get("videoWidth").Int()
	h := video.Get("videoHeight").Int()
	if w <= 0 || h <= 0 {
		return
	}
	if canvas.Get("width").Int() != w || canvas.Get("height").Int() != h {
		canvas.Set("width", w)
		canvas.Set("height", h)
	}
	ctx.Call("drawImage", video, 0, 0, w, h)
	imgData := ctx.Call("getImageData", 0, 0, w, h)
	if !imgData.Truthy() {
		return
	}
	src := imgData.Get("data")
	n := src.Get("byteLength").Int()
	if n < w*h*4 {
		return
	}
	data := make([]byte, w*h*4)
	js.CopyBytesToGo(data, src)
	f := Frame{
		Data:      data,
		Format:    FormatRGBA,
		Width:     w,
		Height:    h,
		Stride:    w * 4,
		Planes:    packedPlanes(w*4, h),
		Timestamp: ts,
		Mirrored:  mirrored,
	}
	if wantFmt != FormatAny && wantFmt != FormatRGBA {
		f = convertFrame(f, wantFmt)
	}
	onFrame(f)
}

func (s *webCameraSession) teardown(cause error) {
	s.mu.Lock()
	if s.stopped && cause == nil {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	stream := s.stream
	track := s.track
	reader := s.reader
	video := s.videoEl
	endedSet := s.endedSet
	endedFn := s.endedFn
	rafSet := s.rafSet
	rafFn := s.rafFn
	rafID := s.rafID
	rvfcSet := s.rvfcSet
	rvfcFn := s.rvfcFn
	rvfcID := s.rvfcID

	s.stream = js.Undefined()
	s.track = js.Undefined()
	s.reader = js.Undefined()
	s.videoEl = js.Undefined()
	s.canvas = js.Undefined()
	s.ctx = js.Undefined()
	s.endedSet = false
	s.rafSet = false
	s.rvfcSet = false
	s.rafID = js.Undefined()
	s.rvfcID = js.Undefined()
	s.mu.Unlock()

	if rafID.Truthy() && js.Global().Get("cancelAnimationFrame").Type() == js.TypeFunction {
		js.Global().Call("cancelAnimationFrame", rafID)
	}
	if rafSet {
		rafFn.Release()
	}
	if rvfcID.Truthy() && video.Truthy() && video.Get("cancelVideoFrameCallback").Type() == js.TypeFunction {
		video.Call("cancelVideoFrameCallback", rvfcID)
	}
	if rvfcSet {
		rvfcFn.Release()
	}
	if reader.Truthy() {
		cancelWebReader(reader)
	}
	if track.Truthy() && endedSet {
		track.Call("removeEventListener", "ended", endedFn)
	}
	if endedSet {
		endedFn.Release()
	}
	if video.Truthy() {
		video.Set("srcObject", js.Null())
	}
	if stream.Truthy() {
		stopWebStreamTracks(stream)
	}
	s.finish(cause)
}

func (s *webCameraSession) finish(err error) {
	s.mu.Lock()
	if s.finished {
		s.mu.Unlock()
		return
	}
	s.finished = true
	done := s.done
	s.mu.Unlock()
	if done != nil {
		done(err)
	}
}

func stopWebStreamTracks(stream js.Value) {
	if !stream.Truthy() || stream.Get("getTracks").Type() != js.TypeFunction {
		return
	}
	tracks := stream.Call("getTracks")
	if !tracks.Truthy() {
		return
	}
	for i := range tracks.Length() {
		t := tracks.Index(i)
		if t.Truthy() && t.Get("stop").Type() == js.TypeFunction {
			t.Call("stop")
		}
	}
}

func cancelWebReader(reader js.Value) {
	if !reader.Truthy() || reader.Get("cancel").Type() != js.TypeFunction {
		return
	}
	p := reader.Call("cancel")
	if p.Truthy() && p.Get("catch").Type() == js.TypeFunction {
		awaitPromise(p, nil, nil)
	}
}

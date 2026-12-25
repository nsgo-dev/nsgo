//go:build js && wasm && !nsgominiprogram && !nsgoharmony

package screencapture

import (
	"encoding/binary"
	"fmt"
	"math"
	"sync"
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func platformAudioSupported() bool {
	return platformSupported()
}

func platformSupported() bool {
	nav := js.Global().Get("navigator")
	if !nav.Truthy() {
		return false
	}
	md := nav.Get("mediaDevices")
	if !md.Truthy() {
		return false
	}
	return md.Get("getDisplayMedia").Type() == js.TypeFunction
}

func platformDisplays(done func([]Display, error)) {
	done(nil, ErrUnsupported)
}

func platformWindows(done func([]Window, error)) {
	done(nil, ErrUnsupported)
}

func platformFrames(_ Options, _ func(Frame), done func(error)) (stop func()) {
	done(ErrUnsupported)
	return func() {}
}

func platformRecord(_ string, _ Options, done func(Recording, error)) (stop func()) {
	done(Recording{}, ErrUnsupported)
	return func() {}
}

func buildWebDisplayMediaConstraints(o PickOptions) map[string]any {
	video := map[string]any{}
	if o.FPS > 0 {
		video["frameRate"] = map[string]any{
			"ideal": o.FPS,
			"max":   o.FPS,
		}
	}
	if o.Width > 0 && o.Height > 0 {
		video["width"] = map[string]any{"ideal": o.Width}
		video["height"] = map[string]any{"ideal": o.Height}
	}
	if o.Cursor {
		video["cursor"] = "always"
	} else {
		video["cursor"] = "never"
	}
	switch o.Sources {
	case SourceDisplay:
		video["displaySurface"] = "monitor"
	case SourceWindow:
		video["displaySurface"] = "window"
	}

	constraints := map[string]any{
		"audio": o.Audio,
		"video": video,
	}
	if o.ExcludeSelf {
		constraints["selfBrowserSurface"] = "exclude"
	}
	return constraints
}

func jsErrorNameAndMessage(v js.Value) (string, string) {
	if !v.Truthy() {
		return "", ""
	}
	var name, msg string
	if n := v.Get("name"); n.Type() == js.TypeString {
		name = n.String()
	}
	if m := v.Get("message"); m.Type() == js.TypeString {
		msg = m.String()
	}
	if name == "" && msg == "" && v.Type() == js.TypeString {
		msg = v.String()
	}
	return name, msg
}

type webCaptureCanvas struct {
	canvas js.Value
	ctx    js.Value
	width  int
	height int
}

func newWebCaptureCanvas(w, h int) *webCaptureCanvas {
	c := &webCaptureCanvas{}
	c.ensureSize(w, h)
	return c
}

func (c *webCaptureCanvas) ensureSize(w, h int) bool {
	if w <= 0 || h <= 0 {
		return false
	}
	if c.canvas.Truthy() && c.ctx.Truthy() && c.width == w && c.height == h {
		return true
	}
	if !c.canvas.Truthy() {
		if offscreen := js.Global().Get("OffscreenCanvas"); offscreen.Type() == js.TypeFunction {
			c.canvas = offscreen.New(w, h)
		} else if doc := js.Global().Get("document"); doc.Truthy() {
			c.canvas = doc.Call("createElement", "canvas")
			c.canvas.Set("width", w)
			c.canvas.Set("height", h)
		} else {
			return false
		}
		c.ctx = c.canvas.Call("getContext", "2d", map[string]any{"willReadFrequently": true})
		if !c.ctx.Truthy() {
			c.canvas = js.Undefined()
			return false
		}
	} else {
		c.canvas.Set("width", w)
		c.canvas.Set("height", h)
	}
	c.width = w
	c.height = h
	return true
}

func (c *webCaptureCanvas) drawAndReadBGRA(source js.Value, outW, outH int) ([]byte, int, bool) {
	if !c.ensureSize(outW, outH) {
		return nil, 0, false
	}
	c.ctx.Call("drawImage", source, 0, 0, outW, outH)
	imgData := c.ctx.Call("getImageData", 0, 0, outW, outH)
	if !imgData.Truthy() {
		return nil, 0, false
	}
	data := imgData.Get("data")
	byteLen := data.Get("byteLength").Int()
	stride := outW * 4
	if byteLen < stride*outH {
		return nil, 0, false
	}
	pixels := make([]byte, stride*outH)
	u8 := js.Global().Get("Uint8Array").New(data.Get("buffer"), data.Get("byteOffset"), stride*outH)
	js.CopyBytesToGo(pixels, u8)
	rgbaToBGRA(pixels)
	return pixels, stride, true
}

type webCaptureSession struct {
	opts    PickOptions
	onFrame func(Frame)
	onAudio func(AudioFrame)
	done    func(error)

	mu          sync.Mutex
	stopped     bool
	finished    bool
	stream      js.Value
	track       js.Value
	reader      js.Value
	audioTrack  js.Value
	audioReader js.Value
	audioCtx    js.Value
	audioSource js.Value
	audioProc   js.Value
	audioGain   js.Value
	onAudioProc js.Func
	videoEl     js.Value
	intervalID  js.Value
	onEnded     js.Func
	onTick      js.Func
	canvas      *webCaptureCanvas

	minStep           time.Duration
	hasFirstTime      bool
	firstTime         time.Time
	hasFirstAudioTime bool
	firstAudioTime    time.Time
	lastEmit          time.Time
}

func platformPickFrames(_ *core.Scope, o PickOptions, frame func(Frame), audio func(AudioFrame), done func(error)) (stop func()) {
	if !platformSupported() {
		done(ErrUnsupported)
		return func() {}
	}
	fps := o.FPS
	if fps <= 0 {
		fps = defaultFPS
	}
	s := &webCaptureSession{
		opts:    o,
		onFrame: frame,
		onAudio: audio,
		done:    done,
		minStep: time.Second / time.Duration(fps),
	}
	s.start()
	return s.stop
}

func (s *webCaptureSession) start() {
	nav := js.Global().Get("navigator")
	md := nav.Get("mediaDevices")
	constraints := buildWebDisplayMediaConstraints(s.opts)

	var onSuccess, onError js.Func
	onSuccess = js.FuncOf(func(_ js.Value, args []js.Value) any {
		onSuccess.Release()
		onError.Release()
		if len(args) == 0 || !args[0].Truthy() {
			s.finish(ErrNotFound)
			return nil
		}
		s.onStream(args[0])
		return nil
	})
	onError = js.FuncOf(func(_ js.Value, args []js.Value) any {
		onSuccess.Release()
		onError.Release()
		var errVal js.Value
		if len(args) > 0 {
			errVal = args[0]
		}
		name, msg := jsErrorNameAndMessage(errVal)
		s.finish(mapWebCaptureError(name, msg))
		return nil
	})

	defer func() {
		if r := recover(); r != nil {
			onSuccess.Release()
			onError.Release()
			s.finish(fmt.Errorf("screencapture: getDisplayMedia failed: %v", r))
		}
	}()
	promise := md.Call("getDisplayMedia", constraints)
	promise.Call("then", onSuccess, onError)
}

func stopWebStreamTracks(stream js.Value) {
	if !stream.Truthy() {
		return
	}
	tracks := stream.Call("getTracks")
	if !tracks.Truthy() {
		return
	}
	n := tracks.Length()
	for i := range n {
		t := tracks.Index(i)
		if t.Truthy() {
			t.Call("stop")
		}
	}
}

func (s *webCaptureSession) onStream(stream js.Value) {
	s.mu.Lock()
	if s.stopped || s.finished {
		s.mu.Unlock()
		stopWebStreamTracks(stream)
		s.finish(nil)
		return
	}
	tracks := stream.Call("getVideoTracks")
	if !tracks.Truthy() || tracks.Length() == 0 {
		s.mu.Unlock()
		stopWebStreamTracks(stream)
		s.finish(ErrNotFound)
		return
	}
	track := tracks.Index(0)
	s.stream = stream
	s.track = track
	s.onEnded = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		s.finish(ErrInterrupted)
		return nil
	})
	track.Call("addEventListener", "ended", s.onEnded)
	wantAudio := s.opts.Audio && s.onAudio != nil
	var audioTrack js.Value
	if wantAudio {
		audioTracks := stream.Call("getAudioTracks")
		if audioTracks.Truthy() && audioTracks.Length() > 0 {
			audioTrack = audioTracks.Index(0)
			s.audioTrack = audioTrack
		}
	}
	s.mu.Unlock()

	if audioTrack.Truthy() {
		s.startAudioCapture(audioTrack)
	}

	// Prefer MediaStreamTrackProcessor when the browser provides it.
	if procCtor := js.Global().Get("MediaStreamTrackProcessor"); procCtor.Type() == js.TypeFunction {
		if s.startTrackProcessor(procCtor, track) {
			return
		}
	}
	// Fallback: hidden <video> element drawn onto an OffscreenCanvas (or <canvas>).
	s.startVideoCanvasFallback(stream)
}

func (s *webCaptureSession) startTrackProcessor(procCtor, track js.Value) bool {
	var ok bool
	func() {
		defer func() {
			if recover() != nil {
				ok = false
			}
		}()
		proc := procCtor.New(map[string]any{"track": track})
		readable := proc.Get("readable")
		if !readable.Truthy() {
			return
		}
		reader := readable.Call("getReader")
		if !reader.Truthy() {
			return
		}
		s.mu.Lock()
		if s.stopped || s.finished {
			s.mu.Unlock()
			cancelWebReader(reader)
			ok = true
			return
		}
		s.reader = reader
		s.mu.Unlock()
		s.readNextProcessorFrame(reader)
		ok = true
	}()
	return ok
}

func swallowWebPromise(p js.Value) {
	if !p.Truthy() || p.Get("then").Type() != js.TypeFunction {
		return
	}
	var settle js.Func
	settle = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		settle.Release()
		return nil
	})
	defer func() {
		if recover() != nil {
			settle.Release()
		}
	}()
	p.Call("then", settle, settle)
}

func cancelWebReader(reader js.Value) {
	if !reader.Truthy() {
		return
	}
	defer func() {
		_ = recover()
	}()
	swallowWebPromise(reader.Call("cancel"))
}

func (s *webCaptureSession) readNextProcessorFrame(reader js.Value) {
	s.mu.Lock()
	if s.stopped || s.finished {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()

	var onRead, onErr js.Func
	onRead = js.FuncOf(func(_ js.Value, args []js.Value) any {
		onRead.Release()
		onErr.Release()
		if len(args) == 0 || !args[0].Truthy() {
			s.finish(ErrInterrupted)
			return nil
		}
		res := args[0]
		if res.Get("done").Bool() {
			s.mu.Lock()
			wasStopped := s.stopped
			s.mu.Unlock()
			if wasStopped {
				s.finish(nil)
			} else {
				s.finish(ErrInterrupted)
			}
			return nil
		}
		vf := res.Get("value")
		if vf.Truthy() {
			s.handleVideoFrame(vf)
		}
		s.readNextProcessorFrame(reader)
		return nil
	})
	onErr = js.FuncOf(func(_ js.Value, args []js.Value) any {
		onRead.Release()
		onErr.Release()
		s.mu.Lock()
		wasStopped := s.stopped
		s.mu.Unlock()
		if wasStopped {
			s.finish(nil)
		} else {
			s.finish(ErrInterrupted)
		}
		return nil
	})

	defer func() {
		if recover() != nil {
			onRead.Release()
			onErr.Release()
		}
	}()
	reader.Call("read").Call("then", onRead, onErr)
}

func (s *webCaptureSession) handleVideoFrame(vf js.Value) {
	defer func() {
		if vf.Truthy() && vf.Get("close").Type() == js.TypeFunction {
			vf.Call("close")
		}
	}()

	s.mu.Lock()
	if s.stopped || s.finished {
		s.mu.Unlock()
		return
	}
	now := time.Now()
	if !s.lastEmit.IsZero() && now.Sub(s.lastEmit) < s.minStep {
		s.mu.Unlock()
		return
	}
	srcW := vf.Get("displayWidth").Int()
	srcH := vf.Get("displayHeight").Int()
	if srcW <= 0 {
		srcW = vf.Get("codedWidth").Int()
	}
	if srcH <= 0 {
		srcH = vf.Get("codedHeight").Int()
	}
	outW, outH := srcW, srcH
	if s.opts.Width > 0 && s.opts.Height > 0 {
		outW, outH = s.opts.Width, s.opts.Height
	}
	if outW <= 0 || outH <= 0 {
		s.mu.Unlock()
		return
	}
	if s.canvas == nil {
		s.canvas = newWebCaptureCanvas(outW, outH)
	}
	pixels, stride, ok := s.canvas.drawAndReadBGRA(vf, outW, outH)
	if !ok {
		s.mu.Unlock()
		return
	}
	var ts time.Duration
	if !s.hasFirstTime {
		s.hasFirstTime = true
		s.firstTime = now
	} else {
		ts = now.Sub(s.firstTime)
	}
	s.lastEmit = now
	onFrame := s.onFrame
	s.mu.Unlock()

	if onFrame != nil {
		onFrame(Frame{
			Pixels:    pixels,
			Stride:    stride,
			Width:     outW,
			Height:    outH,
			Timestamp: ts,
		})
	}
}

func (s *webCaptureSession) startVideoCanvasFallback(stream js.Value) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		s.finish(ErrUnsupported)
		return
	}
	video := doc.Call("createElement", "video")
	video.Set("muted", true)
	video.Set("playsInline", true)
	video.Set("srcObject", stream)

	swallowWebPromise(video.Call("play"))

	stepMs := max(1, int(math.Round(float64(s.minStep)/float64(time.Millisecond))))
	s.mu.Lock()
	if s.stopped || s.finished {
		s.mu.Unlock()
		video.Call("pause")
		video.Set("srcObject", js.Null())
		return
	}
	s.videoEl = video
	s.onTick = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		s.captureVideoElementFrame()
		return nil
	})
	s.intervalID = js.Global().Call("setInterval", s.onTick, stepMs)
	s.mu.Unlock()
}

func (s *webCaptureSession) captureVideoElementFrame() {
	s.mu.Lock()
	if s.stopped || s.finished || !s.videoEl.Truthy() {
		s.mu.Unlock()
		return
	}
	if s.videoEl.Get("readyState").Int() < 2 {
		s.mu.Unlock()
		return
	}
	srcW := s.videoEl.Get("videoWidth").Int()
	srcH := s.videoEl.Get("videoHeight").Int()
	outW, outH := srcW, srcH
	if s.opts.Width > 0 && s.opts.Height > 0 {
		outW, outH = s.opts.Width, s.opts.Height
	}
	if outW <= 0 || outH <= 0 {
		s.mu.Unlock()
		return
	}
	if s.canvas == nil {
		s.canvas = newWebCaptureCanvas(outW, outH)
	}
	pixels, stride, ok := s.canvas.drawAndReadBGRA(s.videoEl, outW, outH)
	if !ok {
		s.mu.Unlock()
		return
	}
	now := time.Now()
	var ts time.Duration
	if !s.hasFirstTime {
		s.hasFirstTime = true
		s.firstTime = now
	} else {
		ts = now.Sub(s.firstTime)
	}
	s.lastEmit = now
	onFrame := s.onFrame
	s.mu.Unlock()

	if onFrame != nil {
		onFrame(Frame{
			Pixels:    pixels,
			Stride:    stride,
			Width:     outW,
			Height:    outH,
			Timestamp: ts,
		})
	}
}

func (s *webCaptureSession) startAudioCapture(audioTrack js.Value) {
	if procCtor := js.Global().Get("MediaStreamTrackProcessor"); procCtor.Type() == js.TypeFunction {
		if s.startAudioTrackProcessor(procCtor, audioTrack) {
			return
		}
	}
	s.startAudioContextFallback(audioTrack)
}

func (s *webCaptureSession) startAudioTrackProcessor(procCtor, track js.Value) bool {
	var ok bool
	func() {
		defer func() {
			if recover() != nil {
				ok = false
			}
		}()
		proc := procCtor.New(map[string]any{"track": track})
		readable := proc.Get("readable")
		if !readable.Truthy() {
			return
		}
		reader := readable.Call("getReader")
		if !reader.Truthy() {
			return
		}
		s.mu.Lock()
		if s.stopped || s.finished {
			s.mu.Unlock()
			cancelWebReader(reader)
			ok = true
			return
		}
		s.audioReader = reader
		s.mu.Unlock()
		s.readNextAudioFrame(reader)
		ok = true
	}()
	return ok
}

func (s *webCaptureSession) readNextAudioFrame(reader js.Value) {
	s.mu.Lock()
	if s.stopped || s.finished {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()

	var onRead, onErr js.Func
	onRead = js.FuncOf(func(_ js.Value, args []js.Value) any {
		onRead.Release()
		onErr.Release()
		if len(args) == 0 || !args[0].Truthy() {
			return nil
		}
		res := args[0]
		if res.Get("done").Bool() {
			return nil
		}
		ad := res.Get("value")
		if ad.Truthy() {
			s.handleAudioData(ad)
		}
		s.readNextAudioFrame(reader)
		return nil
	})
	onErr = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		onRead.Release()
		onErr.Release()
		return nil
	})
	defer func() {
		if recover() != nil {
			onRead.Release()
			onErr.Release()
		}
	}()
	reader.Call("read").Call("then", onRead, onErr)
}

func (s *webCaptureSession) handleAudioData(ad js.Value) {
	defer func() {
		if ad.Truthy() && ad.Get("close").Type() == js.TypeFunction {
			ad.Call("close")
		}
	}()
	s.mu.Lock()
	if s.stopped || s.finished {
		s.mu.Unlock()
		return
	}
	onAudio := s.onAudio
	now := time.Now()
	var ts time.Duration
	if !s.hasFirstAudioTime {
		s.hasFirstAudioTime = true
		s.firstAudioTime = now
	} else {
		ts = now.Sub(s.firstAudioTime)
	}
	s.mu.Unlock()
	if onAudio == nil {
		return
	}
	ch := ad.Get("numberOfChannels").Int()
	frames := ad.Get("numberOfFrames").Int()
	sampleRate := ad.Get("sampleRate").Int()
	if ch <= 0 || frames <= 0 || sampleRate <= 0 {
		return
	}
	out := make([]float32, frames*ch)
	raw := make([]byte, frames*4)
	u8 := js.Global().Get("Uint8Array").New(len(raw))
	for c := range ch {
		ad.Call("copyTo", u8, map[string]any{"planeIndex": c, "format": "f32-planar"})
		js.CopyBytesToGo(raw, u8)
		for i := range frames {
			out[i*ch+c] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
		}
	}
	onAudio(AudioFrame{
		Samples:    out,
		SampleRate: sampleRate,
		Channels:   ch,
		Timestamp:  ts,
	})
}

func (s *webCaptureSession) startAudioContextFallback(audioTrack js.Value) {
	ctxCtor := js.Global().Get("AudioContext")
	if ctxCtor.Type() != js.TypeFunction {
		ctxCtor = js.Global().Get("webkitAudioContext")
	}
	streamCtor := js.Global().Get("MediaStream")
	if ctxCtor.Type() != js.TypeFunction || streamCtor.Type() != js.TypeFunction {
		return
	}
	var (
		ctx       js.Value
		onProc    js.Func
		committed bool
	)
	defer func() {
		_ = recover()
		if !committed {
			if onProc.Truthy() {
				onProc.Release()
			}
			if ctx.Truthy() && ctx.Get("close").Type() == js.TypeFunction {
				swallowWebPromise(ctx.Call("close"))
			}
		}
	}()
	ctx = ctxCtor.New()
	if ctx.Get("createScriptProcessor").Type() != js.TypeFunction {
		return
	}
	if ctx.Get("state").String() == "suspended" && ctx.Get("resume").Type() == js.TypeFunction {
		swallowWebPromise(ctx.Call("resume"))
	}
	audioStream := streamCtor.New([]any{audioTrack})
	src := ctx.Call("createMediaStreamSource", audioStream)
	proc := ctx.Call("createScriptProcessor", 2048, 2, 2)
	gain := ctx.Call("createGain")
	gain.Get("gain").Set("value", 0)

	onProc = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 || !args[0].Truthy() {
			return nil
		}
		s.mu.Lock()
		if s.stopped || s.finished {
			s.mu.Unlock()
			return nil
		}
		onAudio := s.onAudio
		now := time.Now()
		var ts time.Duration
		if !s.hasFirstAudioTime {
			s.hasFirstAudioTime = true
			s.firstAudioTime = now
		} else {
			ts = now.Sub(s.firstAudioTime)
		}
		s.mu.Unlock()
		if onAudio == nil {
			return nil
		}
		buf := args[0].Get("inputBuffer")
		if !buf.Truthy() {
			return nil
		}
		ch := buf.Get("numberOfChannels").Int()
		frames := buf.Get("length").Int()
		sampleRate := int(math.Round(buf.Get("sampleRate").Float()))
		if ch <= 0 || frames <= 0 || sampleRate <= 0 {
			return nil
		}
		out := make([]float32, frames*ch)
		raw := make([]byte, frames*4)
		for c := range ch {
			f32 := buf.Call("getChannelData", c)
			u8 := js.Global().Get("Uint8Array").New(f32.Get("buffer"), f32.Get("byteOffset"), frames*4)
			js.CopyBytesToGo(raw, u8)
			for i := range frames {
				out[i*ch+c] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
			}
		}
		onAudio(AudioFrame{
			Samples:    out,
			SampleRate: sampleRate,
			Channels:   ch,
			Timestamp:  ts,
		})
		return nil
	})

	proc.Set("onaudioprocess", onProc)
	src.Call("connect", proc)
	proc.Call("connect", gain)
	gain.Call("connect", ctx.Get("destination"))

	s.mu.Lock()
	if s.stopped || s.finished {
		s.mu.Unlock()
		proc.Set("onaudioprocess", js.Null())
		src.Call("disconnect")
		proc.Call("disconnect")
		gain.Call("disconnect")
		return
	}
	committed = true
	s.audioCtx = ctx
	s.audioSource = src
	s.audioProc = proc
	s.audioGain = gain
	s.onAudioProc = onProc
	s.mu.Unlock()
}

func (s *webCaptureSession) stop() {
	s.mu.Lock()
	s.stopped = true
	s.mu.Unlock()
	s.finish(nil)
}

func (s *webCaptureSession) finish(err error) {
	s.mu.Lock()
	if s.finished {
		s.mu.Unlock()
		return
	}
	s.finished = true
	stream := s.stream
	track := s.track
	reader := s.reader
	audioReader := s.audioReader
	audioCtx := s.audioCtx
	audioSource := s.audioSource
	audioProc := s.audioProc
	audioGain := s.audioGain
	onAudioProc := s.onAudioProc
	videoEl := s.videoEl
	intervalID := s.intervalID
	onEnded := s.onEnded
	onTick := s.onTick
	s.stream = js.Undefined()
	s.track = js.Undefined()
	s.reader = js.Undefined()
	s.audioTrack = js.Undefined()
	s.audioReader = js.Undefined()
	s.audioCtx = js.Undefined()
	s.audioSource = js.Undefined()
	s.audioProc = js.Undefined()
	s.audioGain = js.Undefined()
	s.onAudioProc = js.Func{}
	s.videoEl = js.Undefined()
	s.intervalID = js.Undefined()
	s.onEnded = js.Func{}
	s.onTick = js.Func{}
	s.canvas = nil
	done := s.done
	s.mu.Unlock()

	if intervalID.Truthy() {
		js.Global().Call("clearInterval", intervalID)
	}
	if onTick.Truthy() {
		onTick.Release()
	}
	if track.Truthy() && onEnded.Truthy() {
		track.Call("removeEventListener", "ended", onEnded)
	}
	if onEnded.Truthy() {
		onEnded.Release()
	}
	if reader.Truthy() {
		cancelWebReader(reader)
	}
	if audioReader.Truthy() {
		cancelWebReader(audioReader)
	}
	if audioProc.Truthy() {
		audioProc.Set("onaudioprocess", js.Null())
		audioProc.Call("disconnect")
	}
	if onAudioProc.Truthy() {
		onAudioProc.Release()
	}
	if audioSource.Truthy() {
		audioSource.Call("disconnect")
	}
	if audioGain.Truthy() {
		audioGain.Call("disconnect")
	}
	if audioCtx.Truthy() {
		swallowWebPromise(audioCtx.Call("close"))
	}
	if videoEl.Truthy() {
		videoEl.Call("pause")
		videoEl.Set("srcObject", js.Null())
	}
	stopWebStreamTracks(stream)

	if done != nil {
		done(err)
	}
}

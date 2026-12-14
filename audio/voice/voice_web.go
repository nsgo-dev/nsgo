//go:build js && wasm && !nsgominiprogram && !nsgoharmony && !nsgotui && !nsgoandroidhost

package voice

import (
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// webVoiceWorkletJS is an inline AudioWorkletProcessor that owns both capture
// and playback on the same Web Audio render quantum and AudioContext clock.
const webVoiceWorkletJS = `
class NsgoVoiceDuplexProcessor extends AudioWorkletProcessor {
	constructor(options) {
		super();
		const opts = (options && options.processorOptions) || {};
		this.channels = opts.channels === 2 ? 2 : 1;
		this.frameSize = Math.max(128, opts.frameSize || 960);
		this.capCap = Math.max(this.frameSize * 6, 4096);
		this.capRing = new Float32Array(this.capCap * this.channels);
		this.capRead = 0;
		this.capWrite = 0;
		this.capBuffered = 0;

		this.renCap = Math.max(this.frameSize * 6, 4096);
		this.renRing = new Float32Array(this.renCap * this.channels);
		this.renRead = 0;
		this.renWrite = 0;
		this.renBuffered = 0;

		this.running = false;
		this.closed = false;
		this.underruns = 0;
		this.renderedSinceReport = 0;

		this.port.onmessage = (e) => {
			const msg = e.data;
			if (!msg) return;
			if (msg.type === 'render') {
				const src = msg.samples;
				if (!src) return;
				const ch = this.channels;
				const frames = (src.length / ch) | 0;
				const space = this.renCap - this.renBuffered;
				const n = frames < space ? frames : space;
				let wp = this.renWrite;
				const cap = this.renCap;
				for (let i = 0; i < n; i++) {
					const sOff = i * ch;
					const dOff = wp * ch;
					for (let c = 0; c < ch; c++) {
						this.renRing[dOff + c] = src[sOff + c];
					}
					wp++;
					if (wp === cap) wp = 0;
				}
				this.renWrite = wp;
				this.renBuffered += n;
			} else if (msg.type === 'state') {
				this.running = !!msg.running;
				if (!this.running) {
					this.capRead = this.capWrite = this.capBuffered = 0;
					this.renRead = this.renWrite = this.renBuffered = 0;
				}
			} else if (msg.type === 'close') {
				this.running = false;
				this.closed = true;
			}
		};
	}

	process(inputs, outputs) {
		if (this.closed) return false;
		const out = outputs[0];
		const outFrames = (out && out[0]) ? out[0].length : 128;
		if (!this.running) {
			if (out) {
				for (let c = 0; c < out.length; c++) out[c].fill(0);
			}
			return true;
		}
		const ch = this.channels;

		// 1. Capture input into bounded ring buffer (head-drop oldest on overflow).
		const inp = inputs[0];
		if (inp && inp.length > 0 && inp[0]) {
			const inFrames = inp[0].length;
			const cap = this.capCap;
			if (this.capBuffered + inFrames > cap) {
				const drop = this.capBuffered + inFrames - cap;
				this.capRead = (this.capRead + drop) % cap;
				this.capBuffered -= drop;
			}
			let wp = this.capWrite;
			for (let i = 0; i < inFrames; i++) {
				const dOff = wp * ch;
				for (let c = 0; c < ch; c++) {
					const chBuf = inp[c < inp.length ? c : 0];
					this.capRing[dOff + c] = chBuf[i];
				}
				wp++;
				if (wp === cap) wp = 0;
			}
			this.capWrite = wp;
			this.capBuffered += inFrames;
			while (this.capBuffered >= this.frameSize) {
				const block = new Float32Array(this.frameSize * ch);
				let rp = this.capRead;
				for (let i = 0; i < this.frameSize; i++) {
					const sOff = rp * ch;
					const dOff = i * ch;
					for (let c = 0; c < ch; c++) {
						block[dOff + c] = this.capRing[sOff + c];
					}
					rp++;
					if (rp === cap) rp = 0;
				}
				this.capRead = rp;
				this.capBuffered -= this.frameSize;
				this.port.postMessage({ type: 'capture', samples: block }, [block.buffer]);
			}
		}

		// 2. Render playback from bounded ring buffer.
		if (out && out.length > 0 && out[0]) {
			const avail = this.renBuffered < outFrames ? this.renBuffered : outFrames;
			let rp = this.renRead;
			const cap = this.renCap;
			if (ch === 1) {
				const ch0 = out[0];
				for (let i = 0; i < avail; i++) {
					ch0[i] = this.renRing[rp++];
					if (rp === cap) rp = 0;
				}
				if (avail < outFrames) ch0.fill(0, avail);
				for (let c = 1; c < out.length; c++) out[c].set(ch0);
			} else {
				const ch0 = out[0];
				const ch1 = out.length > 1 ? out[1] : null;
				for (let i = 0; i < avail; i++) {
					const sOff = rp * 2;
					ch0[i] = this.renRing[sOff];
					if (ch1) ch1[i] = this.renRing[sOff + 1];
					rp++;
					if (rp === cap) rp = 0;
				}
				if (avail < outFrames) {
					ch0.fill(0, avail);
					if (ch1) ch1.fill(0, avail);
				}
			}
			this.renRead = rp;
			this.renBuffered -= avail;
			this.renderedSinceReport += outFrames;
			if (avail < outFrames) {
				this.underruns++;
			}
			if (this.renderedSinceReport >= this.frameSize || this.renBuffered <= this.frameSize) {
				this.port.postMessage({
					type: 'need_render',
					buffered: this.renBuffered,
					underruns: this.underruns,
				});
				this.renderedSinceReport = 0;
				this.underruns = 0;
			}
		}
		return true;
	}
}
registerProcessor('nsgo-voice-duplex', NsgoVoiceDuplexProcessor);
`

func webMediaDevices() js.Value {
	nav := js.Global().Get("navigator")
	if !nav.Truthy() {
		return js.Undefined()
	}
	return nav.Get("mediaDevices")
}

func webHasDuplexAPI() bool {
	md := webMediaDevices()
	if !md.Truthy() || md.Get("getUserMedia").Type() != js.TypeFunction {
		return false
	}
	g := js.Global()
	return g.Get("AudioContext").Truthy() || g.Get("webkitAudioContext").Truthy()
}

func webTry(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("%v", r)
			}
		}
	}()
	fn()
	return nil
}

func webCatch(p js.Value) {
	if !p.Truthy() || p.Get("then").Type() != js.TypeFunction {
		return
	}
	var onOK, onErr js.Func
	rel := func() {
		onOK.Release()
		onErr.Release()
	}
	onOK = js.FuncOf(func(js.Value, []js.Value) any { rel(); return nil })
	onErr = js.FuncOf(func(js.Value, []js.Value) any { rel(); return nil })
	p.Call("then", onOK, onErr)
}

func webAwait(p js.Value) (js.Value, js.Value) {
	if !p.Truthy() || p.Get("then").Type() != js.TypeFunction {
		return p, js.Undefined()
	}
	type res struct {
		val, err js.Value
	}
	ch := make(chan res, 1)
	var onOK, onErr js.Func
	onOK = js.FuncOf(func(_ js.Value, args []js.Value) any {
		onOK.Release()
		onErr.Release()
		var v js.Value
		if len(args) > 0 {
			v = args[0]
		}
		ch <- res{val: v}
		return nil
	})
	onErr = js.FuncOf(func(_ js.Value, args []js.Value) any {
		onOK.Release()
		onErr.Release()
		var e js.Value
		if len(args) > 0 {
			e = args[0]
		}
		ch <- res{err: e}
		return nil
	})
	p.Call("then", onOK, onErr)
	r := <-ch
	return r.val, r.err
}

func mapWebError(jsErr js.Value) error {
	if !jsErr.Truthy() {
		return ErrUnavailable
	}
	name := ""
	if n := jsErr.Get("name"); n.Type() == js.TypeString {
		name = n.String()
	}
	switch name {
	case "NotAllowedError", "PermissionDeniedError", "SecurityError":
		return ErrDenied
	case "NotFoundError", "OverconstrainedError":
		return ErrNoDevice
	default:
		msg := ""
		if m := jsErr.Get("message"); m.Type() == js.TypeString {
			msg = m.String()
		}
		if msg != "" {
			return fmt.Errorf("%w: %s", ErrUnavailable, msg)
		}
		return ErrUnavailable
	}
}

func stopWebMediaStream(stream js.Value) {
	if !stream.Truthy() || stream.Get("getTracks").Type() != js.TypeFunction {
		return
	}
	tracks := stream.Call("getTracks")
	for i := range tracks.Length() {
		t := tracks.Index(i)
		if t.Truthy() && t.Get("stop").Type() == js.TypeFunction {
			t.Call("stop")
		}
	}
}

func platformSupported() bool { return webHasDuplexAPI() }

type webVoiceSession struct {
	cfg           Config
	fmt           Format
	onInterrupt   func(error)
	onRouteChange func(driver.AudioRouteChange)

	mediaStream js.Value
	ctx         js.Value
	source      js.Value
	duplexNode  js.Value
	workletPort js.Value
	useWorklet  bool

	mu        sync.Mutex
	renderMu  sync.Mutex
	closed    bool
	active    atomic.Bool
	muted     atomic.Bool
	cleanups  []func()
	callbacks []js.Func
	renderBuf []float32
	renderRaw []byte
	chunker   *frameChunker
	stats     voiceStats
}

func platformOpen(cfg Config, onInterrupt func(error), onRouteChange func(driver.AudioRouteChange)) (voiceBackend, error) {
	if !webHasDuplexAPI() {
		return nil, ErrUnsupported
	}
	req := cfg.requestedProcessing()
	audioConstraints := map[string]any{
		"echoCancellation": req.EchoCancellation,
		"noiseSuppression": req.NoiseSuppression,
		"autoGainControl":  req.AutoGainControl,
		"channelCount":     map[string]any{"ideal": cfg.Channels},
		"sampleRate":       map[string]any{"ideal": cfg.SampleRate},
	}
	if cfg.InputDevice != "" {
		audioConstraints["deviceId"] = map[string]any{"exact": cfg.InputDevice}
	}

	mediaStream, jsErr := webAwait(webMediaDevices().Call("getUserMedia", map[string]any{"audio": audioConstraints}))
	if jsErr.Truthy() {
		return nil, mapWebError(jsErr)
	}

	// Read actual browser-negotiated 3A settings from the live audio track.
	actualProc := Processing{}
	tracks := mediaStream.Call("getAudioTracks")
	if tracks.Truthy() && tracks.Length() > 0 {
		t0 := tracks.Index(0)
		if t0.Truthy() && t0.Get("getSettings").Type() == js.TypeFunction {
			settings := t0.Call("getSettings")
			if settings.Truthy() {
				if v := settings.Get("echoCancellation"); v.Type() == js.TypeBoolean {
					actualProc.EchoCancellation = v.Bool()
				}
				if v := settings.Get("noiseSuppression"); v.Type() == js.TypeBoolean {
					actualProc.NoiseSuppression = v.Bool()
				}
				if v := settings.Get("autoGainControl"); v.Type() == js.TypeBoolean {
					actualProc.AutoGainControl = v.Bool()
				}
			}
		}
	}

	g := js.Global()
	ctxCtor := g.Get("AudioContext")
	if !ctxCtor.Truthy() {
		ctxCtor = g.Get("webkitAudioContext")
	}
	var ctx js.Value
	if err := webTry(func() {
		ctx = ctxCtor.New(map[string]any{
			"sampleRate":  cfg.SampleRate,
			"latencyHint": "interactive",
		})
	}); err != nil || !ctx.Truthy() {
		_ = webTry(func() { ctx = ctxCtor.New() })
	}
	if !ctx.Truthy() {
		stopWebMediaStream(mediaStream)
		return nil, ErrUnavailable
	}

	if cfg.OutputDevice != "" {
		if ctx.Get("setSinkId").Type() != js.TypeFunction {
			stopWebMediaStream(mediaStream)
			webCatch(ctx.Call("close"))
			return nil, ErrNoDevice
		}
		_, sinkErr := webAwait(ctx.Call("setSinkId", cfg.OutputDevice))
		if sinkErr.Truthy() {
			stopWebMediaStream(mediaStream)
			webCatch(ctx.Call("close"))
			return nil, ErrNoDevice
		}
	}

	actualRate := int(math.Round(ctx.Get("sampleRate").Float()))
	if actualRate <= 0 {
		actualRate = cfg.SampleRate
	}
	frameSize := frameSizeFor(actualRate, cfg.FrameDuration)

	s := &webVoiceSession{
		cfg:           cfg,
		onInterrupt:   onInterrupt,
		onRouteChange: onRouteChange,
		mediaStream:   mediaStream,
		ctx:           ctx,
		renderBuf:     make([]float32, frameSize*cfg.Channels),
		renderRaw:     make([]byte, frameSize*cfg.Channels*4),
		chunker:       newFrameChunker(frameSize, cfg.Channels),
		fmt: Format{
			SampleRate: actualRate,
			Channels:   cfg.Channels,
			FrameSize:  frameSize,
			Processing: actualProc,
			Backend:    "web-worklet",
		},
	}

	s.source = ctx.Call("createMediaStreamSource", mediaStream)

	// Prefer AudioWorkletNode for low-latency off-main-thread full-duplex PCM.
	if aw := ctx.Get("audioWorklet"); aw.Truthy() && aw.Get("addModule").Type() == js.TypeFunction && g.Get("AudioWorkletNode").Truthy() {
		blob := g.Get("Blob").New([]any{webVoiceWorkletJS}, map[string]any{"type": "application/javascript"})
		blobURL := g.Get("URL").Call("createObjectURL", blob).String()
		_, modErr := webAwait(aw.Call("addModule", blobURL))
		g.Get("URL").Call("revokeObjectURL", blobURL)
		if !modErr.Truthy() {
			var node js.Value
			nodeErr := webTry(func() {
				node = g.Get("AudioWorkletNode").New(ctx, "nsgo-voice-duplex", map[string]any{
					"numberOfInputs":     1,
					"numberOfOutputs":    1,
					"outputChannelCount": []any{cfg.Channels},
					"processorOptions": map[string]any{
						"channels":  cfg.Channels,
						"frameSize": frameSize,
					},
				})
			})
			if nodeErr == nil && node.Truthy() {
				port := node.Get("port")
				onMsg := s.addCB(js.FuncOf(func(_ js.Value, args []js.Value) any {
					if len(args) == 0 || !s.active.Load() {
						return nil
					}
					data := args[0].Get("data")
					if !data.Truthy() {
						return nil
					}
					switch data.Get("type").String() {
					case "capture":
						samples := data.Get("samples")
						if !samples.Truthy() {
							return nil
						}
						n := samples.Get("length").Int()
						if n <= 0 {
							return nil
						}
						raw := make([]byte, n*4)
						u8 := g.Get("Uint8Array").New(samples.Get("buffer"), samples.Get("byteOffset").Int(), n*4)
						js.CopyBytesToGo(raw, u8)
						pcm := make([]float32, n)
						decodeFloat32LE(pcm, raw)
						deliverCapture(s.cfg.OnCapture, pcm, n/s.fmt.Channels, s.fmt.Channels, s.muted.Load(), &s.stats)
					case "need_render":
						if u := data.Get("underruns").Int(); u > 0 {
							s.stats.renderUnderruns.Add(int64(u))
						}
						buffered := data.Get("buffered").Int()
						for buffered < s.fmt.FrameSize*2 && s.active.Load() {
							s.pushWorkletRenderBlock()
							buffered += s.fmt.FrameSize
						}
					}
					return nil
				}))
				port.Set("onmessage", onMsg)
				s.source.Call("connect", node)
				node.Call("connect", ctx.Get("destination"))
				s.duplexNode = node
				s.workletPort = port
				s.useWorklet = true
			}
		}
	}

	// Fallback to ScriptProcessorNode when AudioWorklet is unavailable (e.g. non-secure context).
	if !s.useWorklet {
		if ctx.Get("createScriptProcessor").Type() != js.TypeFunction {
			s.Close()
			return nil, ErrUnsupported
		}
		s.fmt.Backend = "web-script"
		bufSize := 1024
		proc := ctx.Call("createScriptProcessor", bufSize, cfg.Channels, cfg.Channels)
		onAudio := s.addCB(js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) == 0 || !s.active.Load() {
				return nil
			}
			ev := args[0]
			inBuf := ev.Get("inputBuffer")
			outBuf := ev.Get("outputBuffer")
			frames := inBuf.Get("length").Int()
			ch := s.fmt.Channels
			if frames > 0 {
				interleaved := make([]float32, frames*ch)
				for c := range ch {
					srcIdx := min(c, inBuf.Get("numberOfChannels").Int()-1)
					chData := inBuf.Call("getChannelData", srcIdx)
					raw := make([]byte, frames*4)
					u8 := g.Get("Uint8Array").New(chData.Get("buffer"), chData.Get("byteOffset").Int(), frames*4)
					js.CopyBytesToGo(raw, u8)
					tmp := make([]float32, frames)
					decodeFloat32LE(tmp, raw)
					for i := range frames {
						interleaved[i*ch+c] = tmp[i]
					}
				}
				muted := s.muted.Load()
				s.chunker.push(interleaved, func(block []float32) {
					deliverCapture(s.cfg.OnCapture, block, len(block)/ch, ch, muted, &s.stats)
				})

				ren := make([]float32, frames*ch)
				renderInto(s.cfg.OnRender, ren, frames, ch, &s.stats)
				outChs := outBuf.Get("numberOfChannels").Int()
				for c := range outChs {
					srcCh := min(c, ch-1)
					chOut := make([]float32, frames)
					for i := range frames {
						chOut[i] = ren[i*ch+srcCh]
					}
					rawOut := make([]byte, frames*4)
					encodeFloat32LE(rawOut, chOut)
					dst := outBuf.Call("getChannelData", c)
					u8 := g.Get("Uint8Array").New(dst.Get("buffer"), dst.Get("byteOffset").Int(), frames*4)
					js.CopyBytesToJS(u8, rawOut)
				}
			}
			return nil
		}))
		proc.Set("onaudioprocess", onAudio)
		s.source.Call("connect", proc)
		proc.Call("connect", ctx.Get("destination"))
		s.duplexNode = proc
	}

	// Keep AudioContext suspended until Start() is called.
	if ctx.Get("suspend").Type() == js.TypeFunction {
		webCatch(ctx.Call("suspend"))
	}

	// Monitor AudioContext interruptions, MediaStreamTrack ended, and device changes.
	onStateChange := s.addCB(js.FuncOf(func(_ js.Value, _ []js.Value) any {
		if !s.active.Load() {
			return nil
		}
		st := ctx.Get("state").String()
		if st == "interrupted" || st == "closed" {
			s.Pause()
			if s.onInterrupt != nil {
				s.onInterrupt(ErrInterrupted)
			}
		}
		return nil
	}))
	ctx.Call("addEventListener", "statechange", onStateChange)
	s.cleanups = append(s.cleanups, func() { ctx.Call("removeEventListener", "statechange", onStateChange) })

	for i := range tracks.Length() {
		track := tracks.Index(i)
		onEnded := s.addCB(js.FuncOf(func(_ js.Value, _ []js.Value) any {
			wasActive := s.active.Load()
			s.Pause()
			if wasActive && s.onInterrupt != nil {
				s.onInterrupt(ErrInterrupted)
			}
			return nil
		}))
		track.Call("addEventListener", "ended", onEnded)
		s.cleanups = append(s.cleanups, func() { track.Call("removeEventListener", "ended", onEnded) })
	}

	md := webMediaDevices()
	if md.Truthy() && md.Get("addEventListener").Type() == js.TypeFunction {
		onDevChange := s.addCB(js.FuncOf(func(_ js.Value, _ []js.Value) any {
			if s.onRouteChange != nil {
				s.onRouteChange(driver.AudioRouteNewDevice)
			}
			return nil
		}))
		md.Call("addEventListener", "devicechange", onDevChange)
		s.cleanups = append(s.cleanups, func() { md.Call("removeEventListener", "devicechange", onDevChange) })
	}

	baseLat := 0.0
	if v := ctx.Get("baseLatency"); v.Type() == js.TypeNumber {
		baseLat += v.Float()
	}
	if v := ctx.Get("outputLatency"); v.Type() == js.TypeNumber {
		baseLat += v.Float()
	}
	if baseLat > 0 {
		s.stats.latencyNanos.Store(int64(baseLat * float64(time.Second)))
	}
	return s, nil
}

func (s *webVoiceSession) addCB(fn js.Func) js.Func {
	s.callbacks = append(s.callbacks, fn)
	return fn
}

func (s *webVoiceSession) pushWorkletRenderBlock() {
	s.renderMu.Lock()
	defer s.renderMu.Unlock()
	if !s.workletPort.Truthy() {
		return
	}
	renderInto(s.cfg.OnRender, s.renderBuf, s.fmt.FrameSize, s.fmt.Channels, &s.stats)
	encodeFloat32LE(s.renderRaw, s.renderBuf)
	g := js.Global()
	ab := g.Get("ArrayBuffer").New(len(s.renderRaw))
	u8 := g.Get("Uint8Array").New(ab)
	js.CopyBytesToJS(u8, s.renderRaw)
	f32 := g.Get("Float32Array").New(ab)
	s.workletPort.Call("postMessage", map[string]any{"type": "render", "samples": f32}, []any{ab})
}

func (s *webVoiceSession) Start() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrClosed
	}
	if s.active.Load() {
		s.mu.Unlock()
		return nil
	}
	ctx := s.ctx
	s.mu.Unlock()

	if ctx.Truthy() && ctx.Get("resume").Type() == js.TypeFunction {
		_, errVal := webAwait(ctx.Call("resume"))
		if errVal.Truthy() {
			return mapWebError(errVal)
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	if s.active.Load() {
		return nil
	}
	s.chunker.reset()
	if s.useWorklet && s.workletPort.Truthy() {
		// Prime 2 blocks before enabling processing so the first audio quantum
		// has buffered samples and OnRender cannot race with need_render.
		s.pushWorkletRenderBlock()
		s.pushWorkletRenderBlock()
		s.active.Store(true)
		s.workletPort.Call("postMessage", map[string]any{"type": "state", "running": true})
	} else {
		s.active.Store(true)
	}
	return nil
}

func (s *webVoiceSession) Pause() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || !s.active.Swap(false) {
		return
	}
	if s.useWorklet && s.workletPort.Truthy() {
		s.workletPort.Call("postMessage", map[string]any{"type": "state", "running": false})
	}
	if s.ctx.Truthy() && s.ctx.Get("suspend").Type() == js.TypeFunction {
		webCatch(s.ctx.Call("suspend"))
	}
	s.chunker.reset()
}

func (s *webVoiceSession) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.active.Store(false)
	cleanups := s.cleanups
	s.cleanups = nil
	callbacks := s.callbacks
	s.callbacks = nil
	s.mu.Unlock()

	for _, fn := range cleanups {
		fn()
	}
	if s.workletPort.Truthy() {
		s.workletPort.Call("postMessage", map[string]any{"type": "close"})
		s.workletPort.Set("onmessage", js.Null())
	}
	if s.duplexNode.Truthy() {
		if s.duplexNode.Get("onaudioprocess").Type() == js.TypeFunction {
			s.duplexNode.Set("onaudioprocess", js.Null())
		}
		_ = webTry(func() { s.duplexNode.Call("disconnect") })
	}
	if s.source.Truthy() {
		_ = webTry(func() { s.source.Call("disconnect") })
	}
	stopWebMediaStream(s.mediaStream)
	if s.ctx.Truthy() && s.ctx.Get("close").Type() == js.TypeFunction {
		webCatch(s.ctx.Call("close"))
	}
	for _, cb := range callbacks {
		cb.Release()
	}
}

func (s *webVoiceSession) Format() Format                   { return s.fmt }
func (s *webVoiceSession) SetMuted(muted bool)              { s.muted.Store(muted) }
func (s *webVoiceSession) Muted() bool                      { return s.muted.Load() }
func (s *webVoiceSession) SetOutputRoute(OutputRoute) error { return ErrRouteUnsupported }
func (s *webVoiceSession) Stats() Stats                     { return s.stats.snapshot() }

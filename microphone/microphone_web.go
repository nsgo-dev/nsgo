//go:build js && wasm && !nsgominiprogram && !nsgoharmony

package microphone

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"syscall/js"
)

const webMicWorkletJS = `
class NsgoMicCaptureProcessor extends AudioWorkletProcessor {
	constructor(options) {
		super();
		const opts = (options && options.processorOptions) || {};
		this.chunkFrames = Math.max(128, opts.chunkFrames || 512);
		this.cap = Math.max(this.chunkFrames * 8, 4096);
		this.ring = new Float32Array(this.cap);
		this.readPos = 0;
		this.writePos = 0;
		this.buffered = 0;
		this.closed = false;
		this.port.onmessage = (e) => {
			if (e.data && e.data.type === 'close') {
				this.closed = true;
			}
		};
	}

	process(inputs) {
		if (this.closed) return false;
		const input = inputs[0];
		if (!input || input.length === 0 || !input[0]) return true;
		const src = input[0];
		const n = src.length;
		const cap = this.cap;
		// Bounded ring buffer: drop oldest samples on overflow so latency stays bounded.
		if (n >= cap) {
			const tail = src.subarray(n - cap);
			this.ring.set(tail, 0);
			this.readPos = 0;
			this.writePos = 0;
			this.buffered = cap;
		} else {
			if (this.buffered + n > cap) {
				const drop = this.buffered + n - cap;
				this.readPos = (this.readPos + drop) % cap;
				this.buffered -= drop;
			}
			let wp = this.writePos;
			for (let i = 0; i < n; i++) {
				this.ring[wp++] = src[i];
				if (wp === cap) wp = 0;
			}
			this.writePos = wp;
			this.buffered += n;
		}
		while (this.buffered >= this.chunkFrames) {
			const out = new Float32Array(this.chunkFrames);
			let rp = this.readPos;
			for (let i = 0; i < this.chunkFrames; i++) {
				out[i] = this.ring[rp++];
				if (rp === cap) rp = 0;
			}
			this.readPos = rp;
			this.buffered -= this.chunkFrames;
			this.port.postMessage(out, [out.buffer]);
		}
		return true;
	}
}
registerProcessor('nsgo-mic-capture', NsgoMicCaptureProcessor);
`

var webMicState struct {
	permOnce sync.Once
	allowed  atomic.Bool
	watchFn  js.Func
}

func webMediaDevices() js.Value {
	nav := js.Global().Get("navigator")
	if !nav.Truthy() {
		return js.Undefined()
	}
	return nav.Get("mediaDevices")
}

func webHasGetUserMedia() bool {
	md := webMediaDevices()
	return md.Truthy() && md.Get("getUserMedia").Type() == js.TypeFunction
}

func watchWebMicPermission() {
	webMicState.permOnce.Do(func() {
		nav := js.Global().Get("navigator")
		if !nav.Truthy() {
			return
		}
		perms := nav.Get("permissions")
		if !perms.Truthy() || perms.Get("query").Type() != js.TypeFunction {
			return
		}
		p := perms.Call("query", map[string]any{"name": "microphone"})
		if !p.Truthy() || p.Get("then").Type() != js.TypeFunction {
			return
		}
		var onResolve, onReject js.Func
		onResolve = js.FuncOf(func(_ js.Value, args []js.Value) any {
			onResolve.Release()
			onReject.Release()
			if len(args) > 0 && args[0].Truthy() {
				status := args[0]
				webMicState.allowed.Store(status.Get("state").String() == "granted")
				onChange := js.FuncOf(func(_ js.Value, _ []js.Value) any {
					webMicState.allowed.Store(status.Get("state").String() == "granted")
					return nil
				})
				status.Set("onchange", onChange)
			}
			return nil
		})
		onReject = js.FuncOf(func(_ js.Value, _ []js.Value) any {
			onResolve.Release()
			onReject.Release()
			return nil
		})
		p.Call("then", onResolve, onReject)
	})
}

func jsTry(fn func()) (err error) {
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

func catchWebPromise(p js.Value) {
	if !p.Truthy() || p.Get("then").Type() != js.TypeFunction {
		return
	}
	var onOK, onErr js.Func
	release := func() {
		onOK.Release()
		onErr.Release()
	}
	onOK = js.FuncOf(func(js.Value, []js.Value) any { release(); return nil })
	onErr = js.FuncOf(func(js.Value, []js.Value) any { release(); return nil })
	p.Call("then", onOK, onErr)
}

func awaitPromise(p js.Value) (js.Value, js.Value) {
	if !p.Truthy() || p.Get("then").Type() != js.TypeFunction {
		return p, js.Undefined()
	}
	type result struct {
		val js.Value
		err js.Value
	}
	ch := make(chan result, 1)
	var onOK, onErr js.Func
	onOK = js.FuncOf(func(_ js.Value, args []js.Value) any {
		onOK.Release()
		onErr.Release()
		var v js.Value
		if len(args) > 0 {
			v = args[0]
		}
		ch <- result{val: v}
		return nil
	})
	onErr = js.FuncOf(func(_ js.Value, args []js.Value) any {
		onOK.Release()
		onErr.Release()
		var e js.Value
		if len(args) > 0 {
			e = args[0]
		}
		ch <- result{err: e}
		return nil
	})
	p.Call("then", onOK, onErr)
	r := <-ch
	return r.val, r.err
}

func mapWebMediaError(jsErr js.Value) error {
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
	case "NotReadableError", "AbortError":
		return ErrUnavailable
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

func stopMediaStream(stream js.Value) {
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

// Supported says this browser exposes navigator.mediaDevices.getUserMedia.
func Supported() bool {
	if reachable() {
		return recorderSupported()
	}
	watchWebMicPermission()
	return webHasGetUserMedia()
}

// Allowed reports whether microphone permission is currently granted in the browser.
func Allowed() bool {
	if reachable() {
		return recorderAllowed()
	}
	watchWebMicPermission()
	return webHasGetUserMedia() && webMicState.allowed.Load()
}

// Authorize requests microphone access via navigator.mediaDevices.getUserMedia,
// immediately releasing the probe tracks once permission is granted.
func Authorize() error {
	if reachable() {
		return recorderAuthorize()
	}
	if !webHasGetUserMedia() {
		return ErrUnsupported
	}
	stream, jsErr := awaitPromise(webMediaDevices().Call("getUserMedia", map[string]any{"audio": true}))
	if jsErr.Truthy() {
		err := mapWebMediaError(jsErr)
		if errors.Is(err, ErrDenied) {
			webMicState.allowed.Store(false)
		}
		return err
	}
	stopMediaStream(stream)
	webMicState.allowed.Store(true)
	return nil
}

// systemDevices enumerates browser audioinput devices via navigator.mediaDevices.enumerateDevices.
func systemDevices() []Device {
	md := webMediaDevices()
	if !md.Truthy() || md.Get("enumerateDevices").Type() != js.TypeFunction {
		return nil
	}
	list, jsErr := awaitPromise(md.Call("enumerateDevices"))
	if jsErr.Truthy() || !list.Truthy() {
		return nil
	}
	type rawDev struct {
		id      string
		label   string
		groupID string
	}
	var all []rawDev
	var defaultGroup string
	var hasRealID bool
	for i := range list.Length() {
		item := list.Index(i)
		if !item.Truthy() || item.Get("kind").String() != "audioinput" {
			continue
		}
		id := item.Get("deviceId").String()
		label := item.Get("label").String()
		group := item.Get("groupId").String()
		if id == "default" {
			defaultGroup = group
		} else if id != "" && id != "communications" {
			hasRealID = true
		}
		all = append(all, rawDev{id: id, label: label, groupID: group})
	}
	var devices []Device
	defaultMarked := false
	for _, r := range all {
		if r.id == "" {
			continue
		}
		if hasRealID && (r.id == "default" || r.id == "communications") {
			continue
		}
		name := r.label
		if name == "" {
			name = fmt.Sprintf("Microphone %d", len(devices)+1)
		}
		isDef := !defaultMarked && (r.id == "default" || (defaultGroup != "" && r.groupID == defaultGroup))
		if isDef {
			defaultMarked = true
		}
		devices = append(devices, Device{ID: r.id, Name: name, Default: isDef})
	}
	if len(devices) > 0 && !defaultMarked {
		devices[0].Default = true
	}
	return devices
}

// watchSystemDevices subscribes to navigator.mediaDevices' devicechange event.
func watchSystemDevices() {
	md := webMediaDevices()
	if !md.Truthy() || md.Get("addEventListener").Type() != js.TypeFunction {
		return
	}
	webMicState.watchFn = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		if !reachable() {
			devicesChanged()
		}
		return nil
	})
	md.Call("addEventListener", "devicechange", webMicState.watchFn)
}

// CaptureFrom streams bounded 16-bit mono PCM at rate hertz from the browser's
// microphone using getUserMedia and an AudioWorkletProcessor (falling back to
// ScriptProcessorNode when AudioWorklet is unavailable).
func CaptureFrom(device string, rate int, samples func([]int16)) (*Stream, error) {
	if reachable() {
		return recorderCapture(device, rate, samples)
	}
	if rate <= 0 {
		return nil, errors.New("microphone: sample rate must be positive")
	}
	if !webHasGetUserMedia() {
		return nil, ErrUnsupported
	}
	if device != "" && !hasDevice(device) {
		return nil, ErrNoDevice
	}

	audioConstraint := any(true)
	if device != "" {
		audioConstraint = map[string]any{"deviceId": map[string]any{"exact": device}}
	}
	mediaStream, jsErr := awaitPromise(webMediaDevices().Call("getUserMedia", map[string]any{"audio": audioConstraint}))
	if jsErr.Truthy() {
		err := mapWebMediaError(jsErr)
		if errors.Is(err, ErrDenied) {
			webMicState.allowed.Store(false)
		}
		return nil, err
	}
	webMicState.allowed.Store(true)

	g := js.Global()
	ctxCtor := g.Get("AudioContext")
	if !ctxCtor.Truthy() {
		ctxCtor = g.Get("webkitAudioContext")
	}
	if !ctxCtor.Truthy() {
		stopMediaStream(mediaStream)
		return nil, ErrUnsupported
	}
	var ctx js.Value
	if err := jsTry(func() { ctx = ctxCtor.New(map[string]any{"sampleRate": rate}) }); err != nil || !ctx.Truthy() {
		_ = jsTry(func() { ctx = ctxCtor.New() })
	}
	if !ctx.Truthy() {
		stopMediaStream(mediaStream)
		return nil, ErrUnsupported
	}
	if ctx.Get("resume").Type() == js.TypeFunction {
		_, _ = awaitPromise(ctx.Call("resume"))
	}
	actualRate := int(math.Round(ctx.Get("sampleRate").Float()))
	if actualRate <= 0 {
		actualRate = rate
	}

	source := ctx.Call("createMediaStreamSource", mediaStream)
	silentGain := ctx.Call("createGain")
	silentGain.Get("gain").Set("value", 0)
	silentGain.Call("connect", ctx.Get("destination"))

	ended := make(chan struct{})
	delivered := make(chan struct{})
	queue := make(chan []float32, captureQueueCapacity)
	var stopped atomic.Bool
	endOnce := sync.OnceFunc(func() { close(ended) })

	enqueueFloat := func(f32 []float32) {
		if stopped.Load() || len(f32) == 0 {
			return
		}
		select {
		case queue <- f32:
		default:
			select {
			case <-queue:
			default:
			}
			select {
			case queue <- f32:
			default:
			}
		}
	}

	var (
		captureNode js.Value
		workletPort js.Value
		callbacks   []js.Func
		blobURL     string
	)
	addCB := func(fn js.Func) js.Func {
		callbacks = append(callbacks, fn)
		return fn
	}

	// Prefer AudioWorkletNode; fall back to ScriptProcessorNode when unavailable.
	useWorklet := false
	if aw := ctx.Get("audioWorklet"); aw.Truthy() && aw.Get("addModule").Type() == js.TypeFunction && g.Get("AudioWorkletNode").Truthy() {
		blob := g.Get("Blob").New([]any{webMicWorkletJS}, map[string]any{"type": "application/javascript"})
		blobURL = g.Get("URL").Call("createObjectURL", blob).String()
		_, modErr := awaitPromise(aw.Call("addModule", blobURL))
		g.Get("URL").Call("revokeObjectURL", blobURL)
		blobURL = ""
		if !modErr.Truthy() {
			chunkFrames := max(256, actualRate/50)
			var node js.Value
			nodeErr := jsTry(func() {
				node = g.Get("AudioWorkletNode").New(ctx, "nsgo-mic-capture", map[string]any{
					"numberOfInputs":   1,
					"numberOfOutputs":  1,
					"channelCount":     1,
					"processorOptions": map[string]any{"chunkFrames": chunkFrames},
				})
			})
			if nodeErr == nil && node.Truthy() {
				port := node.Get("port")
				onMsg := addCB(js.FuncOf(func(_ js.Value, args []js.Value) any {
					if stopped.Load() || len(args) == 0 {
						return nil
					}
					data := args[0].Get("data")
					if !data.Truthy() {
						return nil
					}
					n := data.Get("length").Int()
					if n <= 0 {
						return nil
					}
					byteLen := n * 4
					raw := make([]byte, byteLen)
					u8 := g.Get("Uint8Array").New(data.Get("buffer"), data.Get("byteOffset").Int(), byteLen)
					js.CopyBytesToGo(raw, u8)
					f32 := make([]float32, n)
					for i := range n {
						f32[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
					}
					enqueueFloat(f32)
					return nil
				}))
				port.Set("onmessage", onMsg)
				source.Call("connect", node)
				node.Call("connect", silentGain)
				captureNode = node
				workletPort = port
				useWorklet = true
			}
		}
	}

	if !useWorklet {
		if ctx.Get("createScriptProcessor").Type() != js.TypeFunction {
			stopMediaStream(mediaStream)
			if ctx.Get("close").Type() == js.TypeFunction {
				catchWebPromise(ctx.Call("close"))
			}
			return nil, ErrUnsupported
		}
		proc := ctx.Call("createScriptProcessor", 1024, 1, 1)
		onAudio := addCB(js.FuncOf(func(_ js.Value, args []js.Value) any {
			if stopped.Load() || len(args) == 0 {
				return nil
			}
			ch0 := args[0].Get("inputBuffer").Call("getChannelData", 0)
			n := ch0.Get("length").Int()
			if n <= 0 {
				return nil
			}
			byteLen := n * 4
			raw := make([]byte, byteLen)
			u8 := g.Get("Uint8Array").New(ch0.Get("buffer"), ch0.Get("byteOffset").Int(), byteLen)
			js.CopyBytesToGo(raw, u8)
			f32 := make([]float32, n)
			for i := range n {
				f32[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
			}
			enqueueFloat(f32)
			return nil
		}))
		proc.Set("onaudioprocess", onAudio)
		source.Call("connect", proc)
		proc.Call("connect", silentGain)
		captureNode = proc
	}

	// End stream if browser track ends (device unplugged or permission revoked).
	var trackCleanups []func()
	tracks := mediaStream.Call("getAudioTracks")
	for i := range tracks.Length() {
		track := tracks.Index(i)
		onEnded := addCB(js.FuncOf(func(_ js.Value, _ []js.Value) any {
			endOnce()
			return nil
		}))
		track.Call("addEventListener", "ended", onEnded)
		trackCleanups = append(trackCleanups, func() {
			track.Call("removeEventListener", "ended", onEnded)
		})
	}

	var conv *pcmConverter
	if actualRate != rate {
		conv = newPCMConverter(waveFormat{
			encoding:      pcmFloat32,
			channels:      1,
			sampleRate:    actualRate,
			bitsPerSample: 32,
			blockAlign:    4,
		}, rate, 1)
	}

	go func() {
		defer close(delivered)
		var raw []byte
		for {
			select {
			case f32 := <-queue:
				if stopped.Load() || samples == nil || len(f32) == 0 {
					continue
				}
				if conv != nil {
					need := len(f32) * 4
					if cap(raw) < need {
						raw = make([]byte, need)
					} else {
						raw = raw[:need]
					}
					for i, v := range f32 {
						binary.LittleEndian.PutUint32(raw[4*i:], math.Float32bits(v))
					}
					if out := conv.convert(raw, len(f32), false); len(out) > 0 && !stopped.Load() {
						samples(out)
					}
				} else {
					out := make([]int16, len(f32))
					for i, v := range f32 {
						if v >= 1 {
							out[i] = math.MaxInt16
						} else if v <= -1 {
							out[i] = math.MinInt16
						} else {
							out[i] = int16(math.Round(float64(v) * 32767))
						}
					}
					if !stopped.Load() {
						samples(out)
					}
				}
			case <-ended:
				return
			}
		}
	}()

	stop := sync.OnceFunc(func() {
		stopped.Store(true)
		endOnce()
		for _, fn := range trackCleanups {
			fn()
		}
		if workletPort.Truthy() {
			workletPort.Call("postMessage", map[string]any{"type": "close"})
			workletPort.Set("onmessage", js.Null())
		}
		if captureNode.Truthy() {
			if captureNode.Get("onaudioprocess").Type() == js.TypeFunction {
				captureNode.Set("onaudioprocess", js.Null())
			}
			captureNode.Call("disconnect")
		}
		source.Call("disconnect")
		silentGain.Call("disconnect")
		stopMediaStream(mediaStream)
		if ctx.Get("close").Type() == js.TypeFunction {
			catchWebPromise(ctx.Call("close"))
		}
		<-delivered
		for _, cb := range callbacks {
			cb.Release()
		}
	})
	return &Stream{stop: stop, ended: ended}, nil
}

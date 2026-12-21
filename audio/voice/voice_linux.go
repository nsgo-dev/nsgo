//go:build linux && !android && !nsgotui && !nsgoandroidhost

package voice

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"structs"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

const (
	paSampleFloat32LE = 5

	paContextReady      = 4
	paContextFailed     = 5
	paContextTerminated = 6

	paStreamReady      = 2
	paStreamFailed     = 3
	paStreamTerminated = 4

	paOperationRunning = 0

	paStreamStartCorked   = 0x0001
	paStreamAdjustLatency = 0x2000
	paSeekRelative        = 0

	paSubMaskSink   = 0x0001
	paSubMaskSource = 0x0002
	paSubMaskServer = 0x0080

	paSubEventFacilityMask = 0x000F
	paSubEventTypeMask     = 0x0030
	paSubEventNew          = 0x0000
	paSubEventChange       = 0x0010
	paSubEventRemove       = 0x0020

	gstStateNull    = 1
	gstStateReady   = 2
	gstStatePaused  = 3
	gstStatePlaying = 4
)

type paSampleSpec struct {
	_        structs.HostLayout
	format   int32
	rate     uint32
	channels uint8
	_        [3]byte
}

type paBufferAttr struct {
	_         structs.HostLayout
	maxlength uint32
	tlength   uint32
	prebuf    uint32
	minreq    uint32
	fragsize  uint32
}

type paDeviceInfoPrefix struct {
	_           structs.HostLayout
	name        *byte
	index       uint32
	description *byte
}

type pulseVoiceOps struct {
	notifyCB uintptr
	ioCB     uintptr
	listCB   uintptr
	subCB    uintptr
}

var pulseVoice struct {
	once sync.Once
	ok   bool
	ops  pulseVoiceOps
}

type pulseDevEnum struct {
	ml    uintptr
	names []string
	done  bool
}

var (
	pulseEnumNext atomic.Uintptr
	pulseEnums    sync.Map // uintptr -> *pulseDevEnum
	pulseSubNext  atomic.Uintptr
	pulseSubs     sync.Map // uintptr -> *pulseVoiceSession
)

// bindSym finds sym in lib and stores its address in addr, the field of
// ffi.Sym its declaration calls through.
func bindSym(lib uintptr, addr *uintptr, sym string) bool {
	a, err := purego.Dlsym(lib, sym)
	if err != nil {
		return false
	}
	*addr = a
	return true
}

func cstr(s string) *byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

func goString(p *byte) string {
	if p == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), uintptr(n))) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func loadPulseVoice() bool {
	pulseVoice.once.Do(func() {
		lib, err := purego.Dlopen("libpulse.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err != nil {
			return
		}
		o := &pulseVoice.ops
		ok := bindSym(lib, &ffi.Sym.PaThreadedMainloopNew, "pa_threaded_mainloop_new") &&
			bindSym(lib, &ffi.Sym.PaThreadedMainloopFree, "pa_threaded_mainloop_free") &&
			bindSym(lib, &ffi.Sym.PaThreadedMainloopStart, "pa_threaded_mainloop_start") &&
			bindSym(lib, &ffi.Sym.PaThreadedMainloopStop, "pa_threaded_mainloop_stop") &&
			bindSym(lib, &ffi.Sym.PaThreadedMainloopLock, "pa_threaded_mainloop_lock") &&
			bindSym(lib, &ffi.Sym.PaThreadedMainloopUnlock, "pa_threaded_mainloop_unlock") &&
			bindSym(lib, &ffi.Sym.PaThreadedMainloopWait, "pa_threaded_mainloop_wait") &&
			bindSym(lib, &ffi.Sym.PaThreadedMainloopSignal, "pa_threaded_mainloop_signal") &&
			bindSym(lib, &ffi.Sym.PaThreadedMainloopGetApi, "pa_threaded_mainloop_get_api") &&
			bindSym(lib, &ffi.Sym.PaContextNew, "pa_context_new") &&
			bindSym(lib, &ffi.Sym.PaContextUnref, "pa_context_unref") &&
			bindSym(lib, &ffi.Sym.PaContextSetStateCallback, "pa_context_set_state_callback") &&
			bindSym(lib, &ffi.Sym.PaContextConnect, "pa_context_connect") &&
			bindSym(lib, &ffi.Sym.PaContextDisconnect, "pa_context_disconnect") &&
			bindSym(lib, &ffi.Sym.PaContextGetState, "pa_context_get_state") &&
			bindSym(lib, &ffi.Sym.PaContextSubscribe, "pa_context_subscribe") &&
			bindSym(lib, &ffi.Sym.PaContextSetSubscribeCallback, "pa_context_set_subscribe_callback") &&
			bindSym(lib, &ffi.Sym.PaContextGetSourceInfoList, "pa_context_get_source_info_list") &&
			bindSym(lib, &ffi.Sym.PaContextGetSinkInfoList, "pa_context_get_sink_info_list") &&
			bindSym(lib, &ffi.Sym.PaOperationUnref, "pa_operation_unref") &&
			bindSym(lib, &ffi.Sym.PaStreamNew, "pa_stream_new") &&
			bindSym(lib, &ffi.Sym.PaStreamUnref, "pa_stream_unref") &&
			bindSym(lib, &ffi.Sym.PaStreamSetStateCallback, "pa_stream_set_state_callback") &&
			bindSym(lib, &ffi.Sym.PaStreamSetReadCallback, "pa_stream_set_read_callback") &&
			bindSym(lib, &ffi.Sym.PaStreamSetWriteCallback, "pa_stream_set_write_callback") &&
			bindSym(lib, &ffi.Sym.PaStreamConnectRecord, "pa_stream_connect_record") &&
			bindSym(lib, &ffi.Sym.PaStreamConnectPlayback, "pa_stream_connect_playback") &&
			bindSym(lib, &ffi.Sym.PaStreamDisconnect, "pa_stream_disconnect") &&
			bindSym(lib, &ffi.Sym.PaStreamGetState, "pa_stream_get_state") &&
			bindSym(lib, &ffi.Sym.PaStreamPeek, "pa_stream_peek") &&
			bindSym(lib, &ffi.Sym.PaStreamDrop, "pa_stream_drop") &&
			bindSym(lib, &ffi.Sym.PaStreamWritableSize, "pa_stream_writable_size") &&
			bindSym(lib, &ffi.Sym.PaStreamWrite, "pa_stream_write") &&
			bindSym(lib, &ffi.Sym.PaStreamCork, "pa_stream_cork")
		if !ok {
			return
		}
		o.notifyCB = ffi.VoicePulseNotify(func(_, ml uintptr) {
			ffi.PaThreadedMainloopSignal(ml, 0)
		})
		o.ioCB = ffi.VoicePulseIO(func(_, _, ml uintptr) {
			ffi.PaThreadedMainloopSignal(ml, 0)
		})
		o.listCB = ffi.VoicePulseDevice(func(_ uintptr, p unsafe.Pointer, eol int32, id uintptr) {
			info := (*paDeviceInfoPrefix)(p)
			v, ok := pulseEnums.Load(id)
			if !ok {
				return
			}
			en := v.(*pulseDevEnum)
			if eol != 0 {
				en.done = true
				ffi.PaThreadedMainloopSignal(en.ml, 0)
				return
			}
			if info != nil && info.name != nil {
				en.names = append(en.names, goString(info.name))
			}
		})
		o.subCB = ffi.VoicePulseSubscribe(func(_ uintptr, evType uint32, _ uint32, id uintptr) {
			v, ok := pulseSubs.Load(id)
			if !ok {
				return
			}
			s := v.(*pulseVoiceSession)
			if evType&paSubEventTypeMask == paSubEventRemove {
				go s.notifyRouteChange(driver.AudioRouteDeviceUnavailable)
			} else {
				go s.notifyRouteChange(driver.AudioRouteNewDevice)
			}
		})
		pulseVoice.ok = true
	})
	return pulseVoice.ok
}

// GStreamer webrtcechoprobe + webrtcdsp bindings (optional OS 3A path on Linux).
var gstVoice struct {
	once        sync.Once
	ok          bool
	hasWebRTC3A bool
}

func loadGstVoice() bool {
	gstVoice.once.Do(func() {
		gstLib, err := purego.Dlopen("libgstreamer-1.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		appLib, err := purego.Dlopen("libgstapp-1.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		glibLib, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		ok := bindSym(gstLib, &ffi.Sym.GstInitCheck, "gst_init_check") &&
			bindSym(gstLib, &ffi.Sym.GstElementFactoryFind, "gst_element_factory_find") &&
			bindSym(gstLib, &ffi.Sym.GstParseLaunch, "gst_parse_launch") &&
			bindSym(gstLib, &ffi.Sym.GstBinGetByName, "gst_bin_get_by_name") &&
			bindSym(gstLib, &ffi.Sym.GstElementSetState, "gst_element_set_state") &&
			bindSym(gstLib, &ffi.Sym.GstObjectUnref, "gst_object_unref") &&
			bindSym(gstLib, &ffi.Sym.GstMiniObjectUnref, "gst_mini_object_unref") &&
			bindSym(gstLib, &ffi.Sym.GstBufferNewAllocate, "gst_buffer_new_allocate") &&
			bindSym(gstLib, &ffi.Sym.GstBufferFill, "gst_buffer_fill") &&
			bindSym(gstLib, &ffi.Sym.GstBufferGetSize, "gst_buffer_get_size") &&
			bindSym(gstLib, &ffi.Sym.GstBufferExtract, "gst_buffer_extract") &&
			bindSym(gstLib, &ffi.Sym.GstSampleGetBuffer, "gst_sample_get_buffer") &&
			bindSym(appLib, &ffi.Sym.GstAppSrcPushBuffer, "gst_app_src_push_buffer") &&
			bindSym(appLib, &ffi.Sym.GstAppSinkTryPullSample, "gst_app_sink_try_pull_sample") &&
			bindSym(glibLib, &ffi.Sym.GErrorFree, "g_error_free")
		if !ok {
			return
		}
		if ffi.GstInitCheck(0, 0, nil) == 0 {
			return
		}
		gstVoice.ok = true
		dsp := ffi.GstElementFactoryFind(cstr("webrtcdsp"))
		probe := ffi.GstElementFactoryFind(cstr("webrtcechoprobe"))
		if dsp != 0 {
			ffi.GstObjectUnref(dsp)
		}
		if probe != 0 {
			ffi.GstObjectUnref(probe)
		}
		gstVoice.hasWebRTC3A = dsp != 0 && probe != 0
	})
	return gstVoice.ok
}

func platformSupported() bool {
	return loadPulseVoice() || loadGstVoice()
}

func platformOpen(cfg Config, onInterrupt func(error), onRouteChange func(driver.AudioRouteChange)) (voiceBackend, error) {
	// Validate explicit input/output device names against PulseAudio when set.
	if (cfg.InputDevice != "" || cfg.OutputDevice != "") && loadPulseVoice() {
		if err := validatePulseDevices(cfg.InputDevice, cfg.OutputDevice); err != nil {
			return nil, err
		}
	} else if cfg.InputDevice != "" || cfg.OutputDevice != "" {
		return nil, ErrNoDevice
	}

	// Prefer GStreamer webrtcechoprobe + webrtcdsp when OS 3A is requested and
	// both plugins are installed. If opening fails, fall back cleanly to raw
	// PulseAudio duplex and report Processing{} rather than failing to open audio.
	if cfg.requestedProcessing().Any() && loadGstVoice() && gstVoice.hasWebRTC3A {
		if s, err := openGstVoiceSession(cfg, onInterrupt, onRouteChange); err == nil {
			return s, nil
		}
	}

	if loadPulseVoice() {
		return openPulseVoiceSession(cfg, onInterrupt, onRouteChange)
	}
	return nil, ErrUnavailable
}

func validatePulseDevices(inputDev, outputDev string) error {
	o := &pulseVoice.ops
	ml := ffi.PaThreadedMainloopNew()
	if ml == 0 {
		return ErrUnavailable
	}
	defer ffi.PaThreadedMainloopFree(ml)
	ctx := ffi.PaContextNew(ffi.PaThreadedMainloopGetApi(ml), cstr("nsgo-voice-probe"))
	if ctx == 0 {
		return ErrUnavailable
	}
	defer ffi.PaContextUnref(ctx)
	ffi.PaContextSetStateCallback(ctx, o.notifyCB, ml)
	if ffi.PaContextConnect(ctx, nil, 0, 0) < 0 {
		return ErrUnavailable
	}
	if ffi.PaThreadedMainloopStart(ml) < 0 {
		return ErrUnavailable
	}
	defer ffi.PaThreadedMainloopStop(ml)

	ffi.PaThreadedMainloopLock(ml)
	defer ffi.PaThreadedMainloopUnlock(ml)
	for {
		st := ffi.PaContextGetState(ctx)
		if st == paContextReady {
			break
		}
		if st == paContextFailed || st == paContextTerminated {
			return ErrUnavailable
		}
		ffi.PaThreadedMainloopWait(ml)
	}
	defer ffi.PaContextDisconnect(ctx)

	query := func(listFn func(uintptr, uintptr, uintptr) uintptr) []string {
		en := &pulseDevEnum{ml: ml}
		id := pulseEnumNext.Add(1)
		pulseEnums.Store(id, en)
		defer pulseEnums.Delete(id)
		op := listFn(ctx, o.listCB, id)
		if op == 0 {
			return nil
		}
		for !en.done {
			st := ffi.PaContextGetState(ctx)
			if st == paContextFailed || st == paContextTerminated {
				break
			}
			ffi.PaThreadedMainloopWait(ml)
		}
		ffi.PaOperationUnref(op)
		return en.names
	}

	if inputDev != "" {
		if !slices.Contains(query(ffi.PaContextGetSourceInfoList), inputDev) {
			return fmt.Errorf("%w: input %q", ErrNoDevice, inputDev)
		}
	}
	if outputDev != "" {
		if !slices.Contains(query(ffi.PaContextGetSinkInfoList), outputDev) {
			return fmt.Errorf("%w: output %q", ErrNoDevice, outputDev)
		}
	}
	return nil
}

// --- GStreamer webrtcechoprobe + webrtcdsp session ---

type gstVoiceSession struct {
	cfg           Config
	fmt           Format
	onInterrupt   func(error)
	onRouteChange func(driver.AudioRouteChange)

	pipeline uintptr
	appsrc   uintptr
	appsink  uintptr

	mu     sync.Mutex
	closed bool
	active bool
	muted  atomic.Bool
	stopCh chan struct{}
	wg     sync.WaitGroup
	stats  voiceStats
}

func quoteGstProp(s string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}

func openGstVoiceSession(cfg Config, onInterrupt func(error), onRouteChange func(driver.AudioRouteChange)) (voiceBackend, error) {
	req := cfg.requestedProcessing()
	srcElem := "autoaudiosrc"
	if cfg.InputDevice != "" {
		srcElem = "pulsesrc device=" + quoteGstProp(cfg.InputDevice)
	}
	sinkElem := "autoaudiosink"
	if cfg.OutputDevice != "" {
		sinkElem = "pulsesink device=" + quoteGstProp(cfg.OutputDevice)
	}
	caps := fmt.Sprintf("audio/x-raw,format=F32LE,layout=interleaved,rate=%d,channels=%d", cfg.SampleRate, cfg.Channels)
	desc := fmt.Sprintf(
		`appsrc name=nsgo_src is-live=true format=time do-timestamp=true caps="%s" ! audioconvert ! audioresample ! webrtcechoprobe name=nsgo_probe ! %s  %s ! audioconvert ! audioresample ! webrtcdsp probe=nsgo_probe echo-cancel=%t noise-suppression=%t gain-control=%t ! %s ! appsink name=nsgo_sink emit-signals=false sync=false max-buffers=8 drop=true`,
		caps, sinkElem, srcElem,
		req.EchoCancellation, req.NoiseSuppression, req.AutoGainControl,
		caps,
	)

	var gerr uintptr
	pipe := ffi.GstParseLaunch(cstr(desc), &gerr)
	if gerr != 0 {
		ffi.GErrorFree(gerr)
	}
	if pipe == 0 {
		return nil, fmt.Errorf("%w: GStreamer webrtcdsp pipeline unavailable", ErrUnavailable)
	}
	appsrc := ffi.GstBinGetByName(pipe, cstr("nsgo_src"))
	appsink := ffi.GstBinGetByName(pipe, cstr("nsgo_sink"))
	if appsrc == 0 || appsink == 0 {
		if appsrc != 0 {
			ffi.GstObjectUnref(appsrc)
		}
		if appsink != 0 {
			ffi.GstObjectUnref(appsink)
		}
		ffi.GstElementSetState(pipe, gstStateNull)
		ffi.GstObjectUnref(pipe)
		return nil, fmt.Errorf("%w: GStreamer voice endpoints missing", ErrUnavailable)
	}

	if ffi.GstElementSetState(pipe, gstStateReady) == 0 {
		ffi.GstObjectUnref(appsrc)
		ffi.GstObjectUnref(appsink)
		ffi.GstElementSetState(pipe, gstStateNull)
		ffi.GstObjectUnref(pipe)
		return nil, fmt.Errorf("%w: GStreamer voice pipeline failed READY", ErrUnavailable)
	}

	frameSize := frameSizeFor(cfg.SampleRate, cfg.FrameDuration)
	s := &gstVoiceSession{
		cfg:           cfg,
		onInterrupt:   onInterrupt,
		onRouteChange: onRouteChange,
		pipeline:      pipe,
		appsrc:        appsrc,
		appsink:       appsink,
		fmt: Format{
			SampleRate: cfg.SampleRate,
			Channels:   cfg.Channels,
			FrameSize:  frameSize,
			Processing: req,
			Backend:    "linux-gstreamer-aec",
		},
	}
	s.stats.latencyNanos.Store(int64(time.Duration(frameSize) * time.Second / time.Duration(cfg.SampleRate)))
	return s, nil
}

func (s *gstVoiceSession) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	if s.active {
		return nil
	}
	if ffi.GstElementSetState(s.pipeline, gstStatePlaying) == 0 {
		return fmt.Errorf("%w: GStreamer pipeline failed PLAYING", ErrUnavailable)
	}
	stopCh := make(chan struct{})
	s.stopCh = stopCh
	s.active = true
	s.wg.Add(2)
	go s.renderLoop(stopCh)
	go s.captureLoop(stopCh)
	return nil
}

func (s *gstVoiceSession) renderLoop(stopCh <-chan struct{}) {
	defer s.wg.Done()
	frames := s.fmt.FrameSize
	ch := s.fmt.Channels
	pcm := make([]float32, frames*ch)
	raw := make([]byte, len(pcm)*4)
	interval := time.Duration(frames) * time.Second / time.Duration(s.fmt.SampleRate)
	if interval <= 0 {
		interval = 20 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			renderInto(s.cfg.OnRender, pcm, frames, ch, &s.stats)
			encodeFloat32LE(raw, pcm)
			buf := ffi.GstBufferNewAllocate(0, uintptr(len(raw)), 0)
			if buf == 0 {
				continue
			}
			ffi.GstBufferFill(buf, 0, unsafe.Pointer(&raw[0]), uintptr(len(raw)))
			runtime.KeepAlive(raw)
			if ffi.GstAppSrcPushBuffer(s.appsrc, buf) != 0 {
				// Pipeline stopped or errored.
				return
			}
		}
	}
}

func (s *gstVoiceSession) captureLoop(stopCh <-chan struct{}) {
	defer s.wg.Done()
	ch := s.fmt.Channels
	chunker := newFrameChunker(s.fmt.FrameSize, ch)
	var raw []byte
	var pcm []float32
	const pullTimeout = uint64(50 * time.Millisecond)

	for {
		select {
		case <-stopCh:
			return
		default:
		}
		sample := ffi.GstAppSinkTryPullSample(s.appsink, pullTimeout)
		if sample == 0 {
			continue
		}
		buf := ffi.GstSampleGetBuffer(sample)
		if buf != 0 {
			sz := int(ffi.GstBufferGetSize(buf))
			if sz >= 4 {
				if cap(raw) < sz {
					raw = make([]byte, sz)
				} else {
					raw = raw[:sz]
				}
				copied := int(ffi.GstBufferExtract(buf, 0, unsafe.Pointer(&raw[0]), uintptr(sz)))
				n := copied / 4
				if cap(pcm) < n {
					pcm = make([]float32, n)
				} else {
					pcm = pcm[:n]
				}
				decodeFloat32LE(pcm, raw[:copied])
				muted := s.muted.Load()
				chunker.push(pcm, func(block []float32) {
					deliverCapture(s.cfg.OnCapture, block, len(block)/ch, ch, muted, &s.stats)
				})
			}
		}
		ffi.GstMiniObjectUnref(sample)
	}
}

func (s *gstVoiceSession) Pause() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.active {
		return
	}
	stopCh := s.stopCh
	s.stopCh = nil
	s.active = false
	close(stopCh)
	s.wg.Wait()
	if !s.closed && s.pipeline != 0 {
		ffi.GstElementSetState(s.pipeline, gstStatePaused)
	}
}

func (s *gstVoiceSession) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	if s.active {
		s.active = false
		if s.stopCh != nil {
			close(s.stopCh)
			s.stopCh = nil
		}
	}
	s.wg.Wait()
	pipe, src, sink := s.pipeline, s.appsrc, s.appsink
	s.pipeline, s.appsrc, s.appsink = 0, 0, 0
	s.mu.Unlock()

	if pipe != 0 {
		ffi.GstElementSetState(pipe, gstStateNull)
	}
	if src != 0 {
		ffi.GstObjectUnref(src)
	}
	if sink != 0 {
		ffi.GstObjectUnref(sink)
	}
	if pipe != 0 {
		ffi.GstObjectUnref(pipe)
	}
}

func (s *gstVoiceSession) Format() Format                   { return s.fmt }
func (s *gstVoiceSession) SetMuted(muted bool)              { s.muted.Store(muted) }
func (s *gstVoiceSession) Muted() bool                      { return s.muted.Load() }
func (s *gstVoiceSession) SetOutputRoute(OutputRoute) error { return ErrRouteUnsupported }
func (s *gstVoiceSession) Stats() Stats                     { return s.stats.snapshot() }

// --- PulseAudio / pipewire-pulse raw duplex session ---

type pulseVoiceSession struct {
	cfg           Config
	fmt           Format
	onInterrupt   func(error)
	onRouteChange func(driver.AudioRouteChange)

	ml    uintptr
	ctx   uintptr
	rec   uintptr
	play  uintptr
	subID uintptr

	mu     sync.Mutex
	closed bool
	active atomic.Bool
	muted  atomic.Bool
	stopCh chan struct{}
	done   chan struct{}
	stats  voiceStats
}

func openPulseVoiceSession(cfg Config, onInterrupt func(error), onRouteChange func(driver.AudioRouteChange)) (voiceBackend, error) {
	o := &pulseVoice.ops
	ml := ffi.PaThreadedMainloopNew()
	if ml == 0 {
		return nil, ErrUnavailable
	}
	ctx := ffi.PaContextNew(ffi.PaThreadedMainloopGetApi(ml), cstr("nsgo-voice"))
	if ctx == 0 {
		ffi.PaThreadedMainloopFree(ml)
		return nil, ErrUnavailable
	}
	ffi.PaContextSetStateCallback(ctx, o.notifyCB, ml)
	if ffi.PaContextConnect(ctx, nil, 0, 0) < 0 {
		ffi.PaContextUnref(ctx)
		ffi.PaThreadedMainloopFree(ml)
		return nil, ErrUnavailable
	}
	if ffi.PaThreadedMainloopStart(ml) < 0 {
		ffi.PaContextDisconnect(ctx)
		ffi.PaContextUnref(ctx)
		ffi.PaThreadedMainloopFree(ml)
		return nil, ErrUnavailable
	}

	cleanup := func(rec, play uintptr) {
		ffi.PaThreadedMainloopLock(ml)
		if rec != 0 {
			ffi.PaStreamDisconnect(rec)
			ffi.PaStreamUnref(rec)
		}
		if play != 0 {
			ffi.PaStreamDisconnect(play)
			ffi.PaStreamUnref(play)
		}
		ffi.PaContextDisconnect(ctx)
		ffi.PaThreadedMainloopUnlock(ml)
		ffi.PaThreadedMainloopStop(ml)
		ffi.PaContextUnref(ctx)
		ffi.PaThreadedMainloopFree(ml)
	}

	ffi.PaThreadedMainloopLock(ml)
	for {
		st := ffi.PaContextGetState(ctx)
		if st == paContextReady {
			break
		}
		if st == paContextFailed || st == paContextTerminated {
			ffi.PaThreadedMainloopUnlock(ml)
			cleanup(0, 0)
			return nil, ErrUnavailable
		}
		ffi.PaThreadedMainloopWait(ml)
	}

	ss := paSampleSpec{
		format:   paSampleFloat32LE,
		rate:     uint32(cfg.SampleRate),
		channels: uint8(cfg.Channels),
	}
	frameSize := frameSizeFor(cfg.SampleRate, cfg.FrameDuration)
	blockBytes := uint32(frameSize * cfg.Channels * 4)
	attr := paBufferAttr{
		maxlength: blockBytes * 4,
		tlength:   blockBytes * 2,
		prebuf:    ^uint32(0),
		minreq:    blockBytes,
		fragsize:  blockBytes,
	}

	rec := paStreamNew(ctx, cstr("nsgo-voice-capture"), &ss, 0)
	play := paStreamNew(ctx, cstr("nsgo-voice-playback"), &ss, 0)
	if rec == 0 || play == 0 {
		ffi.PaThreadedMainloopUnlock(ml)
		cleanup(rec, play)
		return nil, ErrUnavailable
	}

	ffi.PaStreamSetStateCallback(rec, o.notifyCB, ml)
	ffi.PaStreamSetReadCallback(rec, o.ioCB, ml)
	ffi.PaStreamSetStateCallback(play, o.notifyCB, ml)
	ffi.PaStreamSetWriteCallback(play, o.ioCB, ml)

	var inDev, outDev *byte
	if cfg.InputDevice != "" {
		inDev = cstr(cfg.InputDevice)
	}
	if cfg.OutputDevice != "" {
		outDev = cstr(cfg.OutputDevice)
	}
	flags := uint32(paStreamStartCorked | paStreamAdjustLatency)
	if paStreamConnectRecord(rec, inDev, &attr, flags) < 0 || paStreamConnectPlayback(play, outDev, &attr, flags, 0, 0) < 0 {
		ffi.PaThreadedMainloopUnlock(ml)
		cleanup(rec, play)
		return nil, ErrUnavailable
	}

	for {
		rs := ffi.PaStreamGetState(rec)
		ps := ffi.PaStreamGetState(play)
		if rs == paStreamReady && ps == paStreamReady {
			break
		}
		if rs == paStreamFailed || rs == paStreamTerminated || ps == paStreamFailed || ps == paStreamTerminated {
			ffi.PaThreadedMainloopUnlock(ml)
			cleanup(rec, play)
			return nil, ErrUnavailable
		}
		ffi.PaThreadedMainloopWait(ml)
	}

	s := &pulseVoiceSession{
		cfg:           cfg,
		onInterrupt:   onInterrupt,
		onRouteChange: onRouteChange,
		ml:            ml,
		ctx:           ctx,
		rec:           rec,
		play:          play,
		stopCh:        make(chan struct{}),
		done:          make(chan struct{}),
		fmt: Format{
			SampleRate: cfg.SampleRate,
			Channels:   cfg.Channels,
			FrameSize:  frameSize,
			// Raw duplex fallback: explicitly report OS 3A as inactive.
			Processing: Processing{},
			Backend:    "linux-pulse-raw",
		},
	}
	s.subID = pulseSubNext.Add(1)
	pulseSubs.Store(s.subID, s)
	ffi.PaContextSetSubscribeCallback(ctx, o.subCB, s.subID)
	if op := ffi.PaContextSubscribe(ctx, paSubMaskSink|paSubMaskSource|paSubMaskServer, 0, 0); op != 0 {
		ffi.PaOperationUnref(op)
	}
	ffi.PaThreadedMainloopUnlock(ml)

	s.stats.latencyNanos.Store(int64(time.Duration(frameSize*2) * time.Second / time.Duration(cfg.SampleRate)))
	go s.pumpLoop()
	return s, nil
}

func (s *pulseVoiceSession) pumpLoop() {
	defer close(s.done)
	ch := s.fmt.Channels
	chunker := newFrameChunker(s.fmt.FrameSize, ch)
	renderBuf := make([]float32, s.fmt.FrameSize*ch)
	var capScratch []float32

	for {
		select {
		case <-s.stopCh:
			return
		default:
		}

		ffi.PaThreadedMainloopLock(s.ml)
		stCtx := ffi.PaContextGetState(s.ctx)
		stRec := ffi.PaStreamGetState(s.rec)
		stPlay := ffi.PaStreamGetState(s.play)
		if stCtx != paContextReady || stRec != paStreamReady || stPlay != paStreamReady {
			ffi.PaThreadedMainloopUnlock(s.ml)
			wasActive := s.active.Swap(false)
			if wasActive && s.onInterrupt != nil {
				go s.onInterrupt(ErrInterrupted)
			}
			return
		}

		didWork := false
		if s.active.Load() {
			// Feed playback if writable.
			if writable := int(ffi.PaStreamWritableSize(s.play)); writable >= ch*4 {
				frames := min(writable/(ch*4), s.fmt.FrameSize)
				if frames > 0 {
					didWork = true
					ffi.PaThreadedMainloopUnlock(s.ml)
					renderInto(s.cfg.OnRender, renderBuf, frames, ch, &s.stats)
					ffi.PaThreadedMainloopLock(s.ml)
					if s.active.Load() && ffi.PaStreamGetState(s.play) == paStreamReady {
						nbytes := uintptr(frames * ch * 4)
						ffi.PaStreamWrite(s.play, unsafe.Pointer(&renderBuf[0]), nbytes, 0, 0, paSeekRelative)
					}
				}
			}
			// Drain captured audio.
			var ptr unsafe.Pointer
			var nbytes uintptr
			if ffi.PaStreamPeek(s.rec, &ptr, &nbytes) == 0 && nbytes > 0 {
				didWork = true
				n := int(nbytes) / 4
				if cap(capScratch) < n {
					capScratch = make([]float32, n)
				} else {
					capScratch = capScratch[:n]
				}
				if ptr != nil && n > 0 {
					copy(capScratch, unsafe.Slice((*float32)(ptr), n))
				} else {
					clear(capScratch)
				}
				ffi.PaStreamDrop(s.rec)
				ffi.PaThreadedMainloopUnlock(s.ml)
				muted := s.muted.Load()
				chunker.push(capScratch, func(block []float32) {
					deliverCapture(s.cfg.OnCapture, block, len(block)/ch, ch, muted, &s.stats)
				})
				continue
			}
		}

		if !didWork {
			select {
			case <-s.stopCh:
				ffi.PaThreadedMainloopUnlock(s.ml)
				return
			default:
			}
			ffi.PaThreadedMainloopWait(s.ml)
		}
		ffi.PaThreadedMainloopUnlock(s.ml)
	}
}

func (s *pulseVoiceSession) setCorked(corked int32) {
	ffi.PaThreadedMainloopLock(s.ml)
	defer ffi.PaThreadedMainloopUnlock(s.ml)
	if op := ffi.PaStreamCork(s.play, corked, 0, 0); op != 0 {
		ffi.PaOperationUnref(op)
	}
	if op := ffi.PaStreamCork(s.rec, corked, 0, 0); op != 0 {
		ffi.PaOperationUnref(op)
	}
	ffi.PaThreadedMainloopSignal(s.ml, 0)
}

func (s *pulseVoiceSession) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	select {
	case <-s.done:
		return ErrUnavailable
	default:
	}
	if s.active.Swap(true) {
		return nil
	}
	s.setCorked(0)
	return nil
}

func (s *pulseVoiceSession) Pause() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || !s.active.Swap(false) {
		return
	}
	s.setCorked(1)
}

func (s *pulseVoiceSession) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.active.Store(false)
	close(s.stopCh)
	ffi.PaThreadedMainloopLock(s.ml)
	ffi.PaThreadedMainloopSignal(s.ml, 0)
	ffi.PaThreadedMainloopUnlock(s.ml)
	s.mu.Unlock()

	<-s.done

	pulseSubs.Delete(s.subID)
	ffi.PaThreadedMainloopLock(s.ml)
	ffi.PaContextSetSubscribeCallback(s.ctx, 0, 0)
	ffi.PaStreamDisconnect(s.rec)
	ffi.PaStreamUnref(s.rec)
	ffi.PaStreamDisconnect(s.play)
	ffi.PaStreamUnref(s.play)
	ffi.PaContextDisconnect(s.ctx)
	ffi.PaThreadedMainloopUnlock(s.ml)
	ffi.PaThreadedMainloopStop(s.ml)
	ffi.PaContextUnref(s.ctx)
	ffi.PaThreadedMainloopFree(s.ml)
}

func (s *pulseVoiceSession) Format() Format                   { return s.fmt }
func (s *pulseVoiceSession) SetMuted(muted bool)              { s.muted.Store(muted) }
func (s *pulseVoiceSession) Muted() bool                      { return s.muted.Load() }
func (s *pulseVoiceSession) SetOutputRoute(OutputRoute) error { return ErrRouteUnsupported }
func (s *pulseVoiceSession) Stats() Stats                     { return s.stats.snapshot() }

func (s *pulseVoiceSession) notifyRouteChange(change driver.AudioRouteChange) {
	if s.onRouteChange != nil {
		s.onRouteChange(change)
	}
}

// The declarations that take a pointer to a struct of this package's own.

func paStreamNew(c uintptr, name *byte, ss *paSampleSpec, channelMap uintptr) uintptr {
	return ffi.PaStreamNew(c, name, unsafe.Pointer(ss), channelMap)
}

func paStreamConnectRecord(s uintptr, dev *byte, attr *paBufferAttr, flags uint32) int32 {
	return ffi.PaStreamConnectRecord(s, dev, unsafe.Pointer(attr), flags)
}

func paStreamConnectPlayback(s uintptr, dev *byte, attr *paBufferAttr, flags uint32, vol uintptr, sync uintptr) int32 {
	return ffi.PaStreamConnectPlayback(s, dev, unsafe.Pointer(attr), flags, vol, sync)
}

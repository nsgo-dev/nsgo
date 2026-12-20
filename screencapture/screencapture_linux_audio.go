//go:build linux && !android && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"encoding/binary"
	"math"
	"runtime"
	"structs"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	linuxAudioSampleRate = 48000
	linuxAudioChannels   = 2
	linuxAudioCaps       = "audio/x-raw,format=F32LE,layout=interleaved,rate=48000,channels=2"

	paContextReady      = 4
	paContextFailed     = 5
	paContextTerminated = 6
	paOperationRunning  = 0
)

// paServerInfo matches the prefix of C's struct pa_server_info on Linux.
type paServerInfo struct {
	_               structs.HostLayout
	userName        *byte
	hostName        *byte
	serverVersion   *byte
	serverName      *byte
	sampleRate      uint32 // pa_sample_spec (format, rate, channels, pad)
	_               uint32
	_               uint8
	_               [3]byte
	defaultSinkName *byte
}

type linuxPulseState struct {
	ml          uintptr
	defaultSink string
	done        bool
}

var (
	linuxPulseIDSeq atomic.Uintptr
	linuxPulseJobs  sync.Map // uintptr -> *linuxPulseState
)

var linuxAudioLibs struct {
	once sync.Once
	ok   bool

	// libpulse.so.0 (used to resolve default sink monitor name)
	hasPulse                bool
	mainloopNew             func() uintptr
	mainloopFree            func(uintptr)
	mainloopStart           func(uintptr) int32
	mainloopStop            func(uintptr)
	mainloopLock            func(uintptr)
	mainloopUnlock          func(uintptr)
	mainloopWait            func(uintptr)
	mainloopSignal          func(uintptr, int32)
	mainloopGetAPI          func(uintptr) uintptr
	contextNew              func(uintptr, *byte) uintptr
	contextUnref            func(uintptr)
	contextSetStateCallback func(uintptr, uintptr, uintptr)
	contextConnect          func(uintptr, *byte, uint32, uintptr) int32
	contextDisconnect       func(uintptr)
	contextGetState         func(uintptr) int32
	contextGetServerInfo    func(uintptr, uintptr, uintptr) uintptr
	operationUnref          func(uintptr)
	operationGetState       func(uintptr) int32

	notifyCB uintptr
	serverCB uintptr
}

func loadLinuxAudioCapture() bool {
	if !loadLinuxCapture() {
		return false
	}
	linuxAudioLibs.once.Do(func() {
		for _, factory := range []string{"pulsesrc", "audioconvert", "audioresample", "appsink"} {
			if !linuxHasGSTFactory(factory) {
				return
			}
		}
		if lib, err := purego.Dlopen("libpulse.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL); err == nil {
			if linuxBindSymbols(lib, map[string]any{
				"pa_threaded_mainloop_new":      &linuxAudioLibs.mainloopNew,
				"pa_threaded_mainloop_free":     &linuxAudioLibs.mainloopFree,
				"pa_threaded_mainloop_start":    &linuxAudioLibs.mainloopStart,
				"pa_threaded_mainloop_stop":     &linuxAudioLibs.mainloopStop,
				"pa_threaded_mainloop_lock":     &linuxAudioLibs.mainloopLock,
				"pa_threaded_mainloop_unlock":   &linuxAudioLibs.mainloopUnlock,
				"pa_threaded_mainloop_wait":     &linuxAudioLibs.mainloopWait,
				"pa_threaded_mainloop_signal":   &linuxAudioLibs.mainloopSignal,
				"pa_threaded_mainloop_get_api":  &linuxAudioLibs.mainloopGetAPI,
				"pa_context_new":                &linuxAudioLibs.contextNew,
				"pa_context_unref":              &linuxAudioLibs.contextUnref,
				"pa_context_set_state_callback": &linuxAudioLibs.contextSetStateCallback,
				"pa_context_connect":            &linuxAudioLibs.contextConnect,
				"pa_context_disconnect":         &linuxAudioLibs.contextDisconnect,
				"pa_context_get_state":          &linuxAudioLibs.contextGetState,
				"pa_context_get_server_info":    &linuxAudioLibs.contextGetServerInfo,
				"pa_operation_unref":            &linuxAudioLibs.operationUnref,
				"pa_operation_get_state":        &linuxAudioLibs.operationGetState,
			}) {
				linuxAudioLibs.notifyCB = purego.NewCallback(func(_, ml uintptr) {
					linuxAudioLibs.mainloopSignal(ml, 0)
				})
				linuxAudioLibs.serverCB = purego.NewCallback(func(_ uintptr, info *paServerInfo, id uintptr) {
					v, ok := linuxPulseJobs.Load(id)
					if !ok {
						return
					}
					st := v.(*linuxPulseState)
					if info != nil && info.defaultSinkName != nil {
						st.defaultSink = linuxGoStr(uintptr(unsafe.Pointer(info.defaultSinkName)))
					}
					st.done = true
					linuxAudioLibs.mainloopSignal(st.ml, 0)
				})
				linuxAudioLibs.hasPulse = true
			}
		}
		linuxAudioLibs.ok = true
	})
	return linuxAudioLibs.ok
}

func linuxMonitorDeviceName(sink string) string {
	if sink == "" {
		return ""
	}
	return sink + ".monitor"
}

func linuxDefaultSinkMonitor() string {
	if !linuxAudioLibs.hasPulse {
		return ""
	}
	ml := linuxAudioLibs.mainloopNew()
	if ml == 0 {
		return ""
	}
	api := linuxAudioLibs.mainloopGetAPI(ml)
	if api == 0 {
		linuxAudioLibs.mainloopFree(ml)
		return ""
	}
	appName := linuxCStr("nsgo-screencapture")
	ctx := linuxAudioLibs.contextNew(api, appName)
	runtime.KeepAlive(appName)
	if ctx == 0 {
		linuxAudioLibs.mainloopFree(ml)
		return ""
	}
	linuxAudioLibs.contextSetStateCallback(ctx, linuxAudioLibs.notifyCB, ml)
	linuxAudioLibs.mainloopLock(ml)
	if linuxAudioLibs.mainloopStart(ml) < 0 {
		linuxAudioLibs.contextSetStateCallback(ctx, 0, 0)
		linuxAudioLibs.contextUnref(ctx)
		linuxAudioLibs.mainloopUnlock(ml)
		linuxAudioLibs.mainloopFree(ml)
		return ""
	}
	defer func() {
		linuxAudioLibs.contextSetStateCallback(ctx, 0, 0)
		linuxAudioLibs.contextDisconnect(ctx)
		linuxAudioLibs.contextUnref(ctx)
		linuxAudioLibs.mainloopUnlock(ml)
		linuxAudioLibs.mainloopStop(ml)
		linuxAudioLibs.mainloopFree(ml)
	}()

	if linuxAudioLibs.contextConnect(ctx, nil, 0, 0) < 0 {
		return ""
	}
	for {
		state := linuxAudioLibs.contextGetState(ctx)
		if state == paContextReady {
			break
		}
		if state == paContextFailed || state == paContextTerminated {
			return ""
		}
		linuxAudioLibs.mainloopWait(ml)
	}

	id := linuxPulseIDSeq.Add(1)
	st := &linuxPulseState{ml: ml}
	linuxPulseJobs.Store(id, st)
	defer linuxPulseJobs.Delete(id)

	op := linuxAudioLibs.contextGetServerInfo(ctx, linuxAudioLibs.serverCB, id)
	if op == 0 {
		return ""
	}
	defer linuxAudioLibs.operationUnref(op)

	for !st.done && linuxAudioLibs.operationGetState(op) == paOperationRunning {
		linuxAudioLibs.mainloopWait(ml)
	}
	return linuxMonitorDeviceName(st.defaultSink)
}

func decodeLinuxPCMF32LE(raw []byte, channels int) ([]float32, bool) {
	if channels <= 0 {
		return nil, false
	}
	frameBytes := channels * 4
	frames := len(raw) / frameBytes
	if frames <= 0 {
		return nil, false
	}
	total := frames * channels
	out := make([]float32, total)
	for i := range total {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
	}
	return out, true
}

// Note: PulseAudio and pipewire-pulse sink monitors expose the post-mix sink
// output and provide no client-side PID exclusion flag, so ExcludeSelf applies
// only to video on Linux.
func startLinuxSystemAudio(onAudio func(AudioFrame), stopCh, closedCh <-chan struct{}) <-chan struct{} {
	done := make(chan struct{})
	if onAudio == nil || !loadLinuxAudioCapture() {
		close(done)
		return done
	}
	go func() {
		defer close(done)
		monitor := linuxDefaultSinkMonitor()
		if monitor == "" {
			return
		}
		runLinuxAudioPipeline(monitor, onAudio, stopCh, closedCh)
	}()
	return done
}

func runLinuxAudioPipeline(device string, onAudio func(AudioFrame), stopCh, closedCh <-chan struct{}) {
	pipeline := linuxLibs.gstPipelineNew(linuxCStr("nsgo-screencapture-audio"))
	if pipeline == 0 {
		return
	}
	defer func() {
		linuxLibs.gstElementSetState(pipeline, gstStateNull)
		linuxLibs.gstObjectUnref(pipeline)
	}()

	src := linuxLibs.gstFactoryMake(linuxCStr("pulsesrc"), linuxCStr("asrc"))
	conv := linuxLibs.gstFactoryMake(linuxCStr("audioconvert"), linuxCStr("aconv"))
	res := linuxLibs.gstFactoryMake(linuxCStr("audioresample"), linuxCStr("ares"))
	sink := linuxLibs.gstFactoryMake(linuxCStr("appsink"), linuxCStr("asink"))
	if src == 0 || conv == 0 || res == 0 || sink == 0 {
		for _, el := range []uintptr{src, conv, res, sink} {
			if el != 0 {
				linuxLibs.gstObjectUnref(el)
			}
		}
		return
	}

	linuxLibs.gObjectSetStr(src, linuxCStr("device"), linuxCStr(device), 0)
	linuxLibs.gObjectSetInt(sink, linuxCStr("emit-signals"), 0, 0)
	linuxLibs.gObjectSetInt(sink, linuxCStr("drop"), 1, 0)
	linuxLibs.gObjectSetU32(sink, linuxCStr("max-buffers"), 8, 0)
	linuxLibs.gObjectSetInt(sink, linuxCStr("sync"), 0, 0)

	caps := linuxLibs.gstCapsFromString(linuxCStr(linuxAudioCaps))
	if caps != 0 {
		linuxLibs.gstAppSinkSetCaps(sink, caps)
		linuxLibs.gstMiniObjectUnref(caps)
	}

	linuxLibs.gstBinAdd(pipeline, src)
	linuxLibs.gstBinAdd(pipeline, conv)
	linuxLibs.gstBinAdd(pipeline, res)
	linuxLibs.gstBinAdd(pipeline, sink)
	if linuxLibs.gstElementLink(src, conv) == 0 ||
		linuxLibs.gstElementLink(conv, res) == 0 ||
		linuxLibs.gstElementLink(res, sink) == 0 {
		return
	}

	bus := linuxLibs.gstElementGetBus(pipeline)
	if bus != 0 {
		defer linuxLibs.gstObjectUnref(bus)
	}

	const gstStateChangeFailure = int32(0)
	if linuxLibs.gstElementSetState(pipeline, gstStatePlaying) == gstStateChangeFailure {
		return
	}

	var startTime time.Time
	const pullTimeoutNs = uint64(30 * time.Millisecond)

	for {
		select {
		case <-stopCh:
			return
		case <-closedCh:
			return
		default:
		}
		if bus != 0 {
			if msg := linuxLibs.gstBusPopFiltered(bus, gstMsgEOS|gstMsgError); msg != 0 {
				linuxLibs.gstMiniObjectUnref(msg)
				return
			}
		}
		sample := linuxLibs.gstAppSinkPullSample(sink, pullTimeoutNs)
		if sample == 0 {
			if linuxLibs.gstAppSinkIsEOS(sink) != 0 {
				return
			}
			continue
		}
		buf := linuxLibs.gstSampleGetBuffer(sample)
		if buf == 0 {
			linuxLibs.gstMiniObjectUnref(sample)
			continue
		}
		var ptr, copied uintptr
		linuxLibs.gstBufferExtractDup(buf, 0, ^uintptr(0), &ptr, &copied)
		linuxLibs.gstMiniObjectUnref(sample)
		if ptr == 0 || copied == 0 {
			if ptr != 0 {
				linuxLibs.gFree(ptr)
			}
			continue
		}
		raw := unsafe.Slice((*byte)(linuxCPtr(ptr)), int(copied))
		samples, ok := decodeLinuxPCMF32LE(raw, linuxAudioChannels)
		linuxLibs.gFree(ptr)
		if !ok {
			continue
		}
		now := time.Now()
		var ts time.Duration
		if startTime.IsZero() {
			startTime = now
		} else {
			ts = now.Sub(startTime)
		}
		onAudio(AudioFrame{
			Samples:    samples,
			SampleRate: linuxAudioSampleRate,
			Channels:   linuxAudioChannels,
			Timestamp:  ts,
		})
	}
}

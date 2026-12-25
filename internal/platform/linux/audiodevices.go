//go:build linux && !android

package linux

import (
	"fmt"
	"runtime"
	"slices"
	"structs"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/pcmoutput"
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

	paStreamStartCorked    = 0x0001
	paStreamInterpolateTim = 0x0002
	paStreamAutoTimingUpd  = 0x0008
	paStreamAdjustLatency  = 0x2000

	paSeekRelative = 0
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

// paServerInfo matches the prefix of C's struct pa_server_info on Linux.
type paServerInfo struct {
	_                 structs.HostLayout
	userName          *byte
	hostName          *byte
	serverVersion     *byte
	serverName        *byte
	sampleSpec        paSampleSpec
	defaultSinkName   *byte
	defaultSourceName *byte
}

// paSinkInfo matches the prefix of C's struct pa_sink_info on Linux.
type paSinkInfo struct {
	_           structs.HostLayout
	name        *byte
	index       uint32
	description *byte
}

var pulseAudio struct {
	once sync.Once
	ok   bool

	mainloopNew             func() uintptr
	mainloopFree            func(m uintptr)
	mainloopStart           func(m uintptr) int32
	mainloopStop            func(m uintptr)
	mainloopLock            func(m uintptr)
	mainloopUnlock          func(m uintptr)
	mainloopWait            func(m uintptr)
	mainloopSignal          func(m uintptr, waitForAccept int32)
	mainloopGetAPI          func(m uintptr) uintptr
	contextNew              func(api uintptr, name *byte) uintptr
	contextUnref            func(c uintptr)
	contextSetStateCallback func(c, cb, userdata uintptr)
	contextConnect          func(c uintptr, server *byte, flags uint32, api uintptr) int32
	contextDisconnect       func(c uintptr)
	contextGetState         func(c uintptr) int32
	contextGetServerInfo    func(c, cb, userdata uintptr) uintptr
	contextGetSinkInfoList  func(c, cb, userdata uintptr) uintptr
	operationUnref          func(op uintptr)
	operationGetState       func(op uintptr) int32
	streamNew               func(c uintptr, name *byte, ss *paSampleSpec, channelMap uintptr) uintptr
	streamUnref             func(s uintptr)
	streamSetStateCallback  func(s, cb, userdata uintptr)
	streamSetWriteCallback  func(s, cb, userdata uintptr)
	streamConnectPlayback   func(s uintptr, dev *byte, attr *paBufferAttr, flags uint32, volume uintptr, syncStream uintptr) int32
	streamDisconnect        func(s uintptr) int32
	streamGetState          func(s uintptr) int32
	streamWritableSize      func(s uintptr) uintptr
	streamWrite             func(s uintptr, data unsafe.Pointer, nbytes uintptr, freeCB uintptr, offset int64, seek int32) int32
	streamGetLatency        func(s uintptr, rUsec *uint64, negative *int32) int32
	streamCork              func(s uintptr, b int32, cb, userdata uintptr) uintptr
	streamFlush             func(s uintptr, cb, userdata uintptr) uintptr

	notifyCB   uintptr
	writeCB    uintptr
	serverCB   uintptr
	sinkListCB uintptr
}

type pulseSinkEnum struct {
	ml          uintptr
	defaultSink string
	devices     []driver.AudioOutputDevice
	done        bool
}

var (
	pulseSinkNext  atomic.Uintptr
	pulseSinkEnums sync.Map // uintptr -> *pulseSinkEnum
)

// wrapPulseMainloopLock pins the calling goroutine to its OS thread while it
// holds PulseAudio's pthread_mutex_t, unlocking the OS thread only after
// pa_threaded_mainloop_unlock returns.
func wrapPulseMainloopLock(rawLock, rawUnlock func(uintptr)) (lock, unlock func(uintptr)) {
	lock = func(ml uintptr) {
		runtime.LockOSThread()
		ok := false
		defer func() {
			if !ok {
				runtime.UnlockOSThread()
			}
		}()
		rawLock(ml)
		ok = true
	}
	unlock = func(ml uintptr) {
		defer runtime.UnlockOSThread()
		rawUnlock(ml)
	}
	return lock, unlock
}

func loadPulseAudio() bool {
	pulseAudio.once.Do(func() {
		lib, err := purego.Dlopen("libpulse.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err != nil {
			return
		}
		reg := func(fn any, sym string) (ok bool) {
			defer func() {
				if recover() != nil {
					ok = false
				}
			}()
			purego.RegisterLibFunc(fn, lib, sym)
			return true
		}
		var rawLock, rawUnlock func(m uintptr)
		ok := reg(&pulseAudio.mainloopNew, "pa_threaded_mainloop_new") &&
			reg(&pulseAudio.mainloopFree, "pa_threaded_mainloop_free") &&
			reg(&pulseAudio.mainloopStart, "pa_threaded_mainloop_start") &&
			reg(&pulseAudio.mainloopStop, "pa_threaded_mainloop_stop") &&
			reg(&rawLock, "pa_threaded_mainloop_lock") &&
			reg(&rawUnlock, "pa_threaded_mainloop_unlock") &&
			reg(&pulseAudio.mainloopWait, "pa_threaded_mainloop_wait") &&
			reg(&pulseAudio.mainloopSignal, "pa_threaded_mainloop_signal") &&
			reg(&pulseAudio.mainloopGetAPI, "pa_threaded_mainloop_get_api") &&
			reg(&pulseAudio.contextNew, "pa_context_new") &&
			reg(&pulseAudio.contextUnref, "pa_context_unref") &&
			reg(&pulseAudio.contextSetStateCallback, "pa_context_set_state_callback") &&
			reg(&pulseAudio.contextConnect, "pa_context_connect") &&
			reg(&pulseAudio.contextDisconnect, "pa_context_disconnect") &&
			reg(&pulseAudio.contextGetState, "pa_context_get_state") &&
			reg(&pulseAudio.contextGetServerInfo, "pa_context_get_server_info") &&
			reg(&pulseAudio.contextGetSinkInfoList, "pa_context_get_sink_info_list") &&
			reg(&pulseAudio.operationUnref, "pa_operation_unref") &&
			reg(&pulseAudio.operationGetState, "pa_operation_get_state") &&
			reg(&pulseAudio.streamNew, "pa_stream_new") &&
			reg(&pulseAudio.streamUnref, "pa_stream_unref") &&
			reg(&pulseAudio.streamSetStateCallback, "pa_stream_set_state_callback") &&
			reg(&pulseAudio.streamSetWriteCallback, "pa_stream_set_write_callback") &&
			reg(&pulseAudio.streamConnectPlayback, "pa_stream_connect_playback") &&
			reg(&pulseAudio.streamDisconnect, "pa_stream_disconnect") &&
			reg(&pulseAudio.streamGetState, "pa_stream_get_state") &&
			reg(&pulseAudio.streamWritableSize, "pa_stream_writable_size") &&
			reg(&pulseAudio.streamWrite, "pa_stream_write") &&
			reg(&pulseAudio.streamGetLatency, "pa_stream_get_latency") &&
			reg(&pulseAudio.streamCork, "pa_stream_cork") &&
			reg(&pulseAudio.streamFlush, "pa_stream_flush")
		if !ok {
			return
		}
		// pa_threaded_mainloop_lock acquires a POSIX pthread_mutex_t owned by the
		// calling OS thread; pin the goroutine until mainloopUnlock releases it.
		pulseAudio.mainloopLock, pulseAudio.mainloopUnlock = wrapPulseMainloopLock(rawLock, rawUnlock)
		pulseAudio.notifyCB = purego.NewCallback(func(_, ml uintptr) {
			pulseAudio.mainloopSignal(ml, 0)
		})
		pulseAudio.writeCB = purego.NewCallback(func(_, _, ml uintptr) {
			pulseAudio.mainloopSignal(ml, 0)
		})
		pulseAudio.serverCB = purego.NewCallback(func(_ uintptr, info *paServerInfo, id uintptr) {
			if v, ok := pulseSinkEnums.Load(id); ok {
				st := v.(*pulseSinkEnum)
				if info != nil {
					st.defaultSink = pulseCString(info.defaultSinkName)
				}
				st.done = true
				pulseAudio.mainloopSignal(st.ml, 0)
			}
		})
		pulseAudio.sinkListCB = purego.NewCallback(func(_ uintptr, info *paSinkInfo, eol int32, id uintptr) {
			if v, ok := pulseSinkEnums.Load(id); ok {
				st := v.(*pulseSinkEnum)
				if eol != 0 {
					st.done = true
					pulseAudio.mainloopSignal(st.ml, 0)
					return
				}
				if info != nil {
					name := pulseCString(info.name)
					if name != "" {
						desc := pulseCString(info.description)
						if desc == "" {
							desc = name
						}
						st.devices = append(st.devices, driver.AudioOutputDevice{ID: name, Name: desc})
					}
				}
			}
		})
		pulseAudio.ok = true
	})
	return pulseAudio.ok
}

func pulseCString(p *byte) string {
	if p == nil {
		return ""
	}
	const maxLen = 1 << 16
	b := unsafe.Slice(p, maxLen)
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return ""
}

// AudioOutputDevices implements driver.AudioDeviceProvider for the Linux backend
// by querying PulseAudio (or PipeWire's PulseAudio compatibility layer) sinks.
func (*window) AudioOutputDevices() []driver.AudioOutputDevice {
	return pulseOutputDevices()
}

func pulseOutputDevices() []driver.AudioOutputDevice {
	if !loadPulseAudio() {
		return nil
	}
	ml := pulseAudio.mainloopNew()
	if ml == 0 {
		return nil
	}
	api := pulseAudio.mainloopGetAPI(ml)
	if api == 0 {
		pulseAudio.mainloopFree(ml)
		return nil
	}
	appName := []byte("nsgo\x00")
	ctx := pulseAudio.contextNew(api, &appName[0])
	runtime.KeepAlive(appName)
	if ctx == 0 {
		pulseAudio.mainloopFree(ml)
		return nil
	}
	pulseAudio.contextSetStateCallback(ctx, pulseAudio.notifyCB, ml)
	pulseAudio.mainloopLock(ml)
	if pulseAudio.mainloopStart(ml) < 0 {
		pulseAudio.contextSetStateCallback(ctx, 0, 0)
		pulseAudio.contextUnref(ctx)
		pulseAudio.mainloopUnlock(ml)
		pulseAudio.mainloopFree(ml)
		return nil
	}
	cleanup := func() {
		pulseAudio.contextSetStateCallback(ctx, 0, 0)
		pulseAudio.contextDisconnect(ctx)
		pulseAudio.contextUnref(ctx)
		pulseAudio.mainloopUnlock(ml)
		pulseAudio.mainloopStop(ml)
		pulseAudio.mainloopFree(ml)
	}
	if pulseAudio.contextConnect(ctx, nil, 0, 0) < 0 {
		cleanup()
		return nil
	}
	for {
		st := pulseAudio.contextGetState(ctx)
		if st == paContextReady {
			break
		}
		if st == paContextFailed || st == paContextTerminated {
			cleanup()
			return nil
		}
		pulseAudio.mainloopWait(ml)
	}

	id := pulseSinkNext.Add(1)
	state := &pulseSinkEnum{ml: ml}
	pulseSinkEnums.Store(id, state)
	defer pulseSinkEnums.Delete(id)

	waitOp := func(op uintptr) {
		if op == 0 {
			return
		}
		defer pulseAudio.operationUnref(op)
		for !state.done && pulseAudio.operationGetState(op) == paOperationRunning {
			if st := pulseAudio.contextGetState(ctx); st == paContextFailed || st == paContextTerminated {
				break
			}
			pulseAudio.mainloopWait(ml)
		}
	}

	state.done = false
	waitOp(pulseAudio.contextGetServerInfo(ctx, pulseAudio.serverCB, id))
	state.done = false
	waitOp(pulseAudio.contextGetSinkInfoList(ctx, pulseAudio.sinkListCB, id))
	cleanup()

	for i := range state.devices {
		if state.devices[i].ID == state.defaultSink {
			state.devices[i].Default = true
		}
	}
	return state.devices
}

// openPulseAudioOutput opens a pull PCM output targeting a specific PulseAudio
// sink name so per-stream output device selection leaves the system default alone.
func openPulseAudioOutput(c driver.AudioOutputConfig) (driver.AudioOutput, error) {
	if !loadPulseAudio() {
		return nil, driver.ErrAudioNoDevice
	}
	if !slices.ContainsFunc(pulseOutputDevices(), func(d driver.AudioOutputDevice) bool { return d.ID == c.Device }) {
		return nil, driver.ErrAudioNoDevice
	}

	ml := pulseAudio.mainloopNew()
	if ml == 0 {
		return nil, fmt.Errorf("nsgo: audio: pa_threaded_mainloop_new failed")
	}
	api := pulseAudio.mainloopGetAPI(ml)
	if api == 0 {
		pulseAudio.mainloopFree(ml)
		return nil, fmt.Errorf("nsgo: audio: pa_threaded_mainloop_get_api failed")
	}
	appName := []byte("nsgo\x00")
	ctx := pulseAudio.contextNew(api, &appName[0])
	runtime.KeepAlive(appName)
	if ctx == 0 {
		pulseAudio.mainloopFree(ml)
		return nil, fmt.Errorf("nsgo: audio: pa_context_new failed")
	}
	pulseAudio.contextSetStateCallback(ctx, pulseAudio.notifyCB, ml)
	pulseAudio.mainloopLock(ml)
	if pulseAudio.mainloopStart(ml) < 0 {
		pulseAudio.contextSetStateCallback(ctx, 0, 0)
		pulseAudio.contextUnref(ctx)
		pulseAudio.mainloopUnlock(ml)
		pulseAudio.mainloopFree(ml)
		return nil, fmt.Errorf("nsgo: audio: pa_threaded_mainloop_start failed")
	}
	failLocked := func(stream uintptr, err error) (driver.AudioOutput, error) {
		if stream != 0 {
			pulseAudio.streamSetWriteCallback(stream, 0, 0)
			pulseAudio.streamSetStateCallback(stream, 0, 0)
			pulseAudio.streamDisconnect(stream)
			pulseAudio.streamUnref(stream)
		}
		pulseAudio.contextSetStateCallback(ctx, 0, 0)
		pulseAudio.contextDisconnect(ctx)
		pulseAudio.contextUnref(ctx)
		pulseAudio.mainloopUnlock(ml)
		pulseAudio.mainloopStop(ml)
		pulseAudio.mainloopFree(ml)
		return nil, err
	}
	if pulseAudio.contextConnect(ctx, nil, 0, 0) < 0 {
		return failLocked(0, fmt.Errorf("nsgo: audio: pa_context_connect failed"))
	}
	for {
		st := pulseAudio.contextGetState(ctx)
		if st == paContextReady {
			break
		}
		if st == paContextFailed || st == paContextTerminated {
			return failLocked(0, fmt.Errorf("nsgo: audio: PulseAudio context failed"))
		}
		pulseAudio.mainloopWait(ml)
	}

	ss := paSampleSpec{format: paSampleFloat32LE, rate: uint32(c.SampleRate), channels: uint8(c.Channels)}
	streamName := []byte("nsgo-pcm\x00")
	stream := pulseAudio.streamNew(ctx, &streamName[0], &ss, 0)
	runtime.KeepAlive(streamName)
	runtime.KeepAlive(&ss)
	if stream == 0 {
		return failLocked(0, fmt.Errorf("nsgo: audio: pa_stream_new failed"))
	}
	pulseAudio.streamSetStateCallback(stream, pulseAudio.notifyCB, ml)
	pulseAudio.streamSetWriteCallback(stream, pulseAudio.writeCB, ml)

	latUs := pcmoutput.LatencyCandidates(c.Latency)[0]
	frameBytes := c.Channels * 4
	bufFrames := max(int(int64(c.SampleRate)*int64(latUs)/1_000_000), 256)
	periodFrames := max(bufFrames/4, 128)
	attr := paBufferAttr{
		maxlength: ^uint32(0),
		tlength:   uint32(bufFrames * frameBytes),
		prebuf:    ^uint32(0),
		minreq:    uint32(periodFrames * frameBytes),
		fragsize:  ^uint32(0),
	}
	devBytes := append([]byte(c.Device), 0)
	flags := uint32(paStreamStartCorked | paStreamInterpolateTim | paStreamAutoTimingUpd | paStreamAdjustLatency)
	if pulseAudio.streamConnectPlayback(stream, &devBytes[0], &attr, flags, 0, 0) < 0 {
		runtime.KeepAlive(devBytes)
		runtime.KeepAlive(&attr)
		return failLocked(stream, driver.ErrAudioNoDevice)
	}
	runtime.KeepAlive(devBytes)
	runtime.KeepAlive(&attr)

	for {
		st := pulseAudio.streamGetState(stream)
		if st == paStreamReady {
			break
		}
		if st == paStreamFailed || st == paStreamTerminated {
			return failLocked(stream, driver.ErrAudioNoDevice)
		}
		pulseAudio.mainloopWait(ml)
	}
	pulseAudio.mainloopUnlock(ml)

	dev := &pulseOutputDevice{
		ml:           ml,
		ctx:          ctx,
		stream:       stream,
		sampleRate:   c.SampleRate,
		channels:     c.Channels,
		bufferFrames: bufFrames,
		periodFrames: periodFrames,
	}
	return pcmoutput.New(dev, c), nil
}

type pulseOutputDevice struct {
	ml           uintptr
	ctx          uintptr
	stream       uintptr
	sampleRate   int
	channels     int
	bufferFrames int
	periodFrames int
}

func (d *pulseOutputDevice) BufferFrames() int { return d.bufferFrames }
func (d *pulseOutputDevice) PeriodFrames() int { return d.periodFrames }

func (d *pulseOutputDevice) Prepare() error {
	if d.stream == 0 {
		return pcmoutput.ErrDisconnected
	}
	pulseAudio.mainloopLock(d.ml)
	defer pulseAudio.mainloopUnlock(d.ml)
	if pulseAudio.contextGetState(d.ctx) != paContextReady || pulseAudio.streamGetState(d.stream) != paStreamReady {
		return pcmoutput.ErrDisconnected
	}
	if op := pulseAudio.streamCork(d.stream, 0, 0, 0); op != 0 {
		pulseAudio.operationUnref(op)
	}
	return nil
}

func (d *pulseOutputDevice) AvailDelay() (int, int64, bool, error) {
	if d.stream == 0 {
		return 0, 0, false, pcmoutput.ErrDisconnected
	}
	pulseAudio.mainloopLock(d.ml)
	defer pulseAudio.mainloopUnlock(d.ml)
	if pulseAudio.contextGetState(d.ctx) != paContextReady || pulseAudio.streamGetState(d.stream) != paStreamReady {
		return 0, 0, false, pcmoutput.ErrDisconnected
	}
	writable := pulseAudio.streamWritableSize(d.stream)
	if writable == ^uintptr(0) {
		return 0, 0, false, pcmoutput.ErrDisconnected
	}
	frameBytes := uintptr(d.channels * 4)
	avail := int(writable / frameBytes)
	var usec uint64
	var negative int32
	if pulseAudio.streamGetLatency(d.stream, &usec, &negative) == 0 && negative == 0 {
		delayFrames := int64(usec) * int64(d.sampleRate) / 1_000_000
		return avail, delayFrames, true, nil
	}
	return avail, 0, false, nil
}

func (d *pulseOutputDevice) Wait(timeout time.Duration) (bool, error) {
	if d.stream == 0 {
		return false, pcmoutput.ErrDisconnected
	}
	deadline := time.Now().Add(timeout)
	for {
		avail, _, _, err := d.AvailDelay()
		if err != nil {
			return false, err
		}
		if avail > 0 {
			return true, nil
		}
		rem := time.Until(deadline)
		if rem <= 0 {
			return false, nil
		}
		time.Sleep(min(rem, 2*time.Millisecond))
	}
}

func (d *pulseOutputDevice) Write(samples []float32) (int, error) {
	if d.stream == 0 {
		return 0, pcmoutput.ErrDisconnected
	}
	frames := len(samples) / d.channels
	if frames <= 0 {
		return 0, nil
	}
	pulseAudio.mainloopLock(d.ml)
	defer pulseAudio.mainloopUnlock(d.ml)
	if pulseAudio.contextGetState(d.ctx) != paContextReady || pulseAudio.streamGetState(d.stream) != paStreamReady {
		return 0, pcmoutput.ErrDisconnected
	}
	writable := pulseAudio.streamWritableSize(d.stream)
	if writable == ^uintptr(0) {
		return 0, pcmoutput.ErrDisconnected
	}
	frameBytes := uintptr(d.channels * 4)
	maxFrames := int(writable / frameBytes)
	if maxFrames <= 0 {
		return 0, pcmoutput.ErrAgain
	}
	if frames > maxFrames {
		frames = maxFrames
	}
	nbytes := uintptr(frames) * frameBytes
	if pulseAudio.streamWrite(d.stream, unsafe.Pointer(&samples[0]), nbytes, 0, 0, paSeekRelative) < 0 {
		return 0, pcmoutput.ErrDisconnected
	}
	return frames, nil
}

func (d *pulseOutputDevice) Drop() {
	if d.stream == 0 {
		return
	}
	pulseAudio.mainloopLock(d.ml)
	if op := pulseAudio.streamCork(d.stream, 1, 0, 0); op != 0 {
		pulseAudio.operationUnref(op)
	}
	if op := pulseAudio.streamFlush(d.stream, 0, 0); op != 0 {
		pulseAudio.operationUnref(op)
	}
	pulseAudio.mainloopUnlock(d.ml)
}

func (d *pulseOutputDevice) Close() {
	if d.stream == 0 {
		return
	}
	pulseAudio.mainloopLock(d.ml)
	pulseAudio.streamSetWriteCallback(d.stream, 0, 0)
	pulseAudio.streamSetStateCallback(d.stream, 0, 0)
	pulseAudio.streamDisconnect(d.stream)
	pulseAudio.streamUnref(d.stream)
	pulseAudio.contextSetStateCallback(d.ctx, 0, 0)
	pulseAudio.contextDisconnect(d.ctx)
	pulseAudio.contextUnref(d.ctx)
	pulseAudio.mainloopUnlock(d.ml)
	pulseAudio.mainloopStop(d.ml)
	pulseAudio.mainloopFree(d.ml)
	d.stream, d.ctx, d.ml = 0, 0, 0
}

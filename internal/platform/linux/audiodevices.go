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
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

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

func loadPulseAudio() bool {
	pulseAudio.once.Do(func() {
		lib, err := purego.Dlopen("libpulse.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err != nil {
			return
		}
		reg := func(fn *uintptr, sym string) (ok bool) {
			defer func() {
				if recover() != nil {
					ok = false
				}
			}()
			bindSym(fn, lib, sym)
			return true
		}
		ok := reg(&ffi.Sym.PaThreadedMainloopNew, "pa_threaded_mainloop_new") &&
			reg(&ffi.Sym.PaThreadedMainloopFree, "pa_threaded_mainloop_free") &&
			reg(&ffi.Sym.PaThreadedMainloopStart, "pa_threaded_mainloop_start") &&
			reg(&ffi.Sym.PaThreadedMainloopStop, "pa_threaded_mainloop_stop") &&
			reg(&ffi.Sym.PaThreadedMainloopLock, "pa_threaded_mainloop_lock") &&
			reg(&ffi.Sym.PaThreadedMainloopUnlock, "pa_threaded_mainloop_unlock") &&
			reg(&ffi.Sym.PaThreadedMainloopWait, "pa_threaded_mainloop_wait") &&
			reg(&ffi.Sym.PaThreadedMainloopSignal, "pa_threaded_mainloop_signal") &&
			reg(&ffi.Sym.PaThreadedMainloopGetApi, "pa_threaded_mainloop_get_api") &&
			reg(&ffi.Sym.PaContextNew, "pa_context_new") &&
			reg(&ffi.Sym.PaContextUnref, "pa_context_unref") &&
			reg(&ffi.Sym.PaContextSetStateCallback, "pa_context_set_state_callback") &&
			reg(&ffi.Sym.PaContextConnect, "pa_context_connect") &&
			reg(&ffi.Sym.PaContextDisconnect, "pa_context_disconnect") &&
			reg(&ffi.Sym.PaContextGetState, "pa_context_get_state") &&
			reg(&ffi.Sym.PaContextGetServerInfo, "pa_context_get_server_info") &&
			reg(&ffi.Sym.PaContextGetSinkInfoList, "pa_context_get_sink_info_list") &&
			reg(&ffi.Sym.PaOperationUnref, "pa_operation_unref") &&
			reg(&ffi.Sym.PaOperationGetState, "pa_operation_get_state") &&
			reg(&ffi.Sym.PaStreamNew, "pa_stream_new") &&
			reg(&ffi.Sym.PaStreamUnref, "pa_stream_unref") &&
			reg(&ffi.Sym.PaStreamSetStateCallback, "pa_stream_set_state_callback") &&
			reg(&ffi.Sym.PaStreamSetWriteCallback, "pa_stream_set_write_callback") &&
			reg(&ffi.Sym.PaStreamConnectPlayback, "pa_stream_connect_playback") &&
			reg(&ffi.Sym.PaStreamDisconnect, "pa_stream_disconnect") &&
			reg(&ffi.Sym.PaStreamGetState, "pa_stream_get_state") &&
			reg(&ffi.Sym.PaStreamWritableSize, "pa_stream_writable_size") &&
			reg(&ffi.Sym.PaStreamWrite, "pa_stream_write") &&
			reg(&ffi.Sym.PaStreamGetLatency, "pa_stream_get_latency") &&
			reg(&ffi.Sym.PaStreamCork, "pa_stream_cork") &&
			reg(&ffi.Sym.PaStreamFlush, "pa_stream_flush")
		if !ok {
			return
		}
		pulseAudio.notifyCB = ffi.PulseNotify(func(_, ml uintptr) {
			ffi.PaThreadedMainloopSignal(ml, 0)
		})
		pulseAudio.writeCB = ffi.PulseWrite(func(_, _, ml uintptr) {
			ffi.PaThreadedMainloopSignal(ml, 0)
		})
		pulseAudio.serverCB = ffi.PulseServerInfo(func(_ uintptr, p unsafe.Pointer, id uintptr) {
			info := (*paServerInfo)(p)
			if v, ok := pulseSinkEnums.Load(id); ok {
				st := v.(*pulseSinkEnum)
				if info != nil {
					st.defaultSink = pulseCString(info.defaultSinkName)
				}
				st.done = true
				ffi.PaThreadedMainloopSignal(st.ml, 0)
			}
		})
		pulseAudio.sinkListCB = ffi.PulseSinkInfo(func(_ uintptr, p unsafe.Pointer, eol int32, id uintptr) {
			info := (*paSinkInfo)(p)
			if v, ok := pulseSinkEnums.Load(id); ok {
				st := v.(*pulseSinkEnum)
				if eol != 0 {
					st.done = true
					ffi.PaThreadedMainloopSignal(st.ml, 0)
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
	ml := ffi.PaThreadedMainloopNew()
	if ml == 0 {
		return nil
	}
	api := ffi.PaThreadedMainloopGetApi(ml)
	if api == 0 {
		ffi.PaThreadedMainloopFree(ml)
		return nil
	}
	appName := []byte("nsgo\x00")
	ctx := ffi.PaContextNew(api, &appName[0])
	runtime.KeepAlive(appName)
	if ctx == 0 {
		ffi.PaThreadedMainloopFree(ml)
		return nil
	}
	ffi.PaContextSetStateCallback(ctx, pulseAudio.notifyCB, ml)
	ffi.PaThreadedMainloopLock(ml)
	if ffi.PaThreadedMainloopStart(ml) < 0 {
		ffi.PaContextSetStateCallback(ctx, 0, 0)
		ffi.PaContextUnref(ctx)
		ffi.PaThreadedMainloopUnlock(ml)
		ffi.PaThreadedMainloopFree(ml)
		return nil
	}
	cleanup := func() {
		ffi.PaContextSetStateCallback(ctx, 0, 0)
		ffi.PaContextDisconnect(ctx)
		ffi.PaContextUnref(ctx)
		ffi.PaThreadedMainloopUnlock(ml)
		ffi.PaThreadedMainloopStop(ml)
		ffi.PaThreadedMainloopFree(ml)
	}
	if ffi.PaContextConnect(ctx, nil, 0, 0) < 0 {
		cleanup()
		return nil
	}
	for {
		st := ffi.PaContextGetState(ctx)
		if st == paContextReady {
			break
		}
		if st == paContextFailed || st == paContextTerminated {
			cleanup()
			return nil
		}
		ffi.PaThreadedMainloopWait(ml)
	}

	id := pulseSinkNext.Add(1)
	state := &pulseSinkEnum{ml: ml}
	pulseSinkEnums.Store(id, state)
	defer pulseSinkEnums.Delete(id)

	waitOp := func(op uintptr) {
		if op == 0 {
			return
		}
		defer ffi.PaOperationUnref(op)
		for !state.done && ffi.PaOperationGetState(op) == paOperationRunning {
			if st := ffi.PaContextGetState(ctx); st == paContextFailed || st == paContextTerminated {
				break
			}
			ffi.PaThreadedMainloopWait(ml)
		}
	}

	state.done = false
	waitOp(ffi.PaContextGetServerInfo(ctx, pulseAudio.serverCB, id))
	state.done = false
	waitOp(ffi.PaContextGetSinkInfoList(ctx, pulseAudio.sinkListCB, id))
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

	ml := ffi.PaThreadedMainloopNew()
	if ml == 0 {
		return nil, fmt.Errorf("nsgo: audio: pa_threaded_mainloop_new failed")
	}
	api := ffi.PaThreadedMainloopGetApi(ml)
	if api == 0 {
		ffi.PaThreadedMainloopFree(ml)
		return nil, fmt.Errorf("nsgo: audio: pa_threaded_mainloop_get_api failed")
	}
	appName := []byte("nsgo\x00")
	ctx := ffi.PaContextNew(api, &appName[0])
	runtime.KeepAlive(appName)
	if ctx == 0 {
		ffi.PaThreadedMainloopFree(ml)
		return nil, fmt.Errorf("nsgo: audio: pa_context_new failed")
	}
	ffi.PaContextSetStateCallback(ctx, pulseAudio.notifyCB, ml)
	ffi.PaThreadedMainloopLock(ml)
	if ffi.PaThreadedMainloopStart(ml) < 0 {
		ffi.PaContextSetStateCallback(ctx, 0, 0)
		ffi.PaContextUnref(ctx)
		ffi.PaThreadedMainloopUnlock(ml)
		ffi.PaThreadedMainloopFree(ml)
		return nil, fmt.Errorf("nsgo: audio: pa_threaded_mainloop_start failed")
	}
	failLocked := func(stream uintptr, err error) (driver.AudioOutput, error) {
		if stream != 0 {
			ffi.PaStreamSetWriteCallback(stream, 0, 0)
			ffi.PaStreamSetStateCallback(stream, 0, 0)
			ffi.PaStreamDisconnect(stream)
			ffi.PaStreamUnref(stream)
		}
		ffi.PaContextSetStateCallback(ctx, 0, 0)
		ffi.PaContextDisconnect(ctx)
		ffi.PaContextUnref(ctx)
		ffi.PaThreadedMainloopUnlock(ml)
		ffi.PaThreadedMainloopStop(ml)
		ffi.PaThreadedMainloopFree(ml)
		return nil, err
	}
	if ffi.PaContextConnect(ctx, nil, 0, 0) < 0 {
		return failLocked(0, fmt.Errorf("nsgo: audio: pa_context_connect failed"))
	}
	for {
		st := ffi.PaContextGetState(ctx)
		if st == paContextReady {
			break
		}
		if st == paContextFailed || st == paContextTerminated {
			return failLocked(0, fmt.Errorf("nsgo: audio: PulseAudio context failed"))
		}
		ffi.PaThreadedMainloopWait(ml)
	}

	ss := paSampleSpec{format: paSampleFloat32LE, rate: uint32(c.SampleRate), channels: uint8(c.Channels)}
	streamName := []byte("nsgo-pcm\x00")
	stream := paStreamNew(ctx, &streamName[0], &ss, 0)
	runtime.KeepAlive(streamName)
	runtime.KeepAlive(&ss)
	if stream == 0 {
		return failLocked(0, fmt.Errorf("nsgo: audio: pa_stream_new failed"))
	}
	ffi.PaStreamSetStateCallback(stream, pulseAudio.notifyCB, ml)
	ffi.PaStreamSetWriteCallback(stream, pulseAudio.writeCB, ml)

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
	if paStreamConnectPlayback(stream, &devBytes[0], &attr, flags, 0, 0) < 0 {
		runtime.KeepAlive(devBytes)
		runtime.KeepAlive(&attr)
		return failLocked(stream, driver.ErrAudioNoDevice)
	}
	runtime.KeepAlive(devBytes)
	runtime.KeepAlive(&attr)

	for {
		st := ffi.PaStreamGetState(stream)
		if st == paStreamReady {
			break
		}
		if st == paStreamFailed || st == paStreamTerminated {
			return failLocked(stream, driver.ErrAudioNoDevice)
		}
		ffi.PaThreadedMainloopWait(ml)
	}
	ffi.PaThreadedMainloopUnlock(ml)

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
	ffi.PaThreadedMainloopLock(d.ml)
	defer ffi.PaThreadedMainloopUnlock(d.ml)
	if ffi.PaContextGetState(d.ctx) != paContextReady || ffi.PaStreamGetState(d.stream) != paStreamReady {
		return pcmoutput.ErrDisconnected
	}
	if op := ffi.PaStreamCork(d.stream, 0, 0, 0); op != 0 {
		ffi.PaOperationUnref(op)
	}
	return nil
}

func (d *pulseOutputDevice) AvailDelay() (int, int64, bool, error) {
	if d.stream == 0 {
		return 0, 0, false, pcmoutput.ErrDisconnected
	}
	ffi.PaThreadedMainloopLock(d.ml)
	defer ffi.PaThreadedMainloopUnlock(d.ml)
	if ffi.PaContextGetState(d.ctx) != paContextReady || ffi.PaStreamGetState(d.stream) != paStreamReady {
		return 0, 0, false, pcmoutput.ErrDisconnected
	}
	writable := ffi.PaStreamWritableSize(d.stream)
	if writable == ^uintptr(0) {
		return 0, 0, false, pcmoutput.ErrDisconnected
	}
	frameBytes := uintptr(d.channels * 4)
	avail := int(writable / frameBytes)
	var usec uint64
	var negative int32
	if ffi.PaStreamGetLatency(d.stream, &usec, &negative) == 0 && negative == 0 {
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
	ffi.PaThreadedMainloopLock(d.ml)
	defer ffi.PaThreadedMainloopUnlock(d.ml)
	if ffi.PaContextGetState(d.ctx) != paContextReady || ffi.PaStreamGetState(d.stream) != paStreamReady {
		return 0, pcmoutput.ErrDisconnected
	}
	writable := ffi.PaStreamWritableSize(d.stream)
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
	if ffi.PaStreamWrite(d.stream, unsafe.Pointer(&samples[0]), nbytes, 0, 0, paSeekRelative) < 0 {
		return 0, pcmoutput.ErrDisconnected
	}
	return frames, nil
}

func (d *pulseOutputDevice) Drop() {
	if d.stream == 0 {
		return
	}
	ffi.PaThreadedMainloopLock(d.ml)
	if op := ffi.PaStreamCork(d.stream, 1, 0, 0); op != 0 {
		ffi.PaOperationUnref(op)
	}
	if op := ffi.PaStreamFlush(d.stream, 0, 0); op != 0 {
		ffi.PaOperationUnref(op)
	}
	ffi.PaThreadedMainloopUnlock(d.ml)
}

func (d *pulseOutputDevice) Close() {
	if d.stream == 0 {
		return
	}
	ffi.PaThreadedMainloopLock(d.ml)
	ffi.PaStreamSetWriteCallback(d.stream, 0, 0)
	ffi.PaStreamSetStateCallback(d.stream, 0, 0)
	ffi.PaStreamDisconnect(d.stream)
	ffi.PaStreamUnref(d.stream)
	ffi.PaContextSetStateCallback(d.ctx, 0, 0)
	ffi.PaContextDisconnect(d.ctx)
	ffi.PaContextUnref(d.ctx)
	ffi.PaThreadedMainloopUnlock(d.ml)
	ffi.PaThreadedMainloopStop(d.ml)
	ffi.PaThreadedMainloopFree(d.ml)
	d.stream, d.ctx, d.ml = 0, 0, 0
}

func paStreamNew(c uintptr, name *byte, ss *paSampleSpec, channelMap uintptr) uintptr {
	return ffi.PaStreamNew(c, name, unsafe.Pointer(ss), channelMap)
}

func paStreamConnectPlayback(s uintptr, dev *byte, attr *paBufferAttr, flags uint32, volume uintptr, syncStream uintptr) int32 {
	return ffi.PaStreamConnectPlayback(s, dev, unsafe.Pointer(attr), flags, volume, syncStream)
}

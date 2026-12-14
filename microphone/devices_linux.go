//go:build linux && !android

package microphone

import (
	"runtime"
	"structs"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	paInvalidIndex        = ^uint32(0)
	paOperationRunning    = 0
	paSubscriptionMaskSrc = 0x0002
	paSubscriptionMaskSrv = 0x0080
)

// paServerInfo matches the prefix of C's struct pa_server_info on 64-bit Linux.
type paServerInfo struct {
	_                 structs.HostLayout
	userName          *byte
	hostName          *byte
	serverVersion     *byte
	serverName        *byte
	sampleSpec        paSampleSpec
	_                 uint32
	defaultSinkName   *byte
	defaultSourceName *byte
}

// paChannelMap matches C's struct pa_channel_map (132 bytes).
type paChannelMap struct {
	_        structs.HostLayout
	channels uint8
	_        [3]byte
	pos      [32]int32
}

// paCVolume matches C's struct pa_cvolume (132 bytes).
type paCVolume struct {
	_        structs.HostLayout
	channels uint8
	_        [3]byte
	values   [32]uint32
}

// paSourceInfo matches the prefix of C's struct pa_source_info on 64-bit Linux
// through monitor_of_sink.
type paSourceInfo struct {
	_             structs.HostLayout
	name          *byte
	index         uint32
	_             uint32
	description   *byte
	sampleSpec    paSampleSpec
	channelMap    paChannelMap
	ownerModule   uint32
	volume        paCVolume
	mute          int32
	monitorOfSink uint32
}

type pulseDeviceOps struct {
	getServerInfo     func(c, cb, userdata uintptr) uintptr
	getSourceInfoList func(c, cb, userdata uintptr) uintptr
	operationUnref    func(op uintptr)
	operationGetState func(op uintptr) int32
	setSubscribeCB    func(c, cb, userdata uintptr)
	subscribe         func(c uintptr, mask uint32, cb, userdata uintptr) uintptr
	serverInfoCB      uintptr
	sourceInfoListCB  uintptr
	subscribeCB       uintptr
}

var pulseDeviceLib struct {
	once sync.Once
	ok   bool
	ops  pulseDeviceOps
}

type pulseEnumState struct {
	ml            uintptr
	defaultSource string
	devices       []Device
	done          bool
}

var (
	pulseEnumNext atomic.Uintptr
	pulseEnums    sync.Map // uintptr -> *pulseEnumState
)

func loadPulseDeviceOps() bool {
	if loadPulse() != nil {
		return false
	}
	pulseDeviceLib.once.Do(func() {
		lib, err := purego.Dlopen("libpulse.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err != nil {
			return
		}
		register := func(fn any, sym string) (ok bool) {
			defer func() {
				if recover() != nil {
					ok = false
				}
			}()
			purego.RegisterLibFunc(fn, lib, sym)
			return true
		}
		if !register(&pulseDeviceLib.ops.getServerInfo, "pa_context_get_server_info") ||
			!register(&pulseDeviceLib.ops.getSourceInfoList, "pa_context_get_source_info_list") ||
			!register(&pulseDeviceLib.ops.operationUnref, "pa_operation_unref") ||
			!register(&pulseDeviceLib.ops.operationGetState, "pa_operation_get_state") ||
			!register(&pulseDeviceLib.ops.setSubscribeCB, "pa_context_set_subscribe_callback") ||
			!register(&pulseDeviceLib.ops.subscribe, "pa_context_subscribe") {
			return
		}
		pulseDeviceLib.ops.serverInfoCB = purego.NewCallback(func(_ uintptr, info *paServerInfo, id uintptr) {
			if v, ok := pulseEnums.Load(id); ok {
				st := v.(*pulseEnumState)
				if info != nil {
					st.defaultSource = cString(info.defaultSourceName)
				}
				st.done = true
				pulseLib.ops.mainloopSignal(st.ml, 0)
			}
		})
		pulseDeviceLib.ops.sourceInfoListCB = purego.NewCallback(func(_ uintptr, info *paSourceInfo, eol int32, id uintptr) {
			if v, ok := pulseEnums.Load(id); ok {
				st := v.(*pulseEnumState)
				if eol != 0 {
					st.done = true
					pulseLib.ops.mainloopSignal(st.ml, 0)
					return
				}
				if info != nil && info.monitorOfSink == paInvalidIndex {
					name := cString(info.name)
					if name != "" {
						desc := cString(info.description)
						if desc == "" {
							desc = name
						}
						st.devices = append(st.devices, Device{ID: name, Name: desc})
					}
				}
			}
		})
		pulseDeviceLib.ops.subscribeCB = purego.NewCallback(func(_ uintptr, _ uint32, _ uint32, _ uintptr) {
			if !reachable() {
				devicesChanged()
			}
		})
		pulseDeviceLib.ok = true
	})
	return pulseDeviceLib.ok
}

func cString(p *byte) string {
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

// systemDevices lists real PulseAudio (or PipeWire-Pulse) capture sources,
// excluding sink monitors, and marks the server's default source.
func systemDevices() []Device {
	if !loadPulseDeviceOps() {
		return nil
	}
	ops := pulseLib.ops
	dops := pulseDeviceLib.ops

	ml := ops.mainloopNew()
	if ml == 0 {
		return nil
	}
	api := ops.mainloopGetAPI(ml)
	if api == 0 {
		ops.mainloopFree(ml)
		return nil
	}
	appName := []byte("nsgo\x00")
	ctx := ops.contextNew(api, &appName[0])
	runtime.KeepAlive(appName)
	if ctx == 0 {
		ops.mainloopFree(ml)
		return nil
	}
	ops.contextSetStateCallback(ctx, ops.notifyCB, ml)
	ops.mainloopLock(ml)
	if ops.mainloopStart(ml) < 0 {
		ops.contextSetStateCallback(ctx, 0, 0)
		ops.contextUnref(ctx)
		ops.mainloopUnlock(ml)
		ops.mainloopFree(ml)
		return nil
	}
	cleanup := func() {
		ops.contextSetStateCallback(ctx, 0, 0)
		ops.contextDisconnect(ctx)
		ops.contextUnref(ctx)
		ops.mainloopUnlock(ml)
		ops.mainloopStop(ml)
		ops.mainloopFree(ml)
	}
	if ops.contextConnect(ctx, nil, paContextNoFlags, 0) < 0 {
		cleanup()
		return nil
	}
	for {
		st := ops.contextGetState(ctx)
		if st == paContextReady {
			break
		}
		if st == paContextFailed || st == paContextTerminated {
			cleanup()
			return nil
		}
		ops.mainloopWait(ml)
	}

	id := pulseEnumNext.Add(1)
	state := &pulseEnumState{ml: ml}
	pulseEnums.Store(id, state)
	defer pulseEnums.Delete(id)

	waitOp := func(op uintptr) {
		if op == 0 {
			return
		}
		defer dops.operationUnref(op)
		for !state.done && dops.operationGetState(op) == paOperationRunning {
			if st := ops.contextGetState(ctx); st == paContextFailed || st == paContextTerminated {
				break
			}
			ops.mainloopWait(ml)
		}
	}

	state.done = false
	waitOp(dops.getServerInfo(ctx, dops.serverInfoCB, id))
	state.done = false
	waitOp(dops.getSourceInfoList(ctx, dops.sourceInfoListCB, id))

	cleanup()

	for i := range state.devices {
		if state.devices[i].ID == state.defaultSource {
			state.devices[i].Default = true
		}
	}
	return state.devices
}

// watchSystemDevices subscribes to PulseAudio source and server events for the
// life of the process so WatchDevices hears capture devices connecting,
// disconnecting, or changing default.
func watchSystemDevices() {
	if !loadPulseDeviceOps() {
		return
	}
	ops := pulseLib.ops
	dops := pulseDeviceLib.ops

	go func() {
		ml := ops.mainloopNew()
		if ml == 0 {
			return
		}
		api := ops.mainloopGetAPI(ml)
		if api == 0 {
			ops.mainloopFree(ml)
			return
		}
		appName := []byte("nsgo-mic-watch\x00")
		ctx := ops.contextNew(api, &appName[0])
		runtime.KeepAlive(appName)
		if ctx == 0 {
			ops.mainloopFree(ml)
			return
		}
		ops.contextSetStateCallback(ctx, ops.notifyCB, ml)
		ops.mainloopLock(ml)
		if ops.mainloopStart(ml) < 0 {
			ops.contextSetStateCallback(ctx, 0, 0)
			ops.contextUnref(ctx)
			ops.mainloopUnlock(ml)
			ops.mainloopFree(ml)
			return
		}
		if ops.contextConnect(ctx, nil, paContextNoFlags, 0) < 0 {
			ops.contextSetStateCallback(ctx, 0, 0)
			ops.contextDisconnect(ctx)
			ops.contextUnref(ctx)
			ops.mainloopUnlock(ml)
			ops.mainloopStop(ml)
			ops.mainloopFree(ml)
			return
		}
		for {
			st := ops.contextGetState(ctx)
			if st == paContextReady {
				break
			}
			if st == paContextFailed || st == paContextTerminated {
				ops.contextSetStateCallback(ctx, 0, 0)
				ops.contextDisconnect(ctx)
				ops.contextUnref(ctx)
				ops.mainloopUnlock(ml)
				ops.mainloopStop(ml)
				ops.mainloopFree(ml)
				return
			}
			ops.mainloopWait(ml)
		}
		dops.setSubscribeCB(ctx, dops.subscribeCB, 0)
		if op := dops.subscribe(ctx, paSubscriptionMaskSrc|paSubscriptionMaskSrv, 0, 0); op != 0 {
			dops.operationUnref(op)
		}
		ops.mainloopUnlock(ml)
		// Keep the subscription context alive for the life of the process.
		select {}
	}()
}

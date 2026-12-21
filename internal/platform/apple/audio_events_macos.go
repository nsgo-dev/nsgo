//go:build darwin && !ios

package apple

import (
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

type macAudioRouteWatcher struct {
	audio *Audio
	mu    sync.Mutex
	prev  uint32
}

var (
	macRouteNextID atomic.Uintptr
	macRoutes      sync.Map // uintptr -> *macAudioRouteWatcher
	macRouteOnce   sync.Once
	macRouteFuncs  struct {
		add    func(uint32, *pcmHardwareProperty, uintptr, uintptr) int32
		remove func(uint32, *pcmHardwareProperty, uintptr, uintptr) int32
		get    func(uint32, *pcmHardwareProperty, uint32, unsafe.Pointer, *uint32, unsafe.Pointer) int32
		cb     uintptr
	}
	macPropDeviceAlive = pcmHardwareProperty{0x6c69766e, 0x676c6f62, 0} // 'livn', 'glob', main element
)

func loadMacRouteFuncs() {
	macRouteOnce.Do(func() {
		lib := load("/System/Library/Frameworks/CoreAudio.framework/CoreAudio")
		purego.RegisterLibFunc(&macRouteFuncs.add, lib, "AudioObjectAddPropertyListener")
		purego.RegisterLibFunc(&macRouteFuncs.remove, lib, "AudioObjectRemovePropertyListener")
		purego.RegisterLibFunc(&macRouteFuncs.get, lib, "AudioObjectGetPropertyData")
		macRouteFuncs.cb = purego.NewCallback(func(_ uint32, num uint32, prop *pcmHardwareProperty, id uintptr) int32 {
			if v, ok := macRoutes.Load(id); ok {
				v.(*macAudioRouteWatcher).changed(num, prop)
			}
			return 0
		})
	})
}

func macDefaultOutputDevice() uint32 {
	const systemObject = 1
	var dev uint32
	size := uint32(unsafe.Sizeof(dev))
	if macRouteFuncs.get(systemObject, &pcmDefaultDevice, 0, nil, &size, unsafe.Pointer(&dev)) != 0 {
		return 0
	}
	return dev
}

func macAudioDeviceAlive(dev uint32) bool {
	if dev == 0 {
		return false
	}
	var alive uint32
	size := uint32(unsafe.Sizeof(alive))
	if macRouteFuncs.get(dev, &macPropDeviceAlive, 0, nil, &size, unsafe.Pointer(&alive)) != 0 {
		return false
	}
	return alive != 0
}

// classifyMacRouteChange maps a default output device transition to DeviceUnavailable (previous device gone or none available) or NewDevice.
func classifyMacRouteChange(prev, next uint32, prevAlive bool) (driver.AudioRouteChange, bool) {
	if next == prev {
		return 0, false
	}
	if next == 0 || (prev != 0 && !prevAlive) {
		return driver.AudioRouteDeviceUnavailable, true
	}
	return driver.AudioRouteNewDevice, true
}

func (w *macAudioRouteWatcher) changed(num uint32, prop *pcmHardwareProperty) {
	next := macDefaultOutputDevice()
	w.mu.Lock()
	prev := w.prev
	w.prev = next
	w.mu.Unlock()
	prevAlive := prev != 0 && macAudioDeviceAlive(prev)
	change, ok := classifyMacRouteChange(prev, next, prevAlive)
	devicesChanged := false
	if prop != nil && num > 0 {
		for _, p := range unsafe.Slice(prop, num) {
			if p.selector == macPropDevices || p.selector == macPropDefaultOutputDevice {
				devicesChanged = true
				break
			}
		}
	}
	OnMain(func() {
		if w.audio.closed {
			return
		}
		if ok {
			w.audio.report(0, driver.AudioEvent{Phase: driver.AudioRouteChanged, RouteChange: change})
		}
		if devicesChanged || ok {
			w.audio.report(0, driver.AudioEvent{Phase: driver.AudioOutputDevicesChanged})
		}
	})
}

// watchPlatformEvents listens for CoreAudio device list and default output changes on macOS.
func (a *Audio) watchPlatformEvents() {
	loadMacRouteFuncs()
	const systemObject = 1
	id := macRouteNextID.Add(1)
	w := &macAudioRouteWatcher{audio: a, prev: macDefaultOutputDevice()}
	macRoutes.Store(id, w)
	addedDefault := macRouteFuncs.add(systemObject, &pcmDefaultDevice, macRouteFuncs.cb, id) == 0
	addedDevices := macRouteFuncs.add(systemObject, &pcmAllDevices, macRouteFuncs.cb, id) == 0
	if !addedDefault && !addedDevices {
		macRoutes.Delete(id)
		return
	}
	a.stopObservers = append(a.stopObservers, func() {
		if addedDefault {
			macRouteFuncs.remove(systemObject, &pcmDefaultDevice, macRouteFuncs.cb, id)
		}
		if addedDevices {
			macRouteFuncs.remove(systemObject, &pcmAllDevices, macRouteFuncs.cb, id)
		}
		macRoutes.Delete(id)
	})
}

func applyPlayerOutputDevice(player objc.ID, uid string) {
	if player == 0 {
		return
	}
	if !ffi.GetBoolOfSel(player, sel("respondsToSelector:"), sel("setAudioOutputDeviceUniqueID:")) {
		return
	}
	if uid == "" {
		ffi.SendID(player, sel("setAudioOutputDeviceUniqueID:"), objc.ID(0))
		return
	}
	ffi.SendID(player, sel("setAudioOutputDeviceUniqueID:"), NSString(uid))
}

func (a *Audio) applyEngineOutputDevice(uid string) {
	if a.engine == 0 || !loadPCMUnit() {
		return
	}
	node := ffi.GetID(a.engine, sel("outputNode"))
	if node == 0 {
		return
	}
	unit := uintptr(ffi.GetID(node, sel("audioUnit")))
	if unit == 0 {
		return
	}
	var devID uint32
	if uid == "" {
		devID = macDefaultOutputDevice()
	} else if id, ok := macOutputDeviceID(uid); ok {
		devID = id
	}
	if devID != 0 {
		pcmUnit.set(unit, auCurrentDevice, auScopeGlobal, 0, unsafe.Pointer(&devID), uint32(unsafe.Sizeof(devID)))
	}
}

func (a *Audio) setOutputDevice(uid string) {
	a.outputDevice = uid
	for _, p := range a.players {
		applyPlayerOutputDevice(p.player, uid)
	}
	a.queue.push(func() {
		a.engineOutputDevice = uid
		a.applyEngineOutputDevice(uid)
	})
}

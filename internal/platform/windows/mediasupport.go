//go:build windows

package windows

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// mediaSupportHost answers core.CanPlayMedia with a media engine's CanPlayType, which video and audio players are.
type mediaSupportHost struct{}

func init() { driver.MediaSupportHost = mediaSupportHost{} }

// CanPlayMedia asks a media engine of its own, on a thread of its own. Without Media Foundation, as on Windows N without its Media Feature Pack, nothing plays.
func (mediaSupportHost) CanPlayMedia(t driver.MediaType) driver.MediaSupport {
	if err := mfStarted(); err != nil {
		return driver.MediaUnsupported
	}
	notify := newNotify(&iidMediaEngineNotify, func(_, _, _ uintptr) {})
	defer notify.release()
	var attributes *comObject
	if hr, _, _ := mfCreateAttributes.Call(uintptr(unsafe.Pointer(&attributes)), 2); failed(hr) || attributes == nil {
		return driver.MediaMaybe
	}
	defer attributes.release()
	attributes.call(attributesSetUnknown, uintptr(unsafe.Pointer(&mfMediaEngineCallback)), notify.ptr())
	attributes.call(attributesSetUINT32, uintptr(unsafe.Pointer(&mfMediaEngineOutputFormat)), dxgiFormatBGRA)
	engine, err := newMediaEngineOn(0, attributes, mediaCallWait)
	if err != nil {
		return driver.MediaMaybe
	}
	defer engine.close()
	support := driver.MediaMaybe
	if !engine.do(func(obj *comObject) {
		name, _, _ := sysAllocString.Call(uintptr(unsafe.Pointer(wide(t.String()))))
		if name == 0 {
			return
		}
		defer sysFreeString.Call(name)
		// MF_MEDIA_ENGINE_CANPLAY: not supported, maybe and probably, in driver.MediaSupport's order.
		var answer uint32
		if hr := obj.call(meCanPlayType, name, uintptr(unsafe.Pointer(&answer))); !failed(hr) && answer <= uint32(driver.MediaProbably) {
			support = driver.MediaSupport(answer)
		}
	}) {
		return driver.MediaMaybe
	}
	return support
}

// MediaDecoders names Media Foundation, whose media engine does not say which decoder it picks.
func (mediaSupportHost) MediaDecoders(driver.MediaType) []string {
	return []string{"mediafoundation"}
}

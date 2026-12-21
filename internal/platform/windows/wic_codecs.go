//go:build windows

package windows

import (
	"sync"
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

var wicBitmapCodecInfo = parseGUID("e87a44c4-b76e-4c47-8b09-298eb12a2714")

const (
	wicCreateComponentEnumerator = 23
	wicDecoderComponent          = 1
	wicEnumerateDefault          = 0
	wicCodecMatchesMimeType      = 22
	enumUnknownNext              = 3
	wicEnumerationEnd            = 1 // S_FALSE from IEnumUnknown.Next.
)

// Only a completed probe without a matching decoder skips WIC.
var wicMayDecodeWebP = sync.OnceValue(func() bool {
	factory, closeFactory, err := openWICFactory()
	if err != nil {
		return true
	}
	defer closeFactory()
	registered, err := wicHasDecoder(factory, "image/webp")
	return registered || err != nil
})

func wicHasDecoder(factory *comObject, mime string) (bool, error) {
	name, err := syscall.UTF16PtrFromString(mime)
	if err != nil {
		return false, err
	}
	var decoders *comObject
	if hr := ffi.WICCreateComponentEnumerator(factory.ptr(), wicDecoderComponent, wicEnumerateDefault, unsafe.Pointer(&decoders)); failed(hr) || decoders == nil {
		return false, hresultError("windows: enumerate image decoders", hr)
	}
	defer decoders.release()
	var probeError error
	for {
		var decoder *comObject
		hr := ffi.EnumUnknownNext(decoders.ptr(), 1, unsafe.Pointer(&decoder), 0)
		switch uint32(hr) {
		case wicEnumerationEnd:
			return false, probeError
		case sOK:
		default:
			return false, hresultError("windows: read image decoder registration", hr)
		}
		if decoder == nil {
			continue
		}
		var info *comObject
		hr = ffi.ComQueryInterface(decoder.ptr(), unsafe.Pointer(&wicBitmapCodecInfo), unsafe.Pointer(&info))
		decoder.release()
		if failed(hr) || info == nil {
			probeError = hresultError("windows: read image codec info", hr)
			continue
		}
		var matches int32
		hr = ffi.WICCodecMatchesMimeType(info.ptr(), name, &matches)
		info.release()
		if failed(hr) {
			probeError = hresultError("windows: match image codec MIME type", hr)
		} else if matches != 0 {
			return true, nil
		}
	}
}

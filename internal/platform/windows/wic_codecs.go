//go:build windows

package windows

import (
	"maps"
	"slices"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var wicBitmapCodecInfo = parseGUID("e87a44c4-b76e-4c47-8b09-298eb12a2714")

const (
	wicCreateComponentEnumerator = 23
	wicDecoderComponent          = 1
	wicEnumerateDefault          = 0
	wicCodecGetMimeTypes         = 16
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

// wicHasDecoder reports whether a registered decoder reads mime. It compares the codecs' lists, as their MatchesMimeType is not implemented (E_NOTIMPL).
func wicHasDecoder(factory *comObject, mime string) (bool, error) {
	mimes, err := wicDecoderMIMETypes(factory)
	if slices.Contains(mimes, mime) {
		return true, nil
	}
	return false, err
}

// wicDecoderMIMETypes returns the media types of every registered WIC
// decoder, lowercased and sorted, with the error of any decoder it could
// not read.
func wicDecoderMIMETypes(factory *comObject) ([]string, error) {
	mimes := map[string]bool{}
	err := eachWICDecoder(factory, func(info *comObject) error {
		var n uint32
		if hr := info.call(wicCodecGetMimeTypes, 0, 0, uintptr(unsafe.Pointer(&n))); failed(hr) {
			return hresultError("windows: read image codec MIME types", hr)
		}
		if n == 0 {
			return nil
		}
		buf := make([]uint16, n)
		if hr := info.call(wicCodecGetMimeTypes, uintptr(n), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); failed(hr) {
			return hresultError("windows: read image codec MIME types", hr)
		}
		for mime := range strings.SplitSeq(syscall.UTF16ToString(buf), ",") {
			if mime = strings.ToLower(strings.TrimSpace(mime)); mime != "" {
				mimes[mime] = true
			}
		}
		return nil
	})
	return slices.Sorted(maps.Keys(mimes)), err
}

// eachWICDecoder calls fn with the codec info of each registered decoder. It returns an error that stops the
// enumeration, or else the last error from a decoder it skipped.
func eachWICDecoder(factory *comObject, fn func(info *comObject) error) error {
	var decoders *comObject
	if hr := factory.call(wicCreateComponentEnumerator, wicDecoderComponent, wicEnumerateDefault,
		uintptr(unsafe.Pointer(&decoders))); failed(hr) || decoders == nil {
		return hresultError("windows: enumerate image decoders", hr)
	}
	defer decoders.release()
	var probeError error
	for {
		var decoder *comObject
		hr := decoders.call(enumUnknownNext, 1, uintptr(unsafe.Pointer(&decoder)), 0)
		switch uint32(hr) {
		case wicEnumerationEnd:
			return probeError
		case sOK:
		default:
			return hresultError("windows: read image decoder registration", hr)
		}
		if decoder == nil {
			continue
		}
		var info *comObject
		hr = decoder.call(comQueryInterface, uintptr(unsafe.Pointer(&wicBitmapCodecInfo)), uintptr(unsafe.Pointer(&info)))
		decoder.release()
		if failed(hr) || info == nil {
			probeError = hresultError("windows: read image codec info", hr)
			continue
		}
		err := fn(info)
		info.release()
		if err != nil {
			probeError = err
		}
	}
}

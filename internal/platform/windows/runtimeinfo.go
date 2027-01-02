//go:build windows

package windows

import (
	"strings"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
)

// RuntimeInfo reports the fonts and image decoders the backend uses (core.NativeRuntime).
func RuntimeInfo() driver.RuntimeInfo {
	return driver.RuntimeInfo{
		Fonts:  fontRuntime(),
		Images: []driver.ImageDecoder{wicImageDecoder(), {Name: "imagedecode", MIMETypes: imagedecode.MIMETypes()}},
	}
}

func fontRuntime() driver.FontRuntime {
	c := systemFonts()
	if c == nil {
		return directWriteFontRuntime(defaultFontName, nil)
	}
	defer c.release()
	enUS := wide("en-us")
	return directWriteFontRuntime(defaultFontName, func(candidate string) string {
		var index uint32
		var exists int32
		if failed(c.call(collectionFindFamilyName, uintptr(unsafe.Pointer(wide(candidate))), uintptr(unsafe.Pointer(&index)), uintptr(unsafe.Pointer(&exists)))) || exists == 0 {
			return ""
		}
		var family *comObject
		if failed(c.call(collectionGetFontFamily, uintptr(index), uintptr(unsafe.Pointer(&family)))) || family == nil {
			return ""
		}
		defer family.release()
		var names *comObject
		if failed(family.call(familyGetFamilyNames, uintptr(unsafe.Pointer(&names)))) || names == nil {
			return ""
		}
		defer names.release()
		return strings.TrimSpace(readLocalizedFontName(names, enUS))
	})
}

// wicImageDecoder reports the formats of the WIC decoders installed, which
// grow with codec packs such as the HEIF and AV1 extensions.
func wicImageDecoder() driver.ImageDecoder {
	d := driver.ImageDecoder{Name: "wic"}
	if wicDisabled() {
		d.Off = "NSGO_WIC=0"
		return d
	}
	factory, closeFactory, err := openWICFactory()
	if err != nil {
		d.Off = err.Error()
		return d
	}
	defer closeFactory()
	mimes, err := wicDecoderMIMETypes(factory)
	if len(mimes) == 0 && err != nil {
		d.Off = err.Error()
		return d
	}
	d.MIMETypes = mimes
	return d
}

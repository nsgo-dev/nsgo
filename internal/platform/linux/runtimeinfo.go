//go:build linux && !android

package linux

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// builtinMIMETypes are the formats imagedecode reads, which decodes what glycin does not.
var builtinMIMETypes = []string{"image/bmp", "image/gif", "image/jpeg", "image/png", "image/svg+xml", "image/webp"}

// fontLibs holds the fontconfig and HarfBuzz functions RuntimeInfo calls, bound once; a nil function is one the library lacks.
var fontLibs struct {
	once sync.Once
}

// RuntimeInfo reports the fonts and image decoders the backend uses (core.NativeRuntime).
func RuntimeInfo() driver.RuntimeInfo {
	return driver.RuntimeInfo{Fonts: fontRuntime(), Images: imageDecoders()}
}

func imageDecoders() []driver.ImageDecoder {
	glycin := driver.ImageDecoder{Name: "glycin"}
	if glycinAvailable() {
		glycin.MIMETypes = slices.Sorted(maps.Keys(glycinMimes))
	} else {
		glycin.Off = glycinOff
	}
	return []driver.ImageDecoder{glycin, {Name: "imagedecode", MIMETypes: slices.Clone(builtinMIMETypes)}}
}

func fontRuntime() driver.FontRuntime {
	bindFontLibs()
	f := driver.FontRuntime{
		UI: uiFontFamily(),
	}
	headlessPangoMu.Lock()
	f.SansSerif = fontconfigMatch("sans-serif")
	f.Serif = fontconfigMatch("serif")
	f.Monospace = fontconfigMatch("monospace")
	headlessPangoMu.Unlock()
	if ffi.Sym.FcGetVersion != 0 {
		if v := ffi.FcGetVersion(); v > 0 {
			f.Fontconfig = fontconfigVersion(v)
		}
	}
	if ffi.Sym.HbVersionString != 0 {
		f.HarfBuzz = goString(ffi.HbVersionString())
	}
	return f
}

// fontconfigVersion spells FcGetVersion's MAJOR*10000+MINOR*100+REVISION.
func fontconfigVersion(v int32) string {
	return fmt.Sprintf("%d.%d.%d", v/10000, v/100%100, v%100)
}

func bindFontLibs() {
	fontLibs.once.Do(func() {
		if err := loadFontconfig(); err == nil {
			if lib, err := purego.Dlopen("libfontconfig.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
				bindOptional(&ffi.Sym.FcGetVersion, lib, "FcGetVersion")
				bindOptional(&ffi.Sym.FcNameParse, lib, "FcNameParse")
				bindOptional(&ffi.Sym.FcConfigSubstitute, lib, "FcConfigSubstitute")
				bindOptional(&ffi.Sym.FcDefaultSubstitute, lib, "FcDefaultSubstitute")
				bindOptional(&ffi.Sym.FcFontMatch, lib, "FcFontMatch")
				bindOptional(&ffi.Sym.FcPatternGetString, lib, "FcPatternGetString")
				bindOptional(&ffi.Sym.FcPatternDestroy, lib, "FcPatternDestroy")
			}
		}
		// Pango shapes with HarfBuzz, so it is loaded wherever text is.
		if lib, err := loadSharedLib("HarfBuzz", "libharfbuzz.so.0", "libharfbuzz.so"); err == nil {
			bindOptional(&ffi.Sym.HbVersionString, lib, "hb_version_string")
		}
	})
}

// bindOptional registers fn as lib's sym, leaving it nil where lib lacks sym.
func bindOptional(fn *uintptr, lib uintptr, sym string) {
	if _, err := purego.Dlsym(lib, sym); err == nil {
		bindSym(fn, lib, sym)
	}
}

// fontconfigMatch returns the family fontconfig picks for the family name, as Pango does for text in it.
func fontconfigMatch(name string) string {
	if ffi.Sym.FcNameParse == 0 || ffi.Sym.FcConfigSubstitute == 0 || ffi.Sym.FcDefaultSubstitute == 0 || ffi.Sym.FcFontMatch == 0 || ffi.Sym.FcPatternGetString == 0 || ffi.Sym.FcPatternDestroy == 0 {
		return ""
	}
	pattern := ffi.FcNameParse(cstr(name))
	if pattern == 0 {
		return ""
	}
	defer ffi.FcPatternDestroy(pattern)
	const fcMatchPattern = 0
	ffi.FcConfigSubstitute(0, pattern, fcMatchPattern)
	ffi.FcDefaultSubstitute(pattern)
	var result int32
	match := ffi.FcFontMatch(0, pattern, &result)
	if match == 0 {
		return ""
	}
	defer ffi.FcPatternDestroy(match)
	var family uintptr
	if ffi.FcPatternGetString(match, cstr("family"), 0, &family) != 0 {
		return ""
	}
	return strings.TrimSpace(goString(family))
}

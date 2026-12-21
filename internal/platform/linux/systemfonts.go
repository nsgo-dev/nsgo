//go:build linux && !android

package linux

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func init() { driver.SystemFontLister = SystemFonts }

// fcFontSet mirrors fontconfig's FcFontSet struct layout.
type fcFontSet struct {
	nfont int32
	sfont int32
	fonts *uintptr
}

var sysFontLibs struct {
	once sync.Once
}

func bindSystemFontLibs() {
	sysFontLibs.once.Do(func() {
		if err := loadFontconfig(); err != nil {
			return
		}
		lib, err := purego.Dlopen("libfontconfig.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		bindOptional(&ffi.Sym.FcPatternCreate, lib, "FcPatternCreate")
		bindOptional(&ffi.Sym.FcPatternDestroy, lib, "FcPatternDestroy")
		bindOptional(&ffi.Sym.FcPatternGetString, lib, "FcPatternGetString")
		bindOptional(&ffi.Sym.FcPatternGetInteger, lib, "FcPatternGetInteger")
		bindOptional(&ffi.Sym.FcObjectSetCreate, lib, "FcObjectSetCreate")
		bindOptional(&ffi.Sym.FcObjectSetAdd, lib, "FcObjectSetAdd")
		bindOptional(&ffi.Sym.FcObjectSetDestroy, lib, "FcObjectSetDestroy")
		bindOptional(&ffi.Sym.FcFontList, lib, "FcFontList")
		bindOptional(&ffi.Sym.FcFontSetDestroy, lib, "FcFontSetDestroy")
	})
}

var (
	fcKeyFamily  = cstr("family")
	fcKeySpacing = cstr("spacing")
)

// SystemFonts enumerates installed font families via fontconfig.
func SystemFonts() []driver.SystemFontFamily {
	bindSystemFontLibs()
	if ffi.Sym.FcPatternCreate == 0 || ffi.Sym.FcPatternDestroy == 0 || ffi.Sym.FcPatternGetString == 0 ||
		ffi.Sym.FcObjectSetCreate == 0 || ffi.Sym.FcObjectSetAdd == 0 || ffi.Sym.FcObjectSetDestroy == 0 ||
		ffi.Sym.FcFontList == 0 || ffi.Sym.FcFontSetDestroy == 0 {
		return nil
	}

	pat := ffi.FcPatternCreate()
	if pat == 0 {
		return nil
	}
	defer ffi.FcPatternDestroy(pat)

	oset := ffi.FcObjectSetCreate()
	if oset == 0 {
		return nil
	}
	defer ffi.FcObjectSetDestroy(oset)

	if ffi.FcObjectSetAdd(oset, fcKeyFamily) == 0 {
		return nil
	}
	ffi.FcObjectSetAdd(oset, fcKeySpacing)

	fs := fcFontList(0, pat, oset)
	if fs == nil {
		return nil
	}
	defer fcFontSetDestroy(fs)

	if fs.nfont <= 0 || fs.fonts == nil {
		return nil
	}

	// Fontconfig spacing constants: FC_DUAL=90, FC_MONO=100, FC_CHARCELL=110.
	const fcSpacingDual = 90
	patterns := unsafe.Slice(fs.fonts, fs.nfont)
	out := make([]driver.SystemFontFamily, 0, len(patterns))
	for _, p := range patterns {
		if p == 0 {
			continue
		}
		var fam uintptr
		if ffi.FcPatternGetString(p, fcKeyFamily, 0, &fam) != 0 || fam == 0 {
			continue
		}
		var mono bool
		if ffi.Sym.FcPatternGetInteger != 0 {
			var spacing int32
			if ffi.FcPatternGetInteger(p, fcKeySpacing, 0, &spacing) == 0 && spacing >= fcSpacingDual {
				mono = true
			}
		}
		out = append(out, driver.SystemFontFamily{
			Name:      goString(fam),
			Monospace: mono,
		})
	}
	return driver.NormalizeSystemFonts(out)
}

func fcFontList(config uintptr, pattern uintptr, os uintptr) *fcFontSet {
	return (*fcFontSet)(ffi.FcFontList(config, pattern, os))
}

func fcFontSetDestroy(fs *fcFontSet) { ffi.FcFontSetDestroy(unsafe.Pointer(fs)) }

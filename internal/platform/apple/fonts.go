//go:build darwin

package apple

import (
	"errors"
	"sync"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

var (
	cgFontCreateWithDataProvider               func(provider uintptr) uintptr
	ctFontManagerRegisterGraphicsFont          func(font uintptr, err *uintptr) bool
	ctFontManagerCreateFontDescriptorsFromData func(data uintptr) uintptr
	ctFontCopyGraphicsFont                     func(font uintptr, attrs *uintptr) uintptr
	loadFonts                                  sync.Once
)

// RegisterFonts registers the app's font files, paths under its
// resources, with CoreText for the process, so text finds them by their
// families. Call it before the first view.
func RegisterFonts(paths []string) {
	for _, path := range paths {
		data, err := imageload.ReadResource(path)
		if err != nil || len(data) == 0 {
			logging.Errorf("nsgo: font %s: %v", path, err)
			continue
		}
		if err := RegisterFont(data); err != nil {
			logging.Errorf("nsgo: font %s: %v", path, err)
		}
	}
}

// RegisterFont registers font file data (TrueType, OpenType, collection,
// WOFF 1.0 or WOFF2) with CoreText for the process, as the app runs: text prepared from
// then on finds its families.
func RegisterFont(data []byte) error {
	sfnt, err := driver.NormalizeFontData(data)
	if err != nil {
		return err
	}
	var regErr error
	WithPool(func() {
		loadFonts.Do(func() {
			cg := load("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics")
			ct := load("/System/Library/Frameworks/CoreText.framework/CoreText")
			purego.RegisterLibFunc(&cgFontCreateWithDataProvider, cg, "CGFontCreateWithDataProvider")
			purego.RegisterLibFunc(&ctFontManagerRegisterGraphicsFont, ct, "CTFontManagerRegisterGraphicsFont")
			purego.RegisterLibFunc(&ctFontManagerCreateFontDescriptorsFromData, ct, "CTFontManagerCreateFontDescriptorsFromData")
			purego.RegisterLibFunc(&ctFontCopyGraphicsFont, ct, "CTFontCopyGraphicsFont")
		})
		cfData := cfDataCreate(0, &sfnt[0], len(sfnt))
		if string(sfnt[:4]) == "ttcf" {
			descs := ctFontManagerCreateFontDescriptorsFromData(cfData)
			Release(cfData)
			if descs == 0 {
				regErr = errors.New("not a font collection CoreText reads")
				return
			}
			defer Release(descs)
			n := cfArrayGetCount(descs)
			if n == 0 {
				regErr = errors.New("font collection has no faces")
				return
			}
			registered := 0
			for i := range n {
				desc := cfArrayGetValueAtIndex(descs, i)
				ctFont := ctFontCreateWithDescriptor(desc, 0, 0)
				if ctFont == 0 {
					continue
				}
				cgFont := ctFontCopyGraphicsFont(ctFont, nil)
				Release(ctFont)
				if cgFont == 0 {
					continue
				}
				var cfErr uintptr
				if !ctFontManagerRegisterGraphicsFont(cgFont, &cfErr) {
					// Registered already, as when a dev reload runs Run again.
					Release(cfErr)
				}
				Release(cgFont)
				registered++
			}
			if registered == 0 {
				regErr = errors.New("not a font collection CoreText reads")
				return
			}
		} else {
			provider := cgDataProviderCreateWithData(cfData)
			font := cgFontCreateWithDataProvider(provider)
			Release(provider)
			Release(cfData)
			if font == 0 {
				regErr = errors.New("not a font CoreText reads")
				return
			}
			var cfErr uintptr
			if !ctFontManagerRegisterGraphicsFont(font, &cfErr) {
				// Registered already, as when a dev reload runs Run again.
				Release(cfErr)
			}
			Release(font)
		}
		// Families looked up before it found another face.
		fontCache.clear()
		clearFontStrutCache()
		attrsCache.clear()
	})
	return regErr
}

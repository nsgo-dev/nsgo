//go:build darwin

package apple

import (
	"strings"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func init() { driver.SystemFontLister = SystemFonts }

const ctFontMonoSpaceTrait uint32 = 1 << 10

var (
	loadSystemFonts sync.Once
)

// SystemFonts enumerates installed font families via CoreText.
func SystemFonts() []driver.SystemFontFamily {
	loadSystemFonts.Do(func() {
		ffi.LoadCoreText()
	})
	var out []driver.SystemFontFamily
	WithPool(func() {
		arr := ffi.CTFontManagerCopyAvailableFontFamilyNames()
		if arr == 0 {
			return
		}
		defer Release(arr)

		n := ffi.CFArrayGetCount(arr)
		out = make([]driver.SystemFontFamily, 0, n)
		for i := range n {
			cfName := ffi.CFArrayGetValueAtIndex(arr, i)
			if cfName == 0 {
				continue
			}
			name := strings.TrimSpace(GoString(objc.ID(cfName)))
			if name == "" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "@") || strings.ContainsRune(name, ',') {
				continue
			}
			var mono bool
			attrs := dictionary([]uintptr{attrFamilyName}, []uintptr{cfName})
			if attrs != 0 {
				desc := ffi.CTFontDescriptorCreateWithAttributes(attrs)
				Release(attrs)
				if desc != 0 {
					font := ffi.CTFontCreateWithFontDescriptor(desc, 12, 0)
					Release(desc)
					if font != 0 {
						have := ffi.CTFontCopyFamilyName(font)
						if have != 0 {
							if strings.TrimSpace(GoString(objc.ID(have))) == name {
								mono = ffi.CTFontGetSymbolicTraits(font)&ctFontMonoSpaceTrait != 0
							}
							Release(have)
						}
						Release(font)
					}
				}
			}
			out = append(out, driver.SystemFontFamily{
				Name:      name,
				Monospace: mono,
			})
		}
	})
	return driver.NormalizeSystemFonts(out)
}

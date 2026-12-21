//go:build linux && !android

package linux

import (
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// runDescent is how far below the baseline the font Pango draws the bytes
// from start to end of a line's text in reaches.
type runDescent struct {
	start, end int
	descent    driver.Points
}

// runsDescent returns the deepest descent of the fonts runs draws the bytes
// from start to end in, fallback fonts included, or fallback when none of
// them is drawn there.
func runsDescent(runs []runDescent, start, end int, fallback driver.Points) driver.Points {
	deepest, found := driver.Points(0), false
	for _, r := range runs {
		if r.start < end && start < r.end {
			deepest, found = max(deepest, r.descent), true
		}
	}
	if !found {
		return fallback
	}
	return deepest
}

// lineRunDescents returns the descent of the font of each of a
// PangoLayoutLine's runs: its runs field, a GSList of PangoGlyphItems,
// follows its layout, start index and length.
func lineRunDescents(line uintptr) []runDescent {
	var out []runDescent
	for node := *(*uintptr)(unsafe.Add(cPointer(line), 16)); node != 0; node = *(*uintptr)(unsafe.Add(cPointer(node), 8)) {
		glyphItem := *(*uintptr)(cPointer(node))
		if glyphItem == 0 {
			continue
		}
		item := *(**pangoItem)(cPointer(glyphItem))
		if item == nil || item.analysis.font == 0 {
			continue
		}
		out = append(out, runDescent{int(item.offset), int(item.offset + item.length), fontDescent(item.analysis.font)})
	}
	return out
}

// fontDescents caches, by PangoFont, its descent. The cache holds a
// reference to each font so its address is not reused while it is kept.
var fontDescents struct {
	sync.Mutex
	byFont map[uintptr]driver.Points
}

// fontDescent returns font's descent.
func fontDescent(font uintptr) driver.Points {
	fontDescents.Lock()
	defer fontDescents.Unlock()
	if d, ok := fontDescents.byFont[font]; ok {
		return d
	}
	if fontDescents.byFont == nil {
		fontDescents.byFont = make(map[uintptr]driver.Points, 16)
	} else if len(fontDescents.byFont) >= 256 {
		for f := range fontDescents.byFont {
			gObjectUnref(f)
		}
		clear(fontDescents.byFont)
	}
	m := ffi.PangoFontGetMetrics(font, 0)
	d := fromPango(ffi.PangoFontMetricsGetDescent(m))
	ffi.PangoFontMetricsUnref(m)
	ffi.GObjectRef(font)
	fontDescents.byFont[font] = d
	return d
}

//go:build windows

package windows

import (
	"math"
	"sync"
	"unicode/utf16"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// WindowControlsSystem's buttons draw the glyphs Windows 11's own caption
// buttons do: ChromeMinimize, ChromeMaximize, ChromeRestore and ChromeClose
// of Segoe Fluent Icons, or of Segoe MDL2 Assets on Windows 10
// (https://learn.microsoft.com/windows/apps/design/style/segoe-fluent-icons-font).
// Without either font they fall back to the lines NSGo's default buttons draw.
const (
	glyphChromeMinimize = "\ue921"
	glyphChromeMaximize = "\ue922"
	glyphChromeRestore  = "\ue923"
	glyphChromeClose    = "\ue8bb"
)

var captionSymbolFonts = [...]string{"Segoe Fluent Icons", "Segoe MDL2 Assets"}

// systemCaptionGlyph is the glyph of the button a hit-test code names,
// restore for maximize while the window is maximized.
func systemCaptionGlyph(code uint32, zoomed bool) string {
	switch {
	case code == htMinButton:
		return glyphChromeMinimize
	case code == htMaxButton && zoomed:
		return glyphChromeRestore
	case code == htMaxButton:
		return glyphChromeMaximize
	}
	return glyphChromeClose
}

// captionSymbolFont is the first of captionSymbolFonts the system has, or "".
var captionSymbolFont = sync.OnceValue(func() string {
	c := systemFonts()
	if c == nil {
		return ""
	}
	defer c.release()
	for _, name := range captionSymbolFonts {
		var index uint32
		var exists int32
		c.call(collectionFindFamilyName, uintptr(unsafe.Pointer(wide(name))), uintptr(unsafe.Pointer(&index)),
			uintptr(unsafe.Pointer(&exists)))
		if exists != 0 {
			return name
		}
	}
	return ""
})

// captionSymbol is a glyph's layout at a size in pixels, with the offset
// from its layout's origin to its ink's top left corner and the ink's size.
type captionSymbol struct {
	layout                 *comObject
	inkX, inkY, inkW, inkH float32
}

type captionSymbolKey struct {
	glyph string
	size  int32
}

// captionSymbols caches the few layouts the buttons draw: four glyphs at
// the sizes of the monitors the windows have been on.
var (
	captionSymbolsMu sync.Mutex
	captionSymbols   = map[captionSymbolKey]*captionSymbol{}
)

// symbolLayout lays glyph out size pixels tall in font, measuring its ink.
func symbolLayout(font, glyph string, size int32) *captionSymbol {
	key := captionSymbolKey{glyph, size}
	captionSymbolsMu.Lock()
	defer captionSymbolsMu.Unlock()
	if s, ok := captionSymbols[key]; ok {
		return s
	}
	var s *captionSymbol
	defer func() { captionSymbols[key] = s }()
	format := textFormat(driver.Font{Family: font, Size: driver.Points(size)})
	if format == nil {
		return nil
	}
	defer format.release()
	units := utf16.Encode([]rune(glyph))
	box := float32(4 * size)
	var layout *comObject
	if failed(dwriteFactory().callF(dwCreateTextLayout, 0b11000, uintptr(unsafe.Pointer(&units[0])), uintptr(len(units)),
		format.ptr(), f32(box), f32(box), uintptr(unsafe.Pointer(&layout)))) {
		return nil
	}
	// The ink is the layout's box grown by its overhangs.
	var o overhangMetrics
	if failed(layout.call(layoutGetOverhangMetrics, uintptr(unsafe.Pointer(&o)))) {
		layout.release()
		return nil
	}
	s = &captionSymbol{layout: layout, inkX: -o.left, inkY: -o.top, inkW: box + o.left + o.right, inkH: box + o.top + o.bottom}
	return s
}

// drawCaptionSymbol draws glyph glyphSize pixels tall in fg, its ink
// centered in r on whole pixels, as Windows 11 draws its caption buttons'.
// It reports false, drawing nothing, without Segoe Fluent Icons or Segoe
// MDL2 Assets.
func (p *painter) drawCaptionSymbol(r rect, glyph string, glyphSize int32, fg driver.Color) bool {
	font := captionSymbolFont()
	if font == "" {
		return false
	}
	s := symbolLayout(font, glyph, glyphSize)
	if s == nil || s.inkW <= 0 || s.inkH <= 0 {
		return false
	}
	x := float32(math.Round(float64(float32(r.Left) + (float32(r.Right-r.Left)-s.inkW)/2 - s.inkX)))
	y := float32(math.Round(float64(float32(r.Top) + (float32(r.Bottom-r.Top)-s.inkH)/2 - s.inkY)))
	p.dc.callPoint(rtDrawTextLayout, x, y, s.layout.ptr(), p.solid(fg).ptr(), 0)
	return true
}

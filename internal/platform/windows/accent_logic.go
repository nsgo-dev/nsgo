package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

// defaultSelection is the highlight of a text without SelectionColor when no
// system accent is available: Windows' accent blue, light enough to read through.
var defaultSelection = driver.RGBA(0x0078d7, 0.35)

// windowsAccentFromABGR converts a Windows registry ABGR DWORD (0xAABBGGRR, as
// stored in Explorer\Accent\AccentColorMenu and DWM\AccentColor) to an opaque
// driver.Color (0xRRGGBBAA).
func windowsAccentFromABGR(abgr uint32) driver.Color {
	return driver.RGB(abgr&0xff<<16 | abgr>>8&0xff<<8 | abgr>>16&0xff)
}

// windowsSelectionColor returns the text selection highlight for a text view
// without SelectionColor: the system accent at 35% opacity when known, else
// Windows' default blue selection tint.
func windowsSelectionColor(accent driver.Color) driver.Color {
	if accent != 0 {
		return accent.Faded(0.35)
	}
	return defaultSelection
}

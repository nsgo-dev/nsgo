package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

// defaultSelection is the highlight of a text without SelectionColor when no
// system accent is available: Windows' accent blue.
var defaultSelection = driver.RGB(0x0078d7).SelectionHighlight(driver.HighlightTint)

// windowsAccentFromABGR converts a Windows registry ABGR DWORD (0xAABBGGRR, as
// stored in Explorer\Accent\AccentColorMenu and DWM\AccentColor) to an opaque
// driver.Color (0xRRGGBBAA).
func windowsAccentFromABGR(abgr uint32) driver.Color {
	return driver.RGB(abgr&0xff<<16 | abgr>>8&0xff<<8 | abgr>>16&0xff)
}

// windowsSelectionColor returns the highlight a text view draws its
// selection in: its SelectionColor's highlight, else the system accent's
// when known, else Windows' default blue one.
func windowsSelectionColor(selection, accent driver.Color) driver.Color {
	if selection != 0 {
		return selection.SelectionHighlight(driver.HighlightTint)
	}
	if accent != 0 {
		return accent.SelectionHighlight(driver.HighlightTint)
	}
	return defaultSelection
}

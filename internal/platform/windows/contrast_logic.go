package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

const (
	wmSysColorChange  = 0x0015 // WM_SYSCOLORCHANGE
	wmSettingChange   = 0x001A // WM_SETTINGCHANGE
	wmThemeChanged    = 0x031A // WM_THEMECHANGED
	wmDwmColorChanged = 0x0320 // WM_DWMCOLORIZATIONCOLORCHANGED

	// Win32 GetSysColor indices complementing richedit_logic.go's
	// sysColorWindow (5), sysColorWindowText (8), sysColorHighlight (13),
	// sysColorHighlightText (14) and sysColorGrayText (17).
	sysColorBtnFace  int32 = 15 // COLOR_BTNFACE
	sysColorBtnText  int32 = 18 // COLOR_BTNTEXT
	sysColorHotLight int32 = 26 // COLOR_HOTLIGHT
)

// isContrastThemeChangeMessage reports whether a Win32 window message may signal
// a change to the user's contrast theme or its system colors.
func isContrastThemeChangeMessage(message uint32) bool {
	switch message {
	case wmSysColorChange, wmSettingChange, wmThemeChanged:
		return true
	}
	return false
}

// sysColorToDriverColor converts a Win32 COLORREF (0x00BBGGRR, as returned by
// GetSysColor) to an opaque driver.Color (0xRRGGBBAA).
func sysColorToDriverColor(ref uint32) driver.Color {
	return driver.RGB(ref&0xff<<16 | ref>>8&0xff<<8 | ref>>16&0xff)
}

// windowsContrastColors returns the active Windows contrast theme's system
// colors while highContrast is true, or nil when no contrast theme is active.
func windowsContrastColors(highContrast bool, sysColor func(index int32) uint32) *driver.ContrastColors {
	if !highContrast || sysColor == nil {
		return nil
	}
	return &driver.ContrastColors{
		Window:        sysColorToDriverColor(sysColor(sysColorWindow)),
		WindowText:    sysColorToDriverColor(sysColor(sysColorWindowText)),
		Highlight:     sysColorToDriverColor(sysColor(sysColorHighlight)),
		HighlightText: sysColorToDriverColor(sysColor(sysColorHighlightText)),
		ButtonFace:    sysColorToDriverColor(sysColor(sysColorBtnFace)),
		ButtonText:    sysColorToDriverColor(sysColor(sysColorBtnText)),
		DisabledText:  sysColorToDriverColor(sysColor(sysColorGrayText)),
		Link:          sysColorToDriverColor(sysColor(sysColorHotLight)),
	}
}

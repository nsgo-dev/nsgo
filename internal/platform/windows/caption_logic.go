package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

// Windows 11's caption colors, which earlier versions reject, and the value that gives one back to the system.
const (
	dwmwaCaptionColor = 35 // DWMWA_CAPTION_COLOR
	dwmwaTextColor    = 36 // DWMWA_TEXT_COLOR
	dwmColorDefault   = 0xffffffff
)

// captionLook is how DWM draws a window's title bar: whether in the dark mode, which picks its caption buttons' colors and, on Windows 10, its caption's, and the COLORREFs of its caption and title on Windows 11, dwmColorDefault for the system's.
type captionLook struct {
	dark          bool
	caption, text uint32
}

// captionLookFor is the title bar of a window shown dark or light that blends with background, the opaque color along the top of its content, or the system's in that appearance when it does not blend or background is 0.
func captionLookFor(blends bool, background driver.Color, dark bool) captionLook {
	if !blends || background&0xff != 0xff {
		return captionLook{dark: dark, caption: dwmColorDefault, text: dwmColorDefault}
	}
	l := captionLook{dark: background.Dark(), caption: colorToColorRef(background), text: 0x000000}
	if l.dark {
		l.text = 0xffffff
	}
	return l
}

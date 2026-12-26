package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

// windowBackground is the color a window shows where no view draws, in
// light or dark appearance. Windows' dark window background matches its
// own apps instead of flashing white while a resize uncovers the frame.
func windowBackground(dark bool) driver.Color {
	if dark {
		return driver.RGB(0x202020)
	}
	return driver.RGB(0xffffff)
}

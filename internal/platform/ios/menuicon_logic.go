package ios

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// menuIconDisabledAlpha fades a colored menu icon on a disabled UIAction,
// matching UIKit's dimmed label and template icon opacity (UIKit leaves
// AlwaysOriginal images at full opacity on disabled menu actions).
const menuIconDisabledAlpha = 0.35

// menuEntryIconAlpha returns the opacity to bake into e's menu icon. Template
// icons stay at 1 because UIKit tints and dims them with the action's state;
// original-color icons on disabled leaf actions fade to menuIconDisabledAlpha.
func menuEntryIconAlpha(e *driver.MenuEntry, template bool) float64 {
	if !template && len(e.Items) == 0 && (e.Disabled || e.ID == 0) {
		return menuIconDisabledAlpha
	}
	return 1
}

// fadePremultiplied scales each channel of premultiplied RGBA pixels in place
// by alpha, clamping RGB channels to the scaled alpha so premultiplied
// invariants hold.
func fadePremultiplied(pix []byte, alpha float64) {
	if alpha >= 1 {
		return
	}
	if alpha <= 0 {
		clear(pix)
		return
	}
	for i := 0; i+3 < len(pix); i += 4 {
		a := uint8(math.Round(float64(pix[i+3]) * alpha))
		pix[i] = min(uint8(math.Round(float64(pix[i])*alpha)), a)
		pix[i+1] = min(uint8(math.Round(float64(pix[i+1])*alpha)), a)
		pix[i+2] = min(uint8(math.Round(float64(pix[i+2])*alpha)), a)
		pix[i+3] = a
	}
}

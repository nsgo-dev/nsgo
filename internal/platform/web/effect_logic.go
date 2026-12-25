package web

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// effectPictureSize returns the canvas pixel dimensions for a shader's
// content or backdrop picture: the host box plus overflow on each side,
// scaled by pixelRatio and sh.RenderScale, clamped to [1, 4096].
func effectPictureSize(w, h, ov, pixelRatio float64, sh *driver.Shader) (pw, ph float64) {
	if pixelRatio <= 0 {
		pixelRatio = 1
	}
	ratio := sh.Ratio(pixelRatio)
	bw, bh := w+2*ov, h+2*ov
	pw = min(max(math.Ceil(bw*ratio), 1), 4096)
	ph = min(max(math.Ceil(bh*ratio), 1), 4096)
	return pw, ph
}

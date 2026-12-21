//go:build ios

package watchos

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// CoreGraphics' interpolation qualities.
const (
	interpolationNone    = 1
	interpolationDefault = 0
)

// playCanvas plays v's drawing, size points, into ctx at host's pixel
// ratio, or, at a ResolutionScale below 1, into a layer of that share of
// its pixels, which it stretches over the canvas smoothly or to the
// nearest pixel (Drawing.Upscale). A drawing whose images are loading
// plays at the pixel ratio until they load.
func (s *surface) playCanvas(ctx uintptr, v *view, size driver.Size, host apple.CanvasHost) {
	ops := v.frozenOps
	if !v.retired {
		ops = s.animator.CanvasOps(v.id, v.drawing)
	}
	scale := v.drawing.ResolutionScale()
	w, h := float64(size.Width), float64(size.Height)
	if scale < 1 && len(ops) > 0 && w > 0 && h > 0 {
		host.Ratio *= scale
		if l := apple.NewCanvasLayer(ctx, v.drawing, ops, driver.CanvasSplit{At: len(ops)}, w, h, host.Ratio, host); l != nil {
			defer l.Release()
			ffi.CGContextSaveGState(ctx)
			quality := interpolationDefault
			if !v.drawing.Smooth() {
				quality = interpolationNone
			}
			ffi.CGContextSetInterpolationQuality(ctx, int32(quality))
			l.Draw(ctx, w, h)
			ffi.CGContextRestoreGState(ctx)
			return
		}
		host.Ratio /= scale
	}
	apple.Play(ctx, v.drawing, ops, host)
}

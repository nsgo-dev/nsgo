//go:build darwin

package apple

import (
	"bytes"
	"fmt"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// A gradient under a shadow composited through a layer of its path's
// bounds gives the pixels a layer of the whole canvas gives, at scales,
// rotations and shapes whose bounds fall between pixels (#3182).
func TestShadowedGradientLayerOfThePathsBounds(t *testing.T) {
	grad := cgGradient([]driver.GradientStop{{Color: 0xff2040b0}, {Offset: 1, Color: 0x20c0f0ff}})
	defer Release(grad)
	shadow := CGColor(0x30106080)
	defer Release(shadow)
	render := func(scale, angle float64, shape CGRect, bounded bool) []byte {
		const w, h = 160, 120
		ensureOffscreen()
		ctx := cgBitmapContextCreate(0, w, h, 8, w*4, srgb, 1)
		defer Release(ctx)
		ffi.CGContextScaleCTM(ctx, scale, scale)
		ffi.CGContextTranslateCTM(ctx, 50.3, 40.7)
		ffi.CGContextRotateCTM(ctx, angle)
		ffi.CGContextSetShadowWithColor(ctx, CGSize{Width: 3, Height: -7}, 9, shadow)
		ffi.CGContextBeginPath(ctx)
		ffi.CGContextAddEllipseInRect(ctx, shape)
		if bounded {
			ffi.CGContextBeginTransparencyLayerWithRect(ctx, ffi.CGContextGetPathBoundingBox(ctx), 0)
		} else {
			ffi.CGContextBeginTransparencyLayer(ctx, 0)
		}
		ffi.CGContextSetShadowWithColor(ctx, CGSize{}, 0, 0)
		ffi.CGContextClip(ctx)
		ffi.CGContextDrawLinearGradient(ctx, grad, shape.Origin.X, shape.Origin.Y, shape.Origin.X+shape.Size.Width, shape.Origin.Y+shape.Size.Height, padEnds)
		ffi.CGContextEndTransparencyLayer(ctx)
		return bytes.Clone(unsafe.Slice((*byte)(unsafe.Pointer(ffi.CGBitmapContextGetData(ctx))), w*h*4))
	}
	for _, scale := range []float64{0.37, 1, 2} {
		for _, angle := range []float64{0, 0.3} {
			for _, shape := range []CGRect{Rect(-20.25, -10.6, 60.3, 33.9), Rect(0.4, 0.2, 0.3, 40)} {
				t.Run(fmt.Sprint(scale, angle, shape.Size.Width), func(t *testing.T) {
					if !bytes.Equal(render(scale, angle, shape, true), render(scale, angle, shape, false)) {
						t.Error("the bounded layer differs from the whole canvas's")
					}
				})
			}
		}
	}
}

package customcursor

import (
	"image"
	"math"

	xdraw "golang.org/x/image/draw"

	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
)

// ScaleForDisplay resamples img, whose pixels are at density pixels per point,
// to its size in points times the display's scale, and returns the resulting
// bitmap along with the pixel density for hotspot conversion.
//
// An SVG is already rasterized at the display's scale by imagedecode, so it is
// returned unchanged with its rendered pixel density (img.Width / img.Size.Width)
// so hotspots scale with the rendered pixels rather than the source slot's density.
// When density equals scale (or resampling yields the same dimensions), img is
// returned unchanged without copying or resampling.
func ScaleForDisplay(img *imagedecode.Image, density, scale float32) (*imagedecode.Image, float32) {
	if img == nil || len(img.Frames) == 0 || img.Width <= 0 || img.Height <= 0 {
		return img, density
	}
	if density <= 0 {
		density = 1
	}
	if scale <= 0 {
		scale = 1
	}
	if img.Format == imagedecode.SVG {
		if img.Size.Width > 0 {
			if eff := float32(img.Width) / float32(img.Size.Width); eff > 0 {
				return img, eff
			}
		}
		return img, scale
	}
	if density == scale {
		return img, density
	}
	targetW := max(1, int(math.Round(float64(img.Width)*float64(scale)/float64(density))))
	targetH := max(1, int(math.Round(float64(img.Height)*float64(scale)/float64(density))))
	if targetW == img.Width && targetH == img.Height {
		return img, scale
	}
	srcPix := img.Frames[0].Pix
	if len(srcPix) < img.Width*img.Height*4 {
		return img, density
	}
	src := &image.RGBA{Pix: srcPix, Stride: img.Width * 4, Rect: image.Rect(0, 0, img.Width, img.Height)}
	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	xdraw.CatmullRom.Scale(dst, dst.Rect, src, src.Rect, xdraw.Src, nil)
	out := *img
	out.Width = targetW
	out.Height = targetH
	out.Frames = []imagedecode.Frame{{Pix: dst.Pix, Delay: img.Frames[0].Delay}}
	return &out, scale
}

// Package svg rasterizes self-contained SVG assets in pure Go, without
// starting an app or using a platform renderer.
package svg

import (
	"image"

	"github.com/nsgo-dev/nsgo/internal/platform/svgdecode"
)

// Rasterize draws src into a new width by height premultiplied RGBA image.
// The root viewBox is fitted according to preserveAspectRatio (centered
// uniformly by default), with transparent margins and black for currentColor
// unless the document sets color. The result is ready for image/png.Encode.
//
// Rasterize reads static paths and basic shapes, groups, local references,
// solid strokes, gradients, transforms, markers, user-space clip paths and
// simple CSS (type, class and ID selectors). It reports unsupported features
// such as text, embedded images, filters, masks, patterns, dashed strokes and
// animations rather than silently dropping them. It loads no external files.
//
// src may be plain SVG or gzip-compressed SVG, at most 16 MiB uncompressed.
// Each dimension must be between 1 and 8192 pixels, with at most 16,777,216
// pixels in total. Excessively complex drawings return an error.
func Rasterize(src []byte, width, height int) (*image.RGBA, error) {
	pix, err := svgdecode.RasterizeAsset(src, width, height)
	if err != nil {
		return nil, err
	}
	return &image.RGBA{Pix: pix, Stride: width * 4, Rect: image.Rect(0, 0, width, height)}, nil
}

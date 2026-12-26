package colorspace

import (
	"image"
	"math"
)

// videoLuma and videoChroma spread the BT.601 video range VP8 stores, 16 to 235 for luma and 16 to 240 for chroma, over the full range JPEG and Go's color.YCbCr use.
var videoLuma, videoChroma = func() (luma, chroma [256]byte) {
	spread := func(v, zero, steps, center int) byte {
		return byte(min(max(math.Round(float64(v-zero)*255/float64(steps))+float64(center), 0), 255))
	}
	for v := range 256 {
		luma[v], chroma[v] = spread(v, 16, 219, 0), spread(v, 128, 224, 128)
	}
	return luma, chroma
}()

// ExpandVideoRange expands a decoded VP8 image's BT.601 video-range planes
// in place for Go's full-range YCbCr conversion, preserving its alpha plane.
// Other image types, including lossless WebP's NRGBA, are unchanged.
// Call only for video-range images, never for full-range JPEG images.
func ExpandVideoRange(m image.Image) {
	var planes *image.YCbCr
	switch m := m.(type) {
	case *image.YCbCr:
		planes = m
	case *image.NYCbCrA:
		planes = &m.YCbCr
	default:
		return
	}
	for i, v := range planes.Y {
		planes.Y[i] = videoLuma[v]
	}
	for i, v := range planes.Cb {
		planes.Cb[i] = videoChroma[v]
	}
	for i, v := range planes.Cr {
		planes.Cr[i] = videoChroma[v]
	}
}

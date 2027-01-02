package linux

import (
	"bytes"
	"image"
	"image/png"

	"github.com/nsgo-dev/nsgo/internal/exif"
)

// appIconStandardSizes are the square icon sizes encoded for X11 _NET_WM_ICON
// and Wayland xdg-toplevel-icon-v1. Together they total 19,976 cardinals
// (~80 KB on the X11 wire), well below X11's 256 KB max request limit while
// covering titlebars, taskbars, switchers, and HiDPI docks.
var appIconStandardSizes = [...]int{16, 32, 48, 128}

// appIconBitmap is one square icon raster prepared for both X11 _NET_WM_ICON
// (straight-alpha ARGB cardinals) and GDK Wayland GdkMemoryTexture
// (premultiplied BGRA8888 bytes).
type appIconBitmap struct {
	side         int
	bgraPremul   []byte
	argbStraight []uint32
}

// decodedNetWMIcon is one entry decoded from an X11 _NET_WM_ICON property.
type decodedNetWMIcon struct {
	width, height int
	argb          []uint32
}

// appIconSizes selects ascending square target sides for a source image of
// width×height without needlessly upscaling a small icon to 128×128.
func appIconSizes(width, height int) []int {
	if width <= 0 || height <= 0 {
		return nil
	}
	maxSide := max(width, height)
	out := make([]int, 0, len(appIconStandardSizes)+1)
	for _, s := range appIconStandardSizes {
		if s <= maxSide {
			out = append(out, s)
		}
	}
	if maxSide < appIconStandardSizes[len(appIconStandardSizes)-1] {
		if len(out) == 0 || out[len(out)-1] != maxSide {
			out = append(out, maxSide)
		}
	}
	return out
}

// decodeAppIconPNG validates, decodes, EXIF-orients, and scales a PNG app icon
// into square multi-size bitmaps within maxPixels.
func decodeAppIconPNG(data []byte, maxPixels int64) ([]appIconBitmap, bool) {
	if len(data) == 0 {
		return nil, false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, false
	}
	if maxPixels > 0 && int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return nil, false
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil || img.Bounds().Empty() {
		return nil, false
	}
	img = exif.Upright(img, data)
	b := img.Bounds()
	sizes := appIconSizes(b.Dx(), b.Dy())
	if len(sizes) == 0 {
		return nil, false
	}
	bitmaps := make([]appIconBitmap, 0, len(sizes))
	for _, side := range sizes {
		bitmaps = append(bitmaps, scaleAppIconBitmap(img, side))
	}
	return bitmaps, true
}

// scaleAppIconBitmap aspect-fits img centered inside a side×side transparent
// square using premultiplied box averaging so transparent edges do not bleed
// dark fringes. Square icons satisfy both X11 _NET_WM_ICON and Wayland
// xdg-toplevel-icon-v1 (which requires width == height).
func scaleAppIconBitmap(img image.Image, side int) appIconBitmap {
	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	bm := appIconBitmap{
		side:         side,
		bgraPremul:   make([]byte, side*side*4),
		argbStraight: make([]uint32, side*side),
	}
	if side <= 0 || srcW <= 0 || srcH <= 0 {
		return bm
	}
	dstW, dstH := side, side
	if srcW > srcH {
		dstH = max(1, (srcH*side+srcW/2)/srcW)
	} else if srcH > srcW {
		dstW = max(1, (srcW*side+srcH/2)/srcH)
	}
	offX := (side - dstW) / 2
	offY := (side - dstH) / 2

	for dy := range dstH {
		y0 := b.Min.Y + dy*srcH/dstH
		y1 := min(b.Max.Y, max(b.Min.Y+(dy+1)*srcH/dstH, y0+1))
		for dx := range dstW {
			x0 := b.Min.X + dx*srcW/dstW
			x1 := min(b.Max.X, max(b.Min.X+(dx+1)*srcW/dstW, x0+1))
			var sumR, sumG, sumB, sumA, n uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					cr, cg, cb, ca := img.At(sx, sy).RGBA()
					sumR += uint64(cr)
					sumG += uint64(cg)
					sumB += uint64(cb)
					sumA += uint64(ca)
					n++
				}
			}
			r16 := (sumR + n/2) / n
			g16 := (sumG + n/2) / n
			b16 := (sumB + n/2) / n
			a16 := (sumA + n/2) / n

			a8 := byte((a16 + 128) / 257)
			rPre8 := byte(min((r16+128)/257, uint64(a8)))
			gPre8 := byte(min((g16+128)/257, uint64(a8)))
			bPre8 := byte(min((b16+128)/257, uint64(a8)))

			idx := (offY+dy)*side + (offX + dx)
			p := idx * 4
			bm.bgraPremul[p] = bPre8
			bm.bgraPremul[p+1] = gPre8
			bm.bgraPremul[p+2] = rPre8
			bm.bgraPremul[p+3] = a8

			if a8 > 0 && a16 > 0 {
				rS := byte(min((r16*255+a16/2)/a16, 255))
				gS := byte(min((g16*255+a16/2)/a16, 255))
				bS := byte(min((b16*255+a16/2)/a16, 255))
				bm.argbStraight[idx] = uint32(a8)<<24 | uint32(rS)<<16 | uint32(gS)<<8 | uint32(bS)
			}
		}
	}
	return bm
}

// encodeNetWMIcon packs bitmaps into Xlib's format-32 CARDINAL representation
// for _NET_WM_ICON: sequential [width, height, argb...] entries stored in
// uintptr (matching C unsigned long on both 32-bit and 64-bit Linux).
func encodeNetWMIcon(bitmaps []appIconBitmap) []uintptr {
	total := 0
	for _, bm := range bitmaps {
		if bm.side <= 0 || len(bm.argbStraight) != bm.side*bm.side {
			continue
		}
		total += 2 + len(bm.argbStraight)
	}
	if total == 0 {
		return nil
	}
	out := make([]uintptr, 0, total)
	for _, bm := range bitmaps {
		if bm.side <= 0 || len(bm.argbStraight) != bm.side*bm.side {
			continue
		}
		out = append(out, uintptr(bm.side), uintptr(bm.side))
		for _, argb := range bm.argbStraight {
			out = append(out, uintptr(argb))
		}
	}
	return out
}

// decodeNetWMIcon parses a format-32 _NET_WM_ICON cardinal slice back into
// individual icon entries.
func decodeNetWMIcon(cardinals []uintptr) ([]decodedNetWMIcon, bool) {
	if len(cardinals) == 0 {
		return nil, false
	}
	var out []decodedNetWMIcon
	for i := 0; i < len(cardinals); {
		if i+2 > len(cardinals) {
			return nil, false
		}
		w := int(uint32(cardinals[i]))
		h := int(uint32(cardinals[i+1]))
		if w <= 0 || h <= 0 {
			return nil, false
		}
		pixels := w * h
		if pixels/w != h || i+2+pixels > len(cardinals) {
			return nil, false
		}
		argb := make([]uint32, pixels)
		for p := range pixels {
			argb[p] = uint32(cardinals[i+2+p])
		}
		out = append(out, decodedNetWMIcon{width: w, height: h, argb: argb})
		i += 2 + pixels
	}
	return out, len(out) > 0
}

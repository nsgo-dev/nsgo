package vt

import (
	"image"
	"image/color"
	"math/bits"
)

// maxSixel bounds the numbers and positions of a Sixel stream, far above any picture that is stored and far below what could overflow.
const maxSixel = 1 << 20

// sixelColors are the VT340's color registers, which a picture starts with. The registers above them start black.
var sixelColors = [16][3]int{
	{0, 0, 0}, {20, 20, 80}, {80, 13, 13}, {20, 80, 20}, {80, 20, 80}, {20, 80, 80}, {80, 80, 20}, {53, 53, 53},
	{26, 26, 26}, {33, 33, 60}, {60, 26, 26}, {33, 60, 33}, {60, 33, 60}, {33, 60, 60}, {60, 60, 33}, {80, 80, 80},
}

// decodeSixel returns the picture of a Sixel sequence: head is what stands between DCS and q, data what follows it. The pixels it leaves unset are transparent. It returns nil for a picture that is empty or takes more than limit bytes.
func decodeSixel(head, data []byte, limit uint64) *image.RGBA {
	// The size is known before anything is allocated, so what a stream claims costs nothing.
	w, h := drawSixel(head, data, nil)
	if !imageFits(w, h) || uint64(4*w*h) > limit {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	drawSixel(head, data, img)
	return img
}

// sixelAspect is how many times taller than wide the pixels are by the sequence's first parameter.
func sixelAspect(p int) int {
	switch p {
	case 2:
		return 5
	case 3, 4:
		return 3
	case 7, 8, 9:
		return 1
	}
	return 2
}

// drawSixel draws the stream to img and returns its size. Without img it only measures.
func drawSixel(head, data []byte, img *image.RGBA) (width, height int) {
	i := 0
	// number reads digits, and reports whether there were any.
	number := func(b []byte) (n int, found bool) {
		for i < len(b) && b[i] >= '0' && b[i] <= '9' {
			n, found = min(n*10+int(b[i]-'0'), maxSixel), true
			i++
		}
		return n, found
	}
	// params reads numbers with semicolons between them into p and returns how many there are.
	params := func(b []byte, p []int) int {
		n := 0
		for {
			v, found := number(b)
			if n < len(p) {
				p[n] = v
			}
			if found || i < len(b) && b[i] == ';' {
				n++
			}
			if i >= len(b) || b[i] != ';' {
				return min(n, len(p))
			}
			i++
		}
	}
	var first [1]int
	params(head, first[:])
	i = 0
	aspect := sixelAspect(first[0])

	var registers map[int]color.RGBA
	pen := color.RGBA{A: 255}
	budget := 0
	if img != nil {
		registers = map[int]color.RGBA{}
		for n, c := range sixelColors {
			registers[n] = percentColor(c[0], c[1], c[2])
		}
		// A picture sets each pixel about once. A stream that keeps painting over itself ends here instead of holding up the terminal.
		budget = len(img.Pix) + 1<<16
	}
	x, y := 0, 0
	run := func(b byte, n int) {
		set := b - '?'
		if set != 0 {
			if img != nil && budget > 0 {
				budget -= n * bits.OnesCount8(set) * aspect
				for bit := range 6 {
					if set&(1<<bit) != 0 {
						for row := range aspect {
							fillRow(img, x, y+bit*aspect+row, n, pen)
						}
					}
				}
			}
			width = max(width, x+n)
			height = max(height, y+bits.Len8(set)*aspect)
		}
		x = min(x+n, maxSixel)
	}
	for i < len(data) {
		b := data[i]
		i++
		switch {
		case b >= '?' && b <= '~':
			run(b, 1)
		case b == '!': // a repeated sixel
			n, _ := number(data)
			if i < len(data) && data[i] >= '?' && data[i] <= '~' {
				run(data[i], max(n, 1))
				i++
			}
		case b == '$':
			x = 0
		case b == '-':
			x, y = 0, min(y+6*aspect, maxSixel)
		case b == '"': // the pixels' aspect and the picture's size
			var p [4]int
			params(data, p[:])
			if p[0] > 0 && p[1] > 0 {
				aspect = min(max((p[0]+p[1]-1)/p[1], 1), 100)
			}
			width, height = max(width, p[2]), max(height, p[3])
		case b == '#': // a color register, chosen or set
			var p [5]int
			n := params(data, p[:])
			if img == nil {
				break
			}
			if n == len(p) && p[0] < 4096 {
				switch p[1] {
				case 1:
					registers[p[0]] = hlsColor(p[2], p[3], p[4])
				case 2:
					registers[p[0]] = percentColor(p[2], p[3], p[4])
				}
			}
			var known bool
			if pen, known = registers[p[0]]; !known {
				pen = color.RGBA{A: 255}
			}
		}
	}
	return width, height
}

// fillRow sets n pixels of row y from x on, as far as img goes.
func fillRow(img *image.RGBA, x, y, n int, c color.RGBA) {
	if y >= img.Rect.Dy() || x >= img.Rect.Dx() {
		return
	}
	row := img.Pix[y*img.Stride+4*x : y*img.Stride+4*min(x+n, img.Rect.Dx())]
	for i := 0; i+3 < len(row); i += 4 {
		row[i], row[i+1], row[i+2], row[i+3] = c.R, c.G, c.B, c.A
	}
}

// percentColor is the color of channels from 0 to 100.
func percentColor(r, g, b int) color.RGBA {
	channel := func(v int) uint8 { return uint8((min(v, 100)*255 + 50) / 100) }
	return color.RGBA{channel(r), channel(g), channel(b), 255}
}

// hlsColor is the color of a hue in degrees, where blue is 0, red 120 and green 240, and of a lightness and a saturation from 0 to 100.
func hlsColor(h, l, s int) color.RGBA {
	hue := float64((h+240)%360) / 60
	light, sat := float64(min(l, 100))/100, float64(min(s, 100))/100
	chroma := sat * min(2*light, 2-2*light)
	channel := func(offset float64) uint8 {
		// The channel is full for two sixths of the circle around its own hue, and fades over one sixth on either side.
		d := hue - offset
		if d < 0 {
			d += 6
		}
		d = min(d, 6-d)
		return uint8((light-chroma/2+chroma*min(max(2-d, 0), 1))*255 + 0.5)
	}
	return color.RGBA{channel(0), channel(2), channel(4), 255}
}

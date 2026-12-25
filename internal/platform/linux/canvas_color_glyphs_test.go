//go:build linux && !android

package linux

import (
	"bytes"
	"encoding/binary"
	"image"
	"math"
	"slices"
	"sync"
	"testing"

	"golang.org/x/image/font/gofont/goregular"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

var (
	testColorFontOnce sync.Once
	testColorFontErr  error
)

const testColorFontFamily = "NSGoTestColor"

// ensureTestColorFont registers a self-contained COLR+CPAL v0 font based on
// Go Regular where 'O' is a two-layer color glyph (orange-yellow 'O' with a
// blue 'X' overlay) and 'H' stays monochrome. That lets color-glyph tests run
// even in minimal Linux containers without system emoji fonts.
func ensureTestColorFont(t *testing.T) {
	t.Helper()
	testColorFontOnce.Do(func() {
		ttf, err := makeTestColorTTF(goregular.TTF, testColorFontFamily)
		if err != nil {
			testColorFontErr = err
			return
		}
		testColorFontErr = (&window{}).RegisterFont(ttf)
	})
	if testColorFontErr != nil {
		t.Fatalf("register test color font: %v", testColorFontErr)
	}
}

// makeTestColorTTF clones baseTTF, renames its family to family, and attaches
// minimal CPAL v0 + COLR v0 tables giving 'O' two colored layers (orange-yellow
// 'O' and bright blue 'X').
func makeTestColorTTF(baseTTF []byte, family string) ([]byte, error) {
	if len(baseTTF) < 12 {
		return nil, errInvalidFont("too short")
	}
	sfntVersion := binary.BigEndian.Uint32(baseTTF[0:4])
	numTables := int(binary.BigEndian.Uint16(baseTTF[4:6]))
	type tableEntry struct {
		tag  [4]byte
		data []byte
	}
	tables := make(map[[4]byte][]byte, numTables+2)
	for i := range numTables {
		off := 12 + i*16
		if off+16 > len(baseTTF) {
			return nil, errInvalidFont("truncated table directory")
		}
		var tag [4]byte
		copy(tag[:], baseTTF[off:off+4])
		tOff := int(binary.BigEndian.Uint32(baseTTF[off+8 : off+12]))
		tLen := int(binary.BigEndian.Uint32(baseTTF[off+12 : off+16]))
		if tOff+tLen > len(baseTTF) {
			return nil, errInvalidFont("truncated table data")
		}
		tables[tag] = slices.Clone(baseTTF[tOff : tOff+tLen])
	}
	cmap := tables[[4]byte{'c', 'm', 'a', 'p'}]
	gidO, ok := lookupCmapFormat4(cmap, 'O')
	if !ok {
		return nil, errInvalidFont("missing 'O' glyph")
	}
	gidX, ok := lookupCmapFormat4(cmap, 'X')
	if !ok {
		return nil, errInvalidFont("missing 'X' glyph")
	}

	// CPAL v0: 1 palette, 2 colors (BGRA): orange-yellow and bright blue.
	var cpal bytes.Buffer
	binary.Write(&cpal, binary.BigEndian, uint16(0))  // version
	binary.Write(&cpal, binary.BigEndian, uint16(2))  // numPaletteEntries
	binary.Write(&cpal, binary.BigEndian, uint16(1))  // numPalettes
	binary.Write(&cpal, binary.BigEndian, uint16(2))  // numColorRecords
	binary.Write(&cpal, binary.BigEndian, uint32(14)) // colorRecordsArrayOffset
	binary.Write(&cpal, binary.BigEndian, uint16(0))  // colorRecordIndices[0]
	cpal.Write([]byte{0x00, 0xc8, 0xff, 0xff})        // color 0: BGRA -> R=255, G=200, B=0
	cpal.Write([]byte{0xff, 0x3c, 0x00, 0xff})        // color 1: BGRA -> R=0, G=60, B=255
	tables[[4]byte{'C', 'P', 'A', 'L'}] = cpal.Bytes()

	// COLR v0: base glyph 'O' -> layer 0 ('O', color 0) + layer 1 ('X', color 1).
	var colr bytes.Buffer
	binary.Write(&colr, binary.BigEndian, uint16(0))  // version
	binary.Write(&colr, binary.BigEndian, uint16(1))  // numBaseGlyphRecords
	binary.Write(&colr, binary.BigEndian, uint32(14)) // baseGlyphRecordsOffset
	binary.Write(&colr, binary.BigEndian, uint32(20)) // layerRecordsOffset
	binary.Write(&colr, binary.BigEndian, uint16(2))  // numLayerRecords
	binary.Write(&colr, binary.BigEndian, gidO)       // baseGlyphRecord.glyphID
	binary.Write(&colr, binary.BigEndian, uint16(0))  // firstLayerIndex
	binary.Write(&colr, binary.BigEndian, uint16(2))  // numLayers
	binary.Write(&colr, binary.BigEndian, gidO)       // layer 0: 'O'
	binary.Write(&colr, binary.BigEndian, uint16(0))  // paletteIndex 0 (orange-yellow)
	binary.Write(&colr, binary.BigEndian, gidX)       // layer 1: 'X'
	binary.Write(&colr, binary.BigEndian, uint16(1))  // paletteIndex 1 (bright blue)
	tables[[4]byte{'C', 'O', 'L', 'R'}] = colr.Bytes()

	// Replace name table so fontconfig resolves the font under family.
	tables[[4]byte{'n', 'a', 'm', 'e'}] = buildNameTable(family)

	// Zero head.checkSumAdjustment before computing checksums.
	head := tables[[4]byte{'h', 'e', 'a', 'd'}]
	if len(head) < 12 {
		return nil, errInvalidFont("invalid head table")
	}
	binary.BigEndian.PutUint32(head[8:12], 0)

	ordered := make([]tableEntry, 0, len(tables))
	for tag, data := range tables {
		ordered = append(ordered, tableEntry{tag: tag, data: data})
	}
	slices.SortFunc(ordered, func(a, b tableEntry) int {
		return bytes.Compare(a.tag[:], b.tag[:])
	})

	n := uint16(len(ordered))
	entrySelector := uint16(0)
	maxPow2 := uint16(1)
	for maxPow2*2 <= n {
		maxPow2 *= 2
		entrySelector++
	}
	searchRange := maxPow2 * 16
	rangeShift := n*16 - searchRange

	var out bytes.Buffer
	binary.Write(&out, binary.BigEndian, sfntVersion)
	binary.Write(&out, binary.BigEndian, n)
	binary.Write(&out, binary.BigEndian, searchRange)
	binary.Write(&out, binary.BigEndian, entrySelector)
	binary.Write(&out, binary.BigEndian, rangeShift)

	dataOff := uint32(12 + int(n)*16)
	headOff := uint32(0)
	for _, e := range ordered {
		if e.tag == [4]byte{'h', 'e', 'a', 'd'} {
			headOff = dataOff
		}
		out.Write(e.tag[:])
		binary.Write(&out, binary.BigEndian, sfntChecksum(e.data))
		binary.Write(&out, binary.BigEndian, dataOff)
		binary.Write(&out, binary.BigEndian, uint32(len(e.data)))
		dataOff += uint32((len(e.data) + 3) &^ 3)
	}
	for _, e := range ordered {
		out.Write(e.data)
		for out.Len()%4 != 0 {
			out.WriteByte(0)
		}
	}
	buf := out.Bytes()
	adj := uint32(0xB1B0AFBA) - sfntChecksum(buf)
	binary.BigEndian.PutUint32(buf[headOff+8:headOff+12], adj)
	return buf, nil
}

type errInvalidFont string

func (e errInvalidFont) Error() string { return string(e) }

func sfntChecksum(data []byte) uint32 {
	var sum uint32
	for i := 0; i < len(data); i += 4 {
		var word [4]byte
		copy(word[:], data[i:])
		sum += binary.BigEndian.Uint32(word[:])
	}
	return sum
}

func lookupCmapFormat4(cmap []byte, r rune) (uint16, bool) {
	if len(cmap) < 4 {
		return 0, false
	}
	numSub := int(binary.BigEndian.Uint16(cmap[2:4]))
	for i := range numSub {
		off := 4 + i*8
		if off+8 > len(cmap) {
			break
		}
		subOff := int(binary.BigEndian.Uint32(cmap[off+4 : off+8]))
		if subOff+14 > len(cmap) || binary.BigEndian.Uint16(cmap[subOff:subOff+2]) != 4 {
			continue
		}
		segCount := int(binary.BigEndian.Uint16(cmap[subOff+6:subOff+8])) / 2
		endOff := subOff + 14
		startOff := endOff + segCount*2 + 2
		deltaOff := startOff + segCount*2
		rangeOff := deltaOff + segCount*2
		if rangeOff+segCount*2 > len(cmap) {
			continue
		}
		code := uint16(r)
		for s := range segCount {
			endCode := binary.BigEndian.Uint16(cmap[endOff+s*2 : endOff+s*2+2])
			startCode := binary.BigEndian.Uint16(cmap[startOff+s*2 : startOff+s*2+2])
			if code < startCode || code > endCode {
				continue
			}
			idDelta := int16(binary.BigEndian.Uint16(cmap[deltaOff+s*2 : deltaOff+s*2+2]))
			idRangeOffset := binary.BigEndian.Uint16(cmap[rangeOff+s*2 : rangeOff+s*2+2])
			if idRangeOffset == 0 {
				return uint16(int32(code) + int32(idDelta)), true
			}
			idxPos := rangeOff + s*2 + int(idRangeOffset) + int(code-startCode)*2
			if idxPos+2 > len(cmap) {
				return 0, false
			}
			gid := binary.BigEndian.Uint16(cmap[idxPos : idxPos+2])
			if gid == 0 {
				return 0, false
			}
			return uint16(int32(gid) + int32(idDelta)), true
		}
	}
	return 0, false
}

func buildNameTable(family string) []byte {
	type rec struct {
		id  uint16
		val string
	}
	recs := []rec{
		{1, family},              // Font Family
		{2, "Regular"},           // Subfamily
		{3, family + "-Regular"}, // Unique ID
		{4, family},              // Full Name
		{6, family},              // PostScript Name
	}
	var strBuf bytes.Buffer
	type encoded struct {
		id     uint16
		offset uint16
		length uint16
	}
	enc := make([]encoded, len(recs))
	for i, r := range recs {
		off := uint16(strBuf.Len())
		for _, ch := range r.val {
			binary.Write(&strBuf, binary.BigEndian, uint16(ch))
		}
		enc[i] = encoded{id: r.id, offset: off, length: uint16(strBuf.Len()) - off}
	}
	var out bytes.Buffer
	storageOff := uint16(6 + len(enc)*12)
	binary.Write(&out, binary.BigEndian, uint16(0))        // format
	binary.Write(&out, binary.BigEndian, uint16(len(enc))) // count
	binary.Write(&out, binary.BigEndian, storageOff)       // stringOffset
	for _, e := range enc {
		binary.Write(&out, binary.BigEndian, uint16(3))      // platformID: Windows
		binary.Write(&out, binary.BigEndian, uint16(1))      // encodingID: Unicode BMP
		binary.Write(&out, binary.BigEndian, uint16(0x0409)) // languageID: en-US
		binary.Write(&out, binary.BigEndian, e.id)
		binary.Write(&out, binary.BigEndian, e.length)
		binary.Write(&out, binary.BigEndian, e.offset)
	}
	out.Write(strBuf.Bytes())
	return out.Bytes()
}

func countRGBAPixels(img *image.RGBA, ptRect image.Rectangle, match func(r, g, b uint8) bool) int {
	r := image.Rect(
		ptRect.Min.X*canvastest.Scale, ptRect.Min.Y*canvastest.Scale,
		ptRect.Max.X*canvastest.Scale, ptRect.Max.Y*canvastest.Scale,
	).Intersect(img.Bounds())
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if match(c.R, c.G, c.B) {
				n++
			}
		}
	}
	return n
}

func isOrangeYellow(r, g, b uint8) bool { return r > 180 && g > 120 && b < 100 }
func isStrongBlue(r, g, b uint8) bool   { return b > 180 && r < 100 && g < 120 }
func isStrongRed(r, g, b uint8) bool    { return r > 180 && g < 80 && b < 80 }
func isStrongGreen(r, g, b uint8) bool  { return g > 150 && r < 100 && b < 100 }
func isColored(r, g, b uint8) bool      { return int(max(r, g, b))-int(min(r, g, b)) > 80 }

// TestCanvasPathFilledColorGlyphs verifies that Linux keeps OpenType color
// glyphs in color when filling text that would otherwise take the Cairo path
// branch (TextRenderingGeometricPrecision, gradients, and shadows), while still
// filling monochrome glyphs with the gradient/outlines and casting shadows.
func TestCanvasPathFilledColorGlyphs(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	ensureTestColorFont(t)
	w := &window{animator: driver.NewAnimator(nil), env: driver.Environment{PixelRatio: canvastest.Scale}}
	font := driver.Font{Family: testColorFontFamily, Size: 36}

	t.Run("geometric-precision", func(t *testing.T) {
		d := driver.NewDrawing(nil).
			SetTextRendering(driver.TextRenderingGeometricPrecision).
			SetFillColor(driver.RGB(0x000000)).
			FillText("O", 8, 44, font)
		img := playImage(w, d, 64, 60)
		box := image.Rect(4, 4, 56, 56)
		if n := countRGBAPixels(img, box, isOrangeYellow); n < 40 {
			t.Errorf("geometric-precision color glyph drew %d orange-yellow pixels, want >= 40", n)
		}
		if n := countRGBAPixels(img, box, isStrongBlue); n < 40 {
			t.Errorf("geometric-precision color glyph drew %d blue pixels, want >= 40", n)
		}
	})

	t.Run("gradient-preserves-color-and-monochrome", func(t *testing.T) {
		const split = 32
		grad := driver.CanvasLinear(0, split-20, 0, split+20,
			driver.GradientStop{Offset: 0, Color: driver.RGB(0xff0000)},
			driver.GradientStop{Offset: 0.5, Color: driver.RGB(0xff0000)},
			driver.GradientStop{Offset: 0.5, Color: driver.RGB(0x0000ff)},
			driver.GradientStop{Offset: 1, Color: driver.RGB(0x0000ff)},
		)
		d := driver.NewDrawing(nil).
			SetTextRendering(driver.TextRenderingGeometricPrecision).
			SetFillGradient(grad).
			FillText("H", 8, split+12, font).
			FillText("O", 56, split+12, font)
		img := playImage(w, d, 120, 64)
		// Monochrome 'H' in the same hybrid font fills red above split, blue below.
		if n := countRGBAPixels(img, image.Rect(4, 4, 48, split-1), isStrongRed); n < 30 {
			t.Errorf("monochrome H above gradient split drew %d red pixels, want >= 30", n)
		}
		if n := countRGBAPixels(img, image.Rect(4, split+1, 48, 56), isStrongBlue); n < 30 {
			t.Errorf("monochrome H below gradient split drew %d blue pixels, want >= 30", n)
		}
		// Color glyph 'O' keeps its orange-yellow COLR layer instead of turning red.
		if n := countRGBAPixels(img, image.Rect(50, 4, 110, 56), isOrangeYellow); n < 40 {
			t.Errorf("gradient-filled color glyph drew %d orange-yellow pixels, want >= 40", n)
		}
		if n := countRGBAPixels(img, image.Rect(50, 4, 110, 56), isStrongRed); n != 0 {
			t.Errorf("gradient-filled color glyph drew %d red pixels, want 0", n)
		}
	})

	t.Run("shadow-preserves-color-and-casts-shadow", func(t *testing.T) {
		d := driver.NewDrawing(nil).
			SetTextRendering(driver.TextRenderingGeometricPrecision).
			SetShadow(driver.RGB(0x00cc00), 22, 18, 2).
			SetFillColor(driver.RGB(0x000000)).
			FillText("O", 8, 42, font)
		img := playImage(w, d, 100, 84)
		if n := countRGBAPixels(img, image.Rect(4, 4, 48, 52), isOrangeYellow); n < 40 {
			t.Errorf("shadowed color glyph drew %d orange-yellow pixels, want >= 40", n)
		}
		if n := countRGBAPixels(img, image.Rect(4, 4, 48, 52), isStrongBlue); n < 40 {
			t.Errorf("shadowed color glyph drew %d blue pixels, want >= 40", n)
		}
		// Offset shadow lands in the lower-right box outside the glyph's own footprint.
		if n := countRGBAPixels(img, image.Rect(28, 46, 80, 76), isStrongGreen); n < 20 {
			t.Errorf("shadowed color glyph cast %d green shadow pixels, want >= 20", n)
		}
	})

	t.Run("global-alpha", func(t *testing.T) {
		opaque := playImage(w, driver.NewDrawing(nil).
			SetTextRendering(driver.TextRenderingGeometricPrecision).
			SetFillColor(driver.RGB(0x000000)).
			FillText("O", 8, 44, font), 64, 60)
		faded := playImage(w, driver.NewDrawing(nil).
			SetTextRendering(driver.TextRenderingGeometricPrecision).
			SetAlpha(0.5).
			SetFillColor(driver.RGB(0x000000)).
			FillText("O", 8, 44, font), 64, 60)
		// Over white, half-alpha blue pixels lift R from ~0 toward ~128.
		minR := func(img *image.RGBA) uint8 {
			lo := uint8(255)
			for y := 0; y < img.Bounds().Dy(); y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					c := img.RGBAAt(x, y)
					if c.B > 180 && c.R < lo {
						lo = c.R
					}
				}
			}
			return lo
		}
		opMinR, fdMinR := minR(opaque), minR(faded)
		if opMinR >= 40 {
			t.Fatalf("opaque color glyph blue min R = %d, want < 40", opMinR)
		}
		if fdMinR < 100 || fdMinR > 165 {
			t.Errorf("half-alpha color glyph blue min R = %d, want around 128", fdMinR)
		}
	})

	t.Run("keeps-current-path", func(t *testing.T) {
		d := driver.NewDrawing(nil).
			SetTextRendering(driver.TextRenderingGeometricPrecision).
			BeginPath().MoveTo(4, 4).LineTo(36, 4).LineTo(36, 36).
			SetFillColor(driver.RGB(0x000000)).FillText("O", 46, 38, driver.Font{Family: testColorFontFamily, Size: 30}).
			LineTo(4, 36).SetFillColor(driver.RGB(0xff0000)).Fill()
		img := playImage(w, d, 96, 48)
		wantRed := 28 * 28 * canvastest.Scale * canvastest.Scale
		if n := countRGBAPixels(img, image.Rect(6, 6, 34, 34), isStrongRed); n != wantRed {
			t.Errorf("square kept %d/%d red pixels after color glyph fill", n, wantRed)
		}
		if n := countRGBAPixels(img, image.Rect(42, 4, 90, 44), isOrangeYellow); n < 30 {
			t.Errorf("color glyph drew %d orange-yellow pixels, want >= 30", n)
		}
		if n := countRGBAPixels(img, image.Rect(42, 4, 90, 44), isStrongRed); n != 0 {
			t.Errorf("path fill leaked %d red pixels onto color glyph", n)
		}
	})

	t.Run("monochrome-in-hybrid-font-moves-smoothly", func(t *testing.T) {
		const step = 0.25
		centroid := func(at float32) (float64, float64) {
			d := driver.NewDrawing(nil).
				SetTextRendering(driver.TextRenderingGeometricPrecision).
				SetFillColor(driver.RGB(0x000000)).
				FillText("H", 16+at, 36+at, driver.Font{Family: testColorFontFamily, Size: 20})
			img := playImage(w, d, 80, 52)
			var sum, sx, sy float64
			for y := range img.Bounds().Dy() {
				for x := range img.Bounds().Dx() {
					c := img.RGBAAt(x, y)
					ink := (255 - float64(int(c.R)+int(c.G)+int(c.B))/3) / 255
					sum, sx, sy = sum+ink, sx+ink*float64(x), sy+ink*float64(y)
				}
			}
			if sum == 0 {
				t.Fatalf("monochrome H at +%v drew no ink", at)
			}
			return sx / sum, sy / sum
		}
		var lastX, lastY float64
		for i := range 9 {
			at := float32(i) * step / canvastest.Scale
			x, y := centroid(at)
			if i > 0 {
				if dx, dy := x-lastX, y-lastY; math.Abs(dx-step) > 0.1 || math.Abs(dy-step) > 0.1 {
					t.Errorf("step %d moved monochrome H by (%.3f, %.3f) px, want (%v, %v)", i, dx, dy, step, step)
				}
			}
			lastX, lastY = x, y
		}
	})
}

// TestCanvasPathFilledSystemEmoji checks a real bitmap/COLR system emoji
// (such as Noto Color Emoji on desktop Linux) across geometric precision,
// mixed gradient text + emoji, and shadowed fills. Skips only when the host
// has no color emoji font installed (plain FillText draws no colored pixels).
func TestCanvasPathFilledSystemEmoji(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{animator: driver.NewAnimator(nil), env: driver.Environment{PixelRatio: canvastest.Scale}}
	// Fill white over white: monochrome fallback glyphs (even with LCD subpixel
	// antialiasing) draw no colored pixels, whereas a color emoji font ignores
	// the fill color and paints the emoji's own colors.
	plain := playImage(w, driver.NewDrawing(nil).
		SetFillColor(driver.RGB(0xffffff)).
		FillText("\U0001F600", 8, 42, driver.Font{Size: 32}), 64, 56)
	if countRGBAPixels(plain, image.Rect(0, 0, 64, 56), isColored) < 40 {
		t.Skip("no color emoji font installed on this host")
	}

	t.Run("geometric-precision", func(t *testing.T) {
		img := playImage(w, driver.NewDrawing(nil).
			SetTextRendering(driver.TextRenderingGeometricPrecision).
			SetFillColor(driver.RGB(0x000000)).
			FillText("\U0001F600", 8, 42, driver.Font{Size: 32}), 64, 56)
		if n := countRGBAPixels(img, image.Rect(4, 4, 56, 52), isColored); n < 40 {
			t.Errorf("geometric-precision emoji drew %d colored pixels, want >= 40", n)
		}
	})

	t.Run("mixed-gradient-and-emoji", func(t *testing.T) {
		const split = 32
		grad := driver.CanvasLinear(0, split-20, 0, split+20,
			driver.GradientStop{Offset: 0, Color: driver.RGB(0xff0000)},
			driver.GradientStop{Offset: 0.5, Color: driver.RGB(0xff0000)},
			driver.GradientStop{Offset: 0.5, Color: driver.RGB(0x0000ff)},
			driver.GradientStop{Offset: 1, Color: driver.RGB(0x0000ff)},
		)
		img := playImage(w, driver.NewDrawing(nil).
			SetTextRendering(driver.TextRenderingGeometricPrecision).
			SetFillGradient(grad).
			FillText("HH \U0001F600", 8, split+11, driver.Font{Size: 32}), 160, 64)
		if n := countRGBAPixels(img, image.Rect(4, 4, 62, split-1), isStrongRed); n < 30 {
			t.Errorf("mixed text HH above gradient split drew %d red pixels, want >= 30", n)
		}
		if n := countRGBAPixels(img, image.Rect(4, split+1, 62, 56), isStrongBlue); n < 30 {
			t.Errorf("mixed text HH below gradient split drew %d blue pixels, want >= 30", n)
		}
		if n := countRGBAPixels(img, image.Rect(58, 4, 148, 56), isOrangeYellow); n < 40 {
			t.Errorf("mixed text emoji drew %d yellow pixels, want >= 40", n)
		}
	})

	t.Run("shadowed-emoji", func(t *testing.T) {
		img := playImage(w, driver.NewDrawing(nil).
			SetShadow(driver.RGB(0x0000ff), 24, 18, 2).
			SetFillColor(driver.RGB(0x000000)).
			FillText("\U0001F600", 8, 42, driver.Font{Size: 32}), 100, 84)
		if n := countRGBAPixels(img, image.Rect(4, 4, 52, 52), isOrangeYellow); n < 40 {
			t.Errorf("shadowed emoji drew %d yellow pixels, want >= 40", n)
		}
		if n := countRGBAPixels(img, image.Rect(28, 46, 84, 76), isStrongBlue); n < 20 {
			t.Errorf("shadowed emoji cast %d blue shadow pixels, want >= 20", n)
		}
	})
}

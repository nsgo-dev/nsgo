package driver

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/andybalholm/brotli"
	"golang.org/x/image/font/sfnt"
)

// a17 is an original four-glyph font built with FontTools FontBuilder and
// compressed with fonttools ttLib.woff2 compress --hmtx-transform. It has an
// empty space, a hinted, overlapping kite and two scaled kites as a composite.
func woff2Fixture(t *testing.T, ext string) []byte {
	t.Helper()
	data, err := os.ReadFile("../platform/web/testdata/a17." + ext)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestWOFF2FamilyAndOutlines(t *testing.T) {
	ttf, woff := woff2Fixture(t, "ttf"), woff2Fixture(t, "woff2")
	decoded, err := NormalizeFontData(woff)
	if err != nil {
		t.Fatal(err)
	}
	if got := sfntTableChecksum(decoded, false); got != sfntChecksumMagic {
		t.Fatalf("SFNT checksum = %#x", got)
	}
	if !slices.Equal(FontRegisteredFamilies(woff), FontRegisteredFamilies(ttf)) || !slices.Equal(FontDataFamilies(woff), []string{"NSGo Signal"}) {
		t.Fatal("WOFF2 family names differ from the TrueType fixture")
	}
	original, err := sfnt.Parse(ttf)
	if err != nil {
		t.Fatal(err)
	}
	font, err := sfnt.Parse(decoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range " \ue519\ue51a" {
		idx, err := original.GlyphIndex(nil, r)
		if err != nil || idx == 0 {
			t.Fatalf("missing fixture glyph %U: %v", r, err)
		}
		want, err := original.LoadGlyph(nil, idx, 64*1000, nil)
		if err != nil {
			t.Fatal(err)
		}
		got, err := font.LoadGlyph(nil, idx, 64*1000, nil)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("glyph %U: got %v, %v; want %v", r, got, err, want)
		}
	}
	if !bytes.Equal(woff2TestTable(decoded, "hmtx"), woff2TestTable(ttf, "hmtx")) {
		t.Fatal("advance widths or left side bearings changed")
	}
}

func woff2TestTable(font []byte, tag string) []byte {
	be := binary.BigEndian
	for i := range int(be.Uint16(font[4:])) {
		r := font[12+16*i:]
		if string(r[:4]) == tag {
			off, n := be.Uint32(r[8:]), be.Uint32(r[12:])
			return font[off : off+n]
		}
	}
	return nil
}

// The fixture's ten entries occupy 24 bytes after the header. Recompress
// modified substreams so malformed cases reach the transform, not just Brotli.
func woff2TestBlock(t *testing.T, font []byte) []byte {
	t.Helper()
	n := binary.BigEndian.Uint32(font[20:])
	block := make([]byte, 794)
	if _, err := io.ReadFull(brotli.NewReader(bytes.NewReader(font[72:72+n])), block); err != nil {
		t.Fatal(err)
	}
	return block
}

func woff2TestPack(t *testing.T, header, block []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	buf.Write(header)
	w := brotli.NewWriterLevel(&buf, 1)
	if _, err := w.Write(block); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	binary.BigEndian.PutUint32(data[8:], uint32(len(data)))
	binary.BigEndian.PutUint32(data[20:], uint32(len(data)-len(header)))
	return data
}

func TestWOFF2NullGlyfAndPartialBearings(t *testing.T) {
	ttf, woff := woff2Fixture(t, "ttf"), woff2Fixture(t, "woff2")
	block := woff2TestBlock(t, woff)
	// Replace glyf and loca by their untransformed equivalents (version 3),
	// with explicit second bearings, first bearings, or both (null hmtx).
	glyf, loca, hmtx := woff2TestTable(ttf, "glyf"), woff2TestTable(ttf, "loca"), woff2TestTable(ttf, "hmtx")
	for _, flags := range []byte{0, 1, 2} {
		header := bytes.Clone(woff[:52])
		header = append(header, 0xca, byte(len(glyf)))
		header = append(header, woff[55:59]...)
		bearings := hmtx
		if flags == 0 {
			header = append(header, 3, byte(len(hmtx)))
		} else {
			bearings = append([]byte{flags}, block[354:360]...)
			if flags == 1 {
				bearings = append(bearings, hmtx[12:]...)
			} else {
				for i := 2; i < 12; i += 4 {
					bearings = append(bearings, hmtx[i:i+2]...)
				}
			}
			header = append(header, 0x43, byte(len(hmtx)), byte(len(bearings)))
		}
		header = append(header, 0xcb, byte(len(loca)))
		header = append(header, woff[65:72]...)
		body := slices.Concat(block[:156], glyf, block[263:353], bearings, loca, block[360:])
		out, err := NormalizeFontData(woff2TestPack(t, header, body))
		if err != nil || !bytes.Equal(woff2TestTable(out, "hmtx"), hmtx) || !bytes.Equal(woff2TestTable(out, "glyf"), glyf) {
			t.Fatalf("hmtx flags %d: wrong metrics or outlines: %v", flags, err)
		}
	}
}

func TestWOFF2LongLocationsAndLargeDeltas(t *testing.T) {
	// One triangular contour with a 12-bit and a 16-bit triplet, followed
	// by an empty glyph. The latter repeats the first glyph's end offset.
	be := binary.BigEndian
	src := make([]byte, 36)
	be.PutUint16(src[4:], 2)
	be.PutUint16(src[6:], 1)
	for i, n := range []uint32{4, 1, 3, 9, 0, 4, 0} {
		be.PutUint32(src[8+i*4:], n)
	}
	src = append(src, 0, 1, 0, 0, 3, 11, 123, 124)
	src = append(src, 60, 0x34, 0x56, 0x78, 0x12, 0x34, 0x23, 0x45, 0)
	src = append(src, 0, 0, 0, 0)
	out, err := reconstructGlyf(make([]byte, 12), src, 0, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if off := be.Uint32(out[4:]); off != uint32(len(out)-12) || off != be.Uint32(out[8:]) {
		t.Fatalf("long loca = %x", out[:12])
	}
	for i, want := range []int{60 + 0x345 - 0x1234, 0x678 - 0x2345, 60 + 0x345, 0x678} {
		if got := int(int16(be.Uint16(out[14+2*i:]))); got != want {
			t.Errorf("bounding box[%d] = %d, want %d", i, got, want)
		}
	}
}

func TestWOFF2RejectsMalformed(t *testing.T) {
	font := woff2Fixture(t, "woff2")
	block := woff2TestBlock(t, font)
	be := binary.BigEndian
	reject := func(name string, data []byte) {
		t.Helper()
		out, err := NormalizeFontData(data)
		if out != nil || err == nil || !strings.Contains(err.Error(), "woff2:") {
			t.Errorf("%s: got %d bytes, %v; want WOFF2 error", name, len(out), err)
		}
	}
	reject("header", font[:47])
	reject("file", font[:len(font)-1])
	truncated := bytes.Clone(font[:len(font)-4])
	be.PutUint32(truncated[8:], uint32(len(truncated)))
	be.PutUint32(truncated[20:], uint32(len(truncated)-72))
	reject("truncated Brotli", truncated)
	for name, change := range map[string]func([]byte){
		"collection":        func(p []byte) { copy(p[4:], "ttcf") },
		"table count":       func(p []byte) { be.PutUint16(p[12:], maxWOFFTables+1) },
		"nonzero reserved":  func(p []byte) { be.PutUint16(p[14:], 1) },
		"oversized SFNT":    func(p []byte) { be.PutUint32(p[16:], maxWOFFDecodedSize+1) },
		"compressed size":   func(p []byte) { be.PutUint32(p[20:], 0xffffffff) },
		"metadata overlap":  func(p []byte) { be.PutUint32(p[28:], 52); be.PutUint32(p[32:], 5); be.PutUint32(p[36:], 9) },
		"duplicate tag":     func(p []byte) { p[50] = p[48] },
		"overlong length":   func(p []byte) { p[49] = 0x80 },
		"overflow":          func(p []byte) { copy(p[49:], []byte{0xff, 0xff, 0xff, 0xff, 0x7f}) },
		"oversized stream":  func(p []byte) { copy(p[54:], []byte{0xa0, 0x80, 0x80, 0}) },
		"unknown transform": func(p []byte) { p[52] |= 64 },
		"loca length":       func(p []byte) { p[63]++ },
		"nonempty loca":     func(p []byte) { p[64]++ },
		"corrupt Brotli":    func(p []byte) { p[72] = 0xff },
	} {
		p := bytes.Clone(font)
		change(p)
		reject(name, p)
	}
	reject("excess Brotli output", woff2TestPack(t, font[:72], append(block, make([]byte, 8192)...)))
	reject("short Brotli output", woff2TestPack(t, font[:72], block[:len(block)-1]))
	for name, change := range map[string]func([]byte){
		"glyph count":     func(p []byte) { p[156+5]++ },
		"index format":    func(p []byte) { p[156+7] = 1 },
		"substream size":  func(p []byte) { p[156+8] = 0xff },
		"contour count":   func(p []byte) { p[156+36] = 0xff },
		"point count":     func(p []byte) { p[156+44] = 0 },
		"component index": func(p []byte) { p[156+74+3] = 255 },
		"composite bbox":  func(p []byte) { p[156+92] = 0 },
		"empty bbox":      func(p []byte) { p[156+92] |= 64 },
		"metric count":    func(p []byte) { p[352] = 0 },
		"reserved flags":  func(p []byte) { p[353] |= 4 },
		"no omissions":    func(p []byte) { p[353] = 0 },
		"short bearings":  func(p []byte) { p[353] = 1 },
	} {
		p := bytes.Clone(block)
		change(p)
		reject(name, woff2TestPack(t, font[:72], p))
	}
}

func TestWOFF2OpenTypeCFF(t *testing.T) {
	ttf := woff2Fixture(t, "ttf")
	cff := []byte{1, 0, 4, 1, 0, 0, 0, 0}
	entries := []struct {
		idx  byte
		data []byte
	}{
		{0, woff2TestTable(ttf, "cmap")},
		{1, woff2TestTable(ttf, "head")},
		{2, woff2TestTable(ttf, "hhea")},
		{3, woff2TestTable(ttf, "hmtx")},
		{4, woff2TestTable(ttf, "maxp")},
		{5, woff2TestTable(ttf, "name")},
		{13, cff}, // CFF
	}
	header := make([]byte, 48)
	copy(header[0:4], "wOF2")
	copy(header[4:8], "OTTO")
	binary.BigEndian.PutUint16(header[12:14], uint16(len(entries)))
	sfntSize := sfntHeaderSize + len(entries)*sfntDirEntrySize
	var block []byte
	for _, e := range entries {
		header = append(header, e.idx)
		n := len(e.data)
		if n >= 128 {
			header = append(header, byte(0x80|(n>>7)), byte(n&0x7f))
		} else {
			header = append(header, byte(n))
		}
		sfntSize += (n + 3) &^ 3
		block = append(block, e.data...)
	}
	binary.BigEndian.PutUint32(header[16:20], uint32(sfntSize))
	woff2 := woff2TestPack(t, header, block)

	decoded, err := NormalizeFontData(woff2)
	if err != nil {
		t.Fatalf("NormalizeFontData(OTTO WOFF2): %v", err)
	}
	if string(decoded[:4]) != "OTTO" {
		t.Fatalf("flavor = %q, want OTTO", decoded[:4])
	}
	if got := sfntTableChecksum(decoded, false); got != sfntChecksumMagic {
		t.Fatalf("SFNT checksum = %#x", got)
	}
	if !bytes.Equal(woff2TestTable(decoded, "CFF "), cff) {
		t.Fatal("CFF table bytes differ")
	}
	if !slices.Equal(FontRegisteredFamilies(woff2), []string{"NSGo Signal"}) {
		t.Fatalf("families = %v, want [NSGo Signal]", FontRegisteredFamilies(woff2))
	}
}

//go:build darwin

package apple

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf16"

	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gosmallcaps"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

var goMonoRegistered atomic.Bool

// TestRegisteredFontsLayOut registers a font file from the resources
// and checks that text in its family lays out in it: in small capitals,
// which the system's font draws narrower.
func TestRegisteredFontsLayOut(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "fonts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fonts", "smallcaps.ttf"), gosmallcaps.TTF, 0o644); err != nil {
		t.Fatal(err)
	}
	root := imageload.ResourceRoot
	imageload.ResourceRoot = dir
	defer func() { imageload.ResourceRoot = root }()
	width := func(family string) driver.Points {
		p := TextEngine{}.Prepare(&driver.AttributedText{Text: "lowercase letters",
			Style: driver.TextStyle{Font: driver.Font{Family: family, Size: 20, Weight: 400}, Color: driver.RGB(0)}})
		defer p.Release()
		return p.Measure(driver.Auto).Width
	}
	RegisterFonts([]string{"fonts/smallcaps.ttf"})
	fallback := width("Go Smallcaps Unregistered")
	if got := width("Go Smallcaps"); got <= fallback*1.05 {
		t.Fatalf("Go Smallcaps measures %v, the system's font %v: not its own glyphs", got, fallback)
	}
}

// TestAFontRegisteredLaterReplacesItsFallback registers a font after its
// family was looked up, as a TSX module's import does as the app runs:
// text prepared after it lays out in it, not in the fallback found first.
func TestAFontRegisteredLaterReplacesItsFallback(t *testing.T) {
	if goMonoRegistered.Load() {
		t.Skip("Go Mono remains registered from an earlier run in this process")
	}
	width := func() driver.Points {
		p := TextEngine{}.Prepare(&driver.AttributedText{Text: "iiiiiiii",
			Style: driver.TextStyle{Font: driver.Font{Family: "Go Mono", Size: 20, Weight: 400}, Color: driver.RGB(0)}})
		defer p.Release()
		return p.Measure(driver.Auto).Width
	}
	before := width()
	if err := RegisterFont(gomono.TTF); err != nil {
		t.Fatal(err)
	}
	goMonoRegistered.Store(true)
	// Monospaced, its i is as wide as any letter, wider than a fallback's.
	if after := width(); after <= before*1.2 {
		t.Fatalf("Go Mono measures %v after it registered, %v before: still the fallback", after, before)
	}
}

func cloneFontWithFamily(t *testing.T, src []byte, family string) []byte {
	t.Helper()
	psName := strings.ReplaceAll(family, " ", "")
	type rec struct {
		id  uint16
		val string
	}
	recs := []rec{
		{1, family},
		{2, "Regular"},
		{3, family},
		{4, family},
		{6, psName},
		{16, family},
	}
	// Build a clean name table with Mac Roman and Windows Unicode BMP records.
	type nameEntry struct {
		plat, enc, lang, id uint16
		raw                 []byte
	}
	var entries []nameEntry
	for _, r := range recs {
		entries = append(entries, nameEntry{1, 0, 0, r.id, []byte(r.val)})
	}
	for _, r := range recs {
		units := utf16.Encode([]rune(r.val))
		raw := make([]byte, len(units)*2)
		for k, u := range units {
			binary.BigEndian.PutUint16(raw[2*k:], u)
		}
		entries = append(entries, nameEntry{3, 1, 0x0409, r.id, raw})
	}
	var strs bytes.Buffer
	nameTbl := make([]byte, 6+12*len(entries))
	binary.BigEndian.PutUint16(nameTbl[2:], uint16(len(entries)))
	binary.BigEndian.PutUint16(nameTbl[4:], uint16(len(nameTbl)))
	for i, e := range entries {
		off := strs.Len()
		strs.Write(e.raw)
		p := 6 + 12*i
		binary.BigEndian.PutUint16(nameTbl[p:], e.plat)
		binary.BigEndian.PutUint16(nameTbl[p+2:], e.enc)
		binary.BigEndian.PutUint16(nameTbl[p+4:], e.lang)
		binary.BigEndian.PutUint16(nameTbl[p+6:], e.id)
		binary.BigEndian.PutUint16(nameTbl[p+8:], uint16(len(e.raw)))
		binary.BigEndian.PutUint16(nameTbl[p+10:], uint16(off))
	}
	nameTbl = append(nameTbl, strs.Bytes()...)

	numTables := int(binary.BigEndian.Uint16(src[4:6]))
	type tbl struct {
		tag uint32
		raw []byte
	}
	tables := make([]tbl, numTables)
	for i := range numTables {
		recOff := 12 + 16*i
		tag := binary.BigEndian.Uint32(src[recOff : recOff+4])
		off := binary.BigEndian.Uint32(src[recOff+8 : recOff+12])
		length := binary.BigEndian.Uint32(src[recOff+12 : recOff+16])
		raw := append([]byte(nil), src[off:off+length]...)
		if tag == 0x6E616D65 { // "name"
			raw = nameTbl
		}
		tables[i] = tbl{tag: tag, raw: raw}
	}
	sort.Slice(tables, func(i, j int) bool { return tables[i].tag < tables[j].tag })

	total := 12 + 16*numTables
	for _, tb := range tables {
		total += (len(tb.raw) + 3) &^ 3
	}
	out := make([]byte, total)
	copy(out[:4], src[:4])
	binary.BigEndian.PutUint16(out[4:6], uint16(numTables))
	copy(out[6:12], src[6:12])
	pos := 12 + 16*numTables
	headOff := 0
	for i, tb := range tables {
		copy(out[pos:], tb.raw)
		padded := (len(tb.raw) + 3) &^ 3
		if tb.tag == 0x68656164 {
			headOff = pos
			binary.BigEndian.PutUint32(out[pos+8:pos+12], 0)
		}
		var sum uint32
		for j := 0; j < padded; j += 4 {
			sum += binary.BigEndian.Uint32(out[pos+j : pos+j+4])
		}
		recOff := 12 + 16*i
		binary.BigEndian.PutUint32(out[recOff:recOff+4], tb.tag)
		binary.BigEndian.PutUint32(out[recOff+4:recOff+8], sum)
		binary.BigEndian.PutUint32(out[recOff+8:recOff+12], uint32(pos))
		binary.BigEndian.PutUint32(out[recOff+12:recOff+16], uint32(len(tb.raw)))
		pos += padded
	}
	if headOff != 0 {
		var sum uint32
		for j := 0; j < len(out); j += 4 {
			sum += binary.BigEndian.Uint32(out[j : j+4])
		}
		binary.BigEndian.PutUint32(out[headOff+8:headOff+12], 0xB1B0AFBA-sum)
	}
	return out
}

func wrapWOFF1(t *testing.T, sfnt []byte) []byte {
	t.Helper()
	numTables := int(binary.BigEndian.Uint16(sfnt[4:6]))
	var body bytes.Buffer
	dir := make([]byte, numTables*20)
	baseOff := 44 + len(dir)
	totalSfnt := uint32(12 + 16*numTables)
	for i := range numTables {
		rec := 12 + 16*i
		tag := binary.BigEndian.Uint32(sfnt[rec : rec+4])
		csum := binary.BigEndian.Uint32(sfnt[rec+4 : rec+8])
		off := binary.BigEndian.Uint32(sfnt[rec+8 : rec+12])
		length := binary.BigEndian.Uint32(sfnt[rec+12 : rec+16])
		raw := sfnt[off : off+length]
		var zb bytes.Buffer
		zw := zlib.NewWriter(&zb)
		_, _ = zw.Write(raw)
		_ = zw.Close()
		comp := raw
		if zb.Len() < len(raw) {
			comp = zb.Bytes()
		}
		for body.Len()%4 != 0 {
			body.WriteByte(0)
		}
		wOff := uint32(baseOff + body.Len())
		body.Write(comp)
		drec := i * 20
		binary.BigEndian.PutUint32(dir[drec:drec+4], tag)
		binary.BigEndian.PutUint32(dir[drec+4:drec+8], wOff)
		binary.BigEndian.PutUint32(dir[drec+8:drec+12], uint32(len(comp)))
		binary.BigEndian.PutUint32(dir[drec+12:drec+16], length)
		binary.BigEndian.PutUint32(dir[drec+16:drec+20], csum)
		totalSfnt += (length + 3) &^ 3
	}
	out := make([]byte, 44+len(dir)+body.Len())
	copy(out[:4], "wOFF")
	copy(out[4:8], sfnt[:4])
	binary.BigEndian.PutUint32(out[8:12], uint32(len(out)))
	binary.BigEndian.PutUint16(out[12:14], uint16(numTables))
	binary.BigEndian.PutUint32(out[16:20], totalSfnt)
	copy(out[44:], dir)
	copy(out[44+len(dir):], body.Bytes())
	return out
}

func buildTTC(faces ...[]byte) []byte {
	headerLen := 12 + 4*len(faces)
	pos := headerLen
	offsets := make([]int, len(faces))
	for i, f := range faces {
		offsets[i] = pos
		pos += len(f)
	}
	out := make([]byte, pos)
	copy(out[:4], "ttcf")
	binary.BigEndian.PutUint32(out[4:8], 0x00010000)
	binary.BigEndian.PutUint32(out[8:12], uint32(len(faces)))
	for i, f := range faces {
		base := offsets[i]
		binary.BigEndian.PutUint32(out[12+4*i:16+4*i], uint32(base))
		copy(out[base:], f)
		numTables := int(binary.BigEndian.Uint16(f[4:6]))
		for k := range numTables {
			rec := base + 12 + 16*k
			origOff := binary.BigEndian.Uint32(out[rec+8 : rec+12])
			binary.BigEndian.PutUint32(out[rec+8:rec+12], origOff+uint32(base))
		}
	}
	return out
}

func TestRegisterFontWOFF1TTCAndInvalidRejection(t *testing.T) {
	measure := func(family, text string) driver.Points {
		p := TextEngine{}.Prepare(&driver.AttributedText{
			Text:  text,
			Style: driver.TextStyle{Font: driver.Font{Family: family, Size: 20, Weight: 400}, Color: driver.RGB(0)},
		})
		defer p.Release()
		return p.Measure(driver.Auto).Width
	}

	// Register a WOFF 1.0 font with a fresh family name and verify CoreText uses it.
	woffFam := "NSGo Apple WOFF Mono"
	before := measure(woffFam, "iiiiiiii")
	woff := wrapWOFF1(t, cloneFontWithFamily(t, gomono.TTF, woffFam))
	if err := RegisterFont(woff); err != nil {
		t.Fatalf("RegisterFont(woff): %v", err)
	}
	after := measure(woffFam, "iiiiiiii")
	if after <= before*1.2 {
		t.Fatalf("WOFF family measured %v, before %v: fallback still used", after, before)
	}

	// Reject malformed/truncated WOFF and SFNT without disturbing the registered face.
	for _, bad := range [][]byte{nil, []byte("bad"), woff[:32], gomono.TTF[:128]} {
		if err := RegisterFont(bad); err == nil {
			t.Fatalf("RegisterFont(bad len=%d) succeeded, want error", len(bad))
		}
	}
	if still := measure(woffFam, "iiiiiiii"); still != after {
		t.Fatalf("working WOFF face changed after bad RegisterFont: %v -> %v", after, still)
	}

	// Register a 2-face TTC collection and verify both families work in CoreText.
	famA, famB := "NSGo Apple TTC Mono", "NSGo Apple TTC Smallcaps"
	beforeA := measure(famA, "iiiiiiii")
	beforeB := measure(famB, "lowercase letters")
	ttc := buildTTC(
		cloneFontWithFamily(t, gomono.TTF, famA),
		cloneFontWithFamily(t, gosmallcaps.TTF, famB),
	)
	if err := RegisterFont(ttc); err != nil {
		t.Fatalf("RegisterFont(ttc): %v", err)
	}
	if afterA := measure(famA, "iiiiiiii"); afterA <= beforeA*1.2 {
		t.Fatalf("TTC face A measured %v, before %v", afterA, beforeA)
	}
	if afterB := measure(famB, "lowercase letters"); afterB <= beforeB*1.05 {
		t.Fatalf("TTC face B measured %v, before %v", afterB, beforeB)
	}
}

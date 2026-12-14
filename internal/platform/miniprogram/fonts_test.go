package miniprogram

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"strings"
	"testing"
)

// minimalFont builds a minimal TrueType or OpenType font with OS/2 and name
// tables readable by fontfile.Describe.
func minimalFont(sfntTag, family string, weight uint16, italic bool) []byte {
	os2 := make([]byte, 64)
	binary.BigEndian.PutUint16(os2[4:], weight)
	if italic {
		binary.BigEndian.PutUint16(os2[62:], 1)
	}
	// Windows Unicode BMP English name record (platform 3, encoding 1, lang 0x0409, nameID 1).
	utf16Bytes := make([]byte, len(family)*2)
	for i := 0; i < len(family); i++ {
		binary.BigEndian.PutUint16(utf16Bytes[2*i:], uint16(family[i]))
	}
	nameTbl := make([]byte, 6+12+len(utf16Bytes))
	binary.BigEndian.PutUint16(nameTbl[2:], 1)    // count
	binary.BigEndian.PutUint16(nameTbl[4:], 6+12) // stringOffset
	rec := nameTbl[6:]
	binary.BigEndian.PutUint16(rec[0:], 3)
	binary.BigEndian.PutUint16(rec[2:], 1)
	binary.BigEndian.PutUint16(rec[4:], 0x0409)
	binary.BigEndian.PutUint16(rec[6:], 1)
	binary.BigEndian.PutUint16(rec[8:], uint16(len(utf16Bytes)))
	binary.BigEndian.PutUint16(rec[10:], 0)
	copy(nameTbl[6+12:], utf16Bytes)

	const numTables = 2
	headerLen := 12 + 16*numTables
	os2Off := headerLen
	nameOff := os2Off + len(os2)
	out := make([]byte, nameOff+len(nameTbl))
	copy(out[:4], sfntTag)
	binary.BigEndian.PutUint16(out[4:], numTables)

	writeRec := func(i int, tag string, off, length int) {
		r := out[12+16*i:]
		copy(r[:4], tag)
		binary.BigEndian.PutUint32(r[8:], uint32(off))
		binary.BigEndian.PutUint32(r[12:], uint32(length))
	}
	writeRec(0, "OS/2", os2Off, len(os2))
	writeRec(1, "name", nameOff, len(nameTbl))
	copy(out[os2Off:], os2)
	copy(out[nameOff:], nameTbl)
	return out
}

func TestBuildFontFaceSpec(t *testing.T) {
	ttf := minimalFont("\x00\x01\x00\x00", "Demo Sans", 600, false)
	spec, err := buildFontFaceSpec(ttf)
	if err != nil {
		t.Fatalf("buildFontFaceSpec(ttf): %v", err)
	}
	if spec.Family != "Demo Sans" || spec.Weight != "600" || spec.Style != "normal" {
		t.Fatalf("spec = %+v", spec)
	}
	if !strings.HasPrefix(spec.Source, `url("data:font/ttf;base64,`) || !strings.HasSuffix(spec.Source, `")`) {
		t.Fatalf("ttf source = %q", spec.Source)
	}

	otf := minimalFont("OTTO", "Demo Mono", 700, true)
	spec, err = buildFontFaceSpec(otf)
	if err != nil {
		t.Fatalf("buildFontFaceSpec(otf): %v", err)
	}
	if spec.Family != "Demo Mono" || spec.Weight != "700" || spec.Style != "italic" {
		t.Fatalf("otf spec = %+v", spec)
	}
	if !strings.HasPrefix(spec.Source, `url("data:font/otf;base64,`) {
		t.Fatalf("otf source = %q", spec.Source)
	}

	if _, err := buildFontFaceSpec([]byte("bad")); err == nil {
		t.Fatal("expected error for invalid font data")
	}

	// Wrap ttf in WOFF 1.0 and verify buildFontFaceSpec decodes it cleanly.
	var body bytes.Buffer
	numTables := int(binary.BigEndian.Uint16(ttf[4:6]))
	dir := make([]byte, numTables*20)
	baseOff := 44 + len(dir)
	totalSfnt := uint32(12 + 16*numTables)
	for i := range numTables {
		rec := 12 + 16*i
		tag := binary.BigEndian.Uint32(ttf[rec : rec+4])
		off := binary.BigEndian.Uint32(ttf[rec+8 : rec+12])
		length := binary.BigEndian.Uint32(ttf[rec+12 : rec+16])
		raw := ttf[off : off+length]
		padded := make([]byte, (len(raw)+3)&^3)
		copy(padded, raw)
		var sum uint32
		for j := 0; j < len(padded); j += 4 {
			sum += binary.BigEndian.Uint32(padded[j : j+4])
		}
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
		binary.BigEndian.PutUint32(dir[drec+12:drec+16], uint32(len(raw)))
		binary.BigEndian.PutUint32(dir[drec+16:drec+20], sum)
		totalSfnt += uint32(len(padded))
	}
	woff := make([]byte, 44+len(dir)+body.Len())
	copy(woff[:4], "wOFF")
	copy(woff[4:8], ttf[:4])
	binary.BigEndian.PutUint32(woff[8:12], uint32(len(woff)))
	binary.BigEndian.PutUint16(woff[12:14], uint16(numTables))
	binary.BigEndian.PutUint32(woff[16:20], totalSfnt)
	copy(woff[44:], dir)
	copy(woff[44+len(dir):], body.Bytes())

	spec, err = buildFontFaceSpec(woff)
	if err != nil {
		t.Fatalf("buildFontFaceSpec(woff): %v", err)
	}
	if spec.Family != "Demo Sans" || spec.Weight != "600" || spec.Style != "normal" {
		t.Fatalf("woff spec = %+v", spec)
	}
	if !strings.HasPrefix(spec.Source, `url("data:font/ttf;base64,`) {
		t.Fatalf("woff decoded source = %q", spec.Source)
	}
}

func TestResourceFileCandidates(t *testing.T) {
	for _, in := range []string{"fonts/Inter.ttf", "/fonts/Inter.ttf", "asset:fonts/Inter.ttf", "resources/fonts/Inter.ttf", "/resources/fonts/Inter.ttf"} {
		got := resourceFileCandidates(in)
		if len(got) != 2 || got[0] != "resources/fonts/Inter.ttf" || got[1] != "/resources/fonts/Inter.ttf" {
			t.Errorf("resourceFileCandidates(%q) = %v", in, got)
		}
	}
	if got := resourceFileCandidates(""); len(got) != 0 {
		t.Errorf("empty resourceFileCandidates = %v", got)
	}
}

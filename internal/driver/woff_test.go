package driver

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"reflect"
	"sort"
	"testing"

	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gosmallcaps"
	"golang.org/x/image/font/sfnt"
)

// encodeTestWOFF wraps a single-face SFNT (TTF/OTF) font into a spec-compliant
// WOFF 1.0 byte slice for testing.
func encodeTestWOFF(t *testing.T, sfntData []byte, compress bool, meta, priv []byte) []byte {
	t.Helper()
	if len(sfntData) < 12 {
		t.Fatal("sfnt too short")
	}
	flavor := binary.BigEndian.Uint32(sfntData[0:4])
	numTables := int(binary.BigEndian.Uint16(sfntData[4:6]))
	type tbl struct {
		tag      uint32
		raw      []byte
		comp     []byte
		checksum uint32
	}
	tables := make([]tbl, numTables)
	for i := range numTables {
		rec := 12 + 16*i
		tag := binary.BigEndian.Uint32(sfntData[rec : rec+4])
		off := binary.BigEndian.Uint32(sfntData[rec+8 : rec+12])
		length := binary.BigEndian.Uint32(sfntData[rec+12 : rec+16])
		raw := sfntData[off : off+length]
		padded := make([]byte, (len(raw)+3)&^3)
		copy(padded, raw)
		csum := sfntTableChecksum(padded, tag == sfntTagHead)
		comp := raw
		if compress {
			var buf bytes.Buffer
			zw := zlib.NewWriter(&buf)
			if _, err := zw.Write(raw); err != nil {
				t.Fatal(err)
			}
			if err := zw.Close(); err != nil {
				t.Fatal(err)
			}
			if buf.Len() < len(raw) {
				comp = buf.Bytes()
			}
		}
		tables[i] = tbl{tag: tag, raw: raw, comp: comp, checksum: csum}
	}
	sort.Slice(tables, func(i, j int) bool { return tables[i].tag < tables[j].tag })

	totalSfntSize := uint32(12 + 16*numTables)
	for _, tb := range tables {
		totalSfntSize += uint32((len(tb.raw) + 3) &^ 3)
	}

	var body bytes.Buffer
	dir := make([]byte, numTables*20)
	baseOff := 44 + len(dir)
	for i, tb := range tables {
		for body.Len()%4 != 0 {
			body.WriteByte(0)
		}
		off := uint32(baseOff + body.Len())
		body.Write(tb.comp)
		rec := i * 20
		binary.BigEndian.PutUint32(dir[rec:rec+4], tb.tag)
		binary.BigEndian.PutUint32(dir[rec+4:rec+8], off)
		binary.BigEndian.PutUint32(dir[rec+8:rec+12], uint32(len(tb.comp)))
		binary.BigEndian.PutUint32(dir[rec+12:rec+16], uint32(len(tb.raw)))
		binary.BigEndian.PutUint32(dir[rec+16:rec+20], tb.checksum)
	}

	var metaOff, metaLen, metaOrigLen uint32
	if len(meta) > 0 {
		for body.Len()%4 != 0 {
			body.WriteByte(0)
		}
		var mb bytes.Buffer
		zw := zlib.NewWriter(&mb)
		_, _ = zw.Write(meta)
		_ = zw.Close()
		metaOff = uint32(baseOff + body.Len())
		metaLen = uint32(mb.Len())
		metaOrigLen = uint32(len(meta))
		body.Write(mb.Bytes())
	}

	var privOff, privLen uint32
	if len(priv) > 0 {
		for body.Len()%4 != 0 {
			body.WriteByte(0)
		}
		privOff = uint32(baseOff + body.Len())
		privLen = uint32(len(priv))
		body.Write(priv)
	}

	out := make([]byte, 44+len(dir)+body.Len())
	binary.BigEndian.PutUint32(out[0:4], woff1Signature)
	binary.BigEndian.PutUint32(out[4:8], flavor)
	binary.BigEndian.PutUint32(out[8:12], uint32(len(out)))
	binary.BigEndian.PutUint16(out[12:14], uint16(numTables))
	binary.BigEndian.PutUint16(out[14:16], 0)
	binary.BigEndian.PutUint32(out[16:20], totalSfntSize)
	binary.BigEndian.PutUint16(out[20:22], 1)
	binary.BigEndian.PutUint16(out[22:24], 0)
	binary.BigEndian.PutUint32(out[24:28], metaOff)
	binary.BigEndian.PutUint32(out[28:32], metaLen)
	binary.BigEndian.PutUint32(out[32:36], metaOrigLen)
	binary.BigEndian.PutUint32(out[36:40], privOff)
	binary.BigEndian.PutUint32(out[40:44], privLen)
	copy(out[44:], dir)
	copy(out[44+len(dir):], body.Bytes())
	return out
}

func TestDecodeWOFFRealFixtures(t *testing.T) {
	fixtures := []struct {
		name       string
		ttf        []byte
		wantFamily string
	}{
		{"GoMono", gomono.TTF, "Go Mono"},
		{"GoSmallcaps", gosmallcaps.TTF, "Go Smallcaps"},
		{"GoBoldItalic", gobolditalic.TTF, "Go"},
	}
	for _, fx := range fixtures {
		for _, compress := range []bool{true, false} {
			mode := "raw"
			if compress {
				mode = "zlib"
			}
			t.Run(fx.name+"/"+mode, func(t *testing.T) {
				woff := encodeTestWOFF(t, fx.ttf, compress, []byte("<metadata/>"), []byte("priv"))
				if !IsWOFF1(woff) {
					t.Fatal("IsWOFF1 = false")
				}
				decoded, err := DecodeWOFF(woff)
				if err != nil {
					t.Fatalf("DecodeWOFF: %v", err)
				}
				if _, err := sfnt.Parse(decoded); err != nil {
					t.Fatalf("sfnt.Parse(decoded): %v", err)
				}
				// Verify family extraction parity between TTF and WOFF 1.0.
				if got, want := FontRegisteredFamilies(woff), FontRegisteredFamilies(fx.ttf); !reflect.DeepEqual(got, want) {
					t.Fatalf("FontRegisteredFamilies(woff) = %v, want %v", got, want)
				} else if !reflect.DeepEqual(got, []string{fx.wantFamily}) {
					t.Fatalf("FontRegisteredFamilies = %v, want [%s]", got, fx.wantFamily)
				}
				if got, want := FontDataFamilies(woff), FontDataFamilies(fx.ttf); !reflect.DeepEqual(got, want) {
					t.Fatalf("FontDataFamilies(woff) = %v, want %v", got, want)
				}
			})
		}
	}
}

func TestDecodeWOFFOpenTypeFlavor(t *testing.T) {
	otf := makeTestSFNT("OTTO", []struct {
		platform, encoding, lang, nameID uint16
		value                            string
		macRoman                         bool
	}{
		{3, 1, 0x0409, 1, "OpenType Legacy", false},
		{3, 1, 0x0409, 16, "OpenType Preferred", false},
	})
	woff := encodeTestWOFF(t, otf, true, nil, nil)
	decoded, err := DecodeWOFF(woff)
	if err != nil {
		t.Fatalf("DecodeWOFF(OTF): %v", err)
	}
	if string(decoded[:4]) != "OTTO" {
		t.Fatalf("decoded flavor = %q, want OTTO", string(decoded[:4]))
	}
	if got := FontRegisteredFamilies(woff); !reflect.DeepEqual(got, []string{"OpenType Preferred"}) {
		t.Fatalf("FontRegisteredFamilies = %v, want [OpenType Preferred]", got)
	}
	if got := FontDataFamilies(woff); !reflect.DeepEqual(got, []string{"OpenType Legacy", "OpenType Preferred"}) {
		t.Fatalf("FontDataFamilies = %v, want [OpenType Legacy OpenType Preferred]", got)
	}
}

func TestDecodeWOFFRejectsMalformedAndZipBombs(t *testing.T) {
	valid := encodeTestWOFF(t, gomono.TTF, true, nil, nil)

	mutate := func(fn func(b []byte)) []byte {
		cp := append([]byte(nil), valid...)
		fn(cp)
		return cp
	}

	// Build a zip bomb where a small compressed payload expands well past origLength.
	zipBombDeclaredSmall := func() []byte {
		var zbuf bytes.Buffer
		zw := zlib.NewWriter(&zbuf)
		_, _ = zw.Write(bytes.Repeat([]byte("A"), 256*1024))
		_ = zw.Close()
		comp := zbuf.Bytes()
		// Claim origLength is len(comp)+10 (smaller than actual 256 KiB expansion).
		origLen := uint32(len(comp) + 10)
		paddedOrig := (origLen + 3) &^ 3
		totalSfnt := uint32(12 + 16 + paddedOrig)
		off := uint32(44 + 20)
		out := make([]byte, int(off)+len(comp))
		binary.BigEndian.PutUint32(out[0:4], woff1Signature)
		binary.BigEndian.PutUint32(out[4:8], 0x00010000)
		binary.BigEndian.PutUint32(out[8:12], uint32(len(out)))
		binary.BigEndian.PutUint16(out[12:14], 1)
		binary.BigEndian.PutUint32(out[16:20], totalSfnt)
		copy(out[44:48], "name")
		binary.BigEndian.PutUint32(out[48:52], off)
		binary.BigEndian.PutUint32(out[52:56], uint32(len(comp)))
		binary.BigEndian.PutUint32(out[56:60], origLen)
		copy(out[off:], comp)
		return out
	}()

	// Zip bomb declaring > maxWOFFDecodedSize.
	zipBombHugeDeclared := mutate(func(b []byte) {
		binary.BigEndian.PutUint32(b[16:20], maxWOFFDecodedSize+4)
	})

	cases := []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"truncated-header", valid[:20]},
		{"truncated-body", valid[:len(valid)-10]},
		{"wrong-signature", mutate(func(b []byte) { copy(b[:4], "wOFX") })},
		{"bad-flavor-ttcf", mutate(func(b []byte) { copy(b[4:8], "ttcf") })},
		{"length-mismatch", mutate(func(b []byte) { binary.BigEndian.PutUint32(b[8:12], uint32(len(b)+4)) })},
		{"zero-tables", mutate(func(b []byte) { binary.BigEndian.PutUint16(b[12:14], 0) })},
		{"nonzero-reserved", mutate(func(b []byte) { binary.BigEndian.PutUint16(b[14:16], 1) })},
		{"total-sfnt-mismatch", mutate(func(b []byte) { binary.BigEndian.PutUint32(b[16:20], binary.BigEndian.Uint32(b[16:20])+4) })},
		{"unsorted-tags", mutate(func(b []byte) {
			// Swap first two directory entries.
			var tmp [20]byte
			copy(tmp[:], b[44:64])
			copy(b[44:64], b[64:84])
			copy(b[64:84], tmp[:])
		})},
		{"comp-gt-orig", mutate(func(b []byte) {
			orig := binary.BigEndian.Uint32(b[44+12 : 44+16])
			binary.BigEndian.PutUint32(b[44+8:44+12], orig+1)
		})},
		{"bad-checksum", mutate(func(b []byte) {
			csum := binary.BigEndian.Uint32(b[44+16 : 44+20])
			binary.BigEndian.PutUint32(b[44+16:44+20], csum^1)
		})},
		{"bad-zlib-payload", mutate(func(b []byte) {
			// Find first compressed table and corrupt its zlib bytes.
			n := int(binary.BigEndian.Uint16(b[12:14]))
			for i := range n {
				rec := 44 + 20*i
				off := binary.BigEndian.Uint32(b[rec+4 : rec+8])
				comp := binary.BigEndian.Uint32(b[rec+8 : rec+12])
				orig := binary.BigEndian.Uint32(b[rec+12 : rec+16])
				if comp < orig && comp > 4 {
					b[off+2] ^= 0xff
					b[off+3] ^= 0xff
					return
				}
			}
		})},
		{"meta-offset-zero-nonzero-len", mutate(func(b []byte) {
			binary.BigEndian.PutUint32(b[28:32], 12)
		})},
		{"meta-out-of-bounds", mutate(func(b []byte) {
			binary.BigEndian.PutUint32(b[24:28], uint32(len(b)))
			binary.BigEndian.PutUint32(b[28:32], 8)
		})},
		{"overlapping-tables", mutate(func(b []byte) {
			// Point entry 1 to entry 0's compressed data offset.
			off0 := binary.BigEndian.Uint32(b[44+4 : 44+8])
			binary.BigEndian.PutUint32(b[64+4:64+8], off0)
		})},
		{"too-many-tables", func() []byte {
			const n = maxWOFFTables + 1
			buf := make([]byte, woff1HeaderSize+n*woff1DirEntrySize)
			binary.BigEndian.PutUint32(buf[0:4], woff1Signature)
			binary.BigEndian.PutUint32(buf[4:8], 0x00010000)
			binary.BigEndian.PutUint32(buf[8:12], uint32(len(buf)))
			binary.BigEndian.PutUint16(buf[12:14], n)
			binary.BigEndian.PutUint32(buf[16:20], sfntHeaderSize+n*sfntDirEntrySize)
			return buf
		}()},
		{"zip-bomb-declared-small", zipBombDeclaredSmall},
		{"zip-bomb-huge-declared", zipBombHugeDeclared},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodeWOFF(tc.data); err == nil {
				t.Fatalf("DecodeWOFF(%s) succeeded, want error", tc.name)
			}
		})
	}
}

func TestValidateSFNTRejectsExcessiveTTCFaces(t *testing.T) {
	const count = maxTTCFaces + 1
	faceOff := uint32(12 + 4*count)
	ttc := make([]byte, int(faceOff)+len(gomono.TTF))
	copy(ttc[:4], "ttcf")
	binary.BigEndian.PutUint32(ttc[4:8], 0x00010000)
	binary.BigEndian.PutUint32(ttc[8:12], count)
	for i := range count {
		binary.BigEndian.PutUint32(ttc[12+4*i:16+4*i], faceOff)
	}
	copy(ttc[faceOff:], gomono.TTF)
	if err := ValidateSFNT(ttc); err == nil {
		t.Fatal("ValidateSFNT accepted TTC exceeding maxTTCFaces")
	}
}

func TestNormalizeFontDataRejectsTruncatedSFNTAndWOFF2(t *testing.T) {
	if _, err := NormalizeFontData(nil); err == nil {
		t.Fatal("nil accepted")
	}
	if _, err := NormalizeFontData([]byte("wOF2" + string(make([]byte, 48)))); err == nil {
		t.Fatal("WOFF2 accepted")
	}
	if _, err := NormalizeFontData(gomono.TTF[:256]); err == nil {
		t.Fatal("truncated TTF accepted")
	}
	if _, err := NormalizeFontData([]byte("not a font at all")); err == nil {
		t.Fatal("garbage accepted")
	}
	if got, err := NormalizeFontData(gomono.TTF); err != nil || len(got) != len(gomono.TTF) {
		t.Fatalf("NormalizeFontData(valid TTF) = (%d bytes, %v)", len(got), err)
	}
}

func TestFontRegisteredFamiliesFormattingAndCollections(t *testing.T) {
	special := makeTestSFNT("\x00\x01\x00\x00", []struct {
		platform, encoding, lang, nameID uint16
		value                            string
		macRoman                         bool
	}{
		{3, 1, 0x0409, 1, "Brand, Inc", false},
	})
	got := FontRegisteredFamilies(special)
	if !reflect.DeepEqual(got, []string{`"Brand, Inc"`}) {
		t.Fatalf("comma family = %v, want [\"Brand, Inc\"]", got)
	}
	parsed := FontFamilies(got[0])
	if !reflect.DeepEqual(parsed, []Family{{Kind: FamilyNamed, Name: "Brand, Inc"}}) {
		t.Fatalf("FontFamilies(%q) = %+v, want FamilyNamed Brand, Inc", got[0], parsed)
	}

	generic := makeTestSFNT("\x00\x01\x00\x00", []struct {
		platform, encoding, lang, nameID uint16
		value                            string
		macRoman                         bool
	}{
		{3, 1, 0x0409, 1, "serif", false},
	})
	got = FontRegisteredFamilies(generic)
	if !reflect.DeepEqual(got, []string{`"serif"`}) {
		t.Fatalf("generic-keyword family = %v, want [\"serif\"]", got)
	}
	if parsed := FontFamilies(got[0]); !reflect.DeepEqual(parsed, []Family{{Kind: FamilyNamed, Name: "serif"}}) {
		t.Fatalf("FontFamilies(%q) = %+v, want FamilyNamed serif", got[0], parsed)
	}

	// Collection with duplicate family (case-insensitive) and distinct second family.
	f1 := makeTestSFNT("\x00\x01\x00\x00", []struct {
		platform, encoding, lang, nameID uint16
		value                            string
		macRoman                         bool
	}{
		{3, 1, 0x0409, 1, "Alpha Regular", false},
		{3, 1, 0x0409, 16, "Alpha", false},
	})
	f2 := makeTestSFNT("\x00\x01\x00\x00", []struct {
		platform, encoding, lang, nameID uint16
		value                            string
		macRoman                         bool
	}{
		{3, 1, 0x0409, 1, "Alpha Bold", false},
		{3, 1, 0x0409, 16, "alpha", false},
	})
	f3 := makeTestSFNT("OTTO", []struct {
		platform, encoding, lang, nameID uint16
		value                            string
		macRoman                         bool
	}{
		{3, 1, 0x0804, 16, "思源黑体", false},
	})
	headerLen := uint32(12 + 4*3)
	off1 := headerLen
	off2 := off1 + uint32(len(f1))
	off3 := off2 + uint32(len(f2))
	ttc := make([]byte, int(off3)+len(f3))
	copy(ttc[:4], "ttcf")
	binary.BigEndian.PutUint32(ttc[4:], 0x00010000)
	binary.BigEndian.PutUint32(ttc[8:], 3)
	binary.BigEndian.PutUint32(ttc[12:], off1)
	binary.BigEndian.PutUint32(ttc[16:], off2)
	binary.BigEndian.PutUint32(ttc[20:], off3)
	copy(ttc[off1:], f1)
	binary.BigEndian.PutUint32(ttc[off1+20:], off1+28)
	copy(ttc[off2:], f2)
	binary.BigEndian.PutUint32(ttc[off2+20:], off2+28)
	copy(ttc[off3:], f3)
	binary.BigEndian.PutUint32(ttc[off3+20:], off3+28)

	if got := FontRegisteredFamilies(ttc); !reflect.DeepEqual(got, []string{"Alpha", "思源黑体"}) {
		t.Fatalf("TTC FontRegisteredFamilies = %v, want [Alpha 思源黑体]", got)
	}
}

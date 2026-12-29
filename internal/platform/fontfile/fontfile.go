// Package fontfile reads what the backends need to register an app's
// font files: the family, weight and slant of each face in a TrueType,
// OpenType, collection, WOFF 1.0 or WOFF2 file, from its name and OS/2 tables.
// Backends whose systems read font files themselves (CoreText, DirectWrite,
// fontconfig) need none of it; the web's FontFace and Android's Typeface
// take the family from the app.
package fontfile

import (
	"encoding/binary"
	"errors"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	tagOS2  uint32 = 'O'<<24 | 'S'<<16 | '/'<<8 | '2'
	tagFvar uint32 = 'f'<<24 | 'v'<<16 | 'a'<<8 | 'r'
	tagName uint32 = 'n'<<24 | 'a'<<16 | 'm'<<8 | 'e'
)

// Face is one face of a font file.
type Face struct {
	// Family is the face's typographic family, else its family.
	Family string
	// Weight is its OS/2 weight class, 100 to 900; 400 without one.
	Weight int
	// MinWeight and MaxWeight are the face's wght variable axis range (1 to
	// 1000) when present with MinWeight < MaxWeight; otherwise both equal
	// Weight.
	MinWeight, MaxWeight int
	Italic               bool
}

// Describe returns the faces of a font file (TTF, OTF, TTC/OTC, WOFF 1.0 or WOFF2).
func Describe(data []byte) ([]Face, error) {
	sfnt, err := driver.NormalizeFontData(data)
	if err != nil {
		return nil, err
	}
	if string(sfnt[:4]) != "ttcf" {
		f, err := face(sfnt, 0)
		if err != nil {
			return nil, err
		}
		return []Face{f}, nil
	}
	n := int(binary.BigEndian.Uint32(sfnt[8:]))
	if n <= 0 || 12+4*n > len(sfnt) {
		return nil, errors.New("fontfile: bad collection")
	}
	out := make([]Face, 0, n)
	for i := range n {
		f, err := face(sfnt, int(binary.BigEndian.Uint32(sfnt[12+4*i:])))
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// face reads the face whose table directory is at offset.
func face(data []byte, offset int) (Face, error) {
	if offset < 0 || offset+12 > len(data) {
		return Face{}, errors.New("fontfile: bad offset")
	}
	switch string(data[offset : offset+4]) {
	case "\x00\x01\x00\x00", "OTTO", "true":
	default:
		return Face{}, errors.New("fontfile: not a TrueType or OpenType font")
	}
	var os2, fvar, names []byte
	n := int(binary.BigEndian.Uint16(data[offset+4:]))
	for i := range n {
		rec := offset + 12 + 16*i
		if rec+16 > len(data) {
			return Face{}, errors.New("fontfile: bad table directory")
		}
		at, size := int(binary.BigEndian.Uint32(data[rec+8:])), int(binary.BigEndian.Uint32(data[rec+12:]))
		if at < 0 || size < 0 || at > len(data) || size > len(data)-at {
			return Face{}, errors.New("fontfile: truncated table data")
		}
		switch binary.BigEndian.Uint32(data[rec : rec+4]) {
		case tagOS2:
			os2 = data[at : at+size]
		case tagFvar:
			fvar = data[at : at+size]
		case tagName:
			names = data[at : at+size]
		}
	}
	f := Face{Weight: 400}
	if len(os2) >= 64 {
		if w := int(binary.BigEndian.Uint16(os2[4:])); w >= 1 && w <= 1000 {
			f.Weight = w
		}
		f.Italic = binary.BigEndian.Uint16(os2[62:])&1 != 0
	}
	f.MinWeight, f.MaxWeight = f.Weight, f.Weight
	if lo, hi, ok := fvarWeightRange(fvar); ok {
		f.MinWeight, f.MaxWeight = lo, hi
	}
	f.Family = familyName(names)
	if f.Family == "" {
		return Face{}, errors.New("fontfile: no family name")
	}
	return f, nil
}

type nameCand struct {
	winEn      []byte
	unicodeAny []byte
	mac        []byte
}

func (c *nameCand) record(platform, encoding, language uint16, raw []byte) {
	switch {
	case platform == 3 && (encoding == 1 || encoding == 10):
		if len(raw)%2 != 0 || isBlankUTF16BE(raw) {
			return
		}
		if language == 0x409 || language&0xff == 0x09 {
			if c.winEn == nil {
				c.winEn = raw
			}
			return
		}
		if c.unicodeAny == nil {
			c.unicodeAny = raw
		}
	case platform == 0:
		if len(raw)%2 != 0 || c.unicodeAny != nil || isBlankUTF16BE(raw) {
			return
		}
		c.unicodeAny = raw
	case platform == 1 && encoding == 0:
		if c.mac == nil && !isBlankBytes(raw) {
			c.mac = raw
		}
	}
}

func (c *nameCand) decode() string {
	if c.winEn != nil {
		return decodeUTF16BE(c.winEn)
	}
	if c.unicodeAny != nil {
		return decodeUTF16BE(c.unicodeAny)
	}
	if c.mac != nil {
		return strings.TrimSpace(string(c.mac))
	}
	return ""
}

// familyName returns the typographic family (nameID 16) when present, else the
// family name (nameID 1), preferring Windows Unicode English, then any Unicode
// record, else Macintosh Roman.
func familyName(t []byte) string {
	if len(t) < 6 {
		return ""
	}
	count := int(binary.BigEndian.Uint16(t[2:]))
	stringsOff := int(binary.BigEndian.Uint16(t[4:]))
	if stringsOff > len(t) {
		return ""
	}
	var fam, typo nameCand
	for i := range count {
		rec := 6 + 12*i
		if rec+12 > len(t) {
			break
		}
		nameID := binary.BigEndian.Uint16(t[rec+6:])
		if nameID != 1 && nameID != 16 {
			continue
		}
		size, at := int(binary.BigEndian.Uint16(t[rec+8:])), stringsOff+int(binary.BigEndian.Uint16(t[rec+10:]))
		if size == 0 || at < stringsOff || at+size > len(t) {
			continue
		}
		platform, encoding := binary.BigEndian.Uint16(t[rec:]), binary.BigEndian.Uint16(t[rec+2:])
		language := binary.BigEndian.Uint16(t[rec+4:])
		raw := t[at : at+size]
		if nameID == 16 {
			typo.record(platform, encoding, language, raw)
			if typo.winEn != nil {
				return decodeUTF16BE(typo.winEn)
			}
		} else {
			fam.record(platform, encoding, language, raw)
		}
	}
	if s := typo.decode(); s != "" {
		return s
	}
	return fam.decode()
}

func isBlankBytes(b []byte) bool {
	for _, c := range b {
		if c >= utf8.RuneSelf {
			return strings.TrimSpace(string(b)) == ""
		}
		if c != ' ' && c != '\t' && c != '\n' && c != '\r' && c != '\v' && c != '\f' {
			return false
		}
	}
	return true
}

func isBlankUTF16BE(raw []byte) bool {
	for i := 0; i < len(raw); i += 2 {
		u := binary.BigEndian.Uint16(raw[i:])
		if u >= utf8.RuneSelf {
			if !unicode.IsSpace(rune(u)) {
				return false
			}
			continue
		}
		if u != ' ' && u != '\t' && u != '\n' && u != '\r' && u != '\v' && u != '\f' {
			return false
		}
	}
	return true
}

func decodeUTF16BE(raw []byte) string {
	n := len(raw) / 2
	var stack [192]byte
	buf := stack[:0]
	if n*3 > len(stack) {
		buf = make([]byte, 0, n*3)
	}
	for i := 0; i < n; i++ {
		u := binary.BigEndian.Uint16(raw[2*i:])
		var r rune
		if utf16.IsSurrogate(rune(u)) && i+1 < n {
			u2 := binary.BigEndian.Uint16(raw[2*(i+1):])
			if r = utf16.DecodeRune(rune(u), rune(u2)); r != unicode.ReplacementChar {
				i++
			}
		} else if utf16.IsSurrogate(rune(u)) {
			r = unicode.ReplacementChar
		} else {
			r = rune(u)
		}
		buf = utf8.AppendRune(buf, r)
	}
	return strings.TrimSpace(string(buf))
}

// fvarWeightRange reads the wght axis [min, max] from an OpenType fvar table,
// rounded and clamped to [1, 1000], returning ok when min < max.
func fvarWeightRange(t []byte) (lo, hi int, ok bool) {
	if len(t) < 16 {
		return 0, 0, false
	}
	axesOff := int(binary.BigEndian.Uint16(t[4:]))
	axisCount := int(binary.BigEndian.Uint16(t[8:]))
	axisSize := int(binary.BigEndian.Uint16(t[10:]))
	if axisSize < 20 || axesOff < 16 || axesOff+axisCount*axisSize > len(t) {
		return 0, 0, false
	}
	for i := range axisCount {
		rec := axesOff + i*axisSize
		if string(t[rec:rec+4]) != "wght" {
			continue
		}
		minFixed := int32(binary.BigEndian.Uint32(t[rec+4:]))
		maxFixed := int32(binary.BigEndian.Uint32(t[rec+12:]))
		minVal := fixedToWeight(minFixed)
		maxVal := fixedToWeight(maxFixed)
		if minVal < maxVal {
			return minVal, maxVal, true
		}
		return 0, 0, false
	}
	return 0, 0, false
}

func fixedToWeight(v int32) int {
	// 16.16 fixed-point rounded to nearest integer and clamped to [1, 1000].
	n := int((int64(v) + 0x8000) >> 16)
	return min(max(n, 1), 1000)
}

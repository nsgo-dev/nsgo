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
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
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
	var out []Face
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
	tables := map[string][]byte{}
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
		tables[string(data[rec:rec+4])] = data[at : at+size]
	}
	f := Face{Weight: 400}
	if os2 := tables["OS/2"]; len(os2) >= 64 {
		if w := int(binary.BigEndian.Uint16(os2[4:])); w >= 1 && w <= 1000 {
			f.Weight = w
		}
		f.Italic = binary.BigEndian.Uint16(os2[62:])&1 != 0
	}
	f.MinWeight, f.MaxWeight = f.Weight, f.Weight
	if lo, hi, ok := fvarWeightRange(tables["fvar"]); ok {
		f.MinWeight, f.MaxWeight = lo, hi
	}
	names := tables["name"]
	family, typographic := name(names, 1), name(names, 16)
	f.Family = typographic
	if f.Family == "" {
		f.Family = family
	}
	if f.Family == "" {
		return Face{}, errors.New("fontfile: no family name")
	}
	return f, nil
}

// name returns name id's preferred string, preferring Windows Unicode English,
// then any Unicode record, else Macintosh Roman.
func name(t []byte, id uint16) string {
	if len(t) < 6 {
		return ""
	}
	count := int(binary.BigEndian.Uint16(t[2:]))
	stringsOff := int(binary.BigEndian.Uint16(t[4:]))
	if stringsOff > len(t) {
		return ""
	}
	var unicodeAny, mac string
	for i := range count {
		rec := 6 + 12*i
		if rec+12 > len(t) {
			break
		}
		platform, encoding := binary.BigEndian.Uint16(t[rec:]), binary.BigEndian.Uint16(t[rec+2:])
		language, nameID := binary.BigEndian.Uint16(t[rec+4:]), binary.BigEndian.Uint16(t[rec+6:])
		size, at := int(binary.BigEndian.Uint16(t[rec+8:])), stringsOff+int(binary.BigEndian.Uint16(t[rec+10:]))
		if nameID != id || size == 0 || at < stringsOff || at+size > len(t) {
			continue
		}
		raw := t[at : at+size]
		switch {
		case platform == 3 && (encoding == 1 || encoding == 10):
			if len(raw)%2 != 0 {
				continue
			}
			units := make([]uint16, len(raw)/2)
			for k := range units {
				units[k] = binary.BigEndian.Uint16(raw[2*k:])
			}
			s := strings.TrimSpace(string(utf16.Decode(units)))
			if s == "" {
				continue
			}
			if language == 0x409 || language&0xff == 0x09 {
				return s
			}
			if unicodeAny == "" {
				unicodeAny = s
			}
		case platform == 0:
			if len(raw)%2 != 0 {
				continue
			}
			if unicodeAny == "" {
				units := make([]uint16, len(raw)/2)
				for k := range units {
					units[k] = binary.BigEndian.Uint16(raw[2*k:])
				}
				unicodeAny = strings.TrimSpace(string(utf16.Decode(units)))
			}
		case platform == 1 && encoding == 0 && mac == "":
			mac = strings.TrimSpace(string(raw))
		}
	}
	if unicodeAny != "" {
		return unicodeAny
	}
	return mac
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

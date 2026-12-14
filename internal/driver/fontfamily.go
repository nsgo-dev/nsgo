package driver

import (
	"encoding/binary"
	"strings"
	"unicode/utf16"
)

// FamilyKind is what a family of a fontFamily list names.
type FamilyKind uint8

const (
	// FamilyNamed is a family installed or registered by the app.
	FamilyNamed FamilyKind = iota
	// FamilySystem is the system font: system-ui, sans-serif and their
	// kind.
	FamilySystem
	FamilySerif
	FamilyMonospace
	// FamilyRounded is the system's rounded font, where it has one.
	FamilyRounded
)

// Family is a family of a fontFamily list.
type Family struct {
	Kind FamilyKind
	Name string
}

// FontFamilies reads a fontFamily value, most preferred first, as CSS
// lists families: names separated by commas, each trimmed and unquoted
// (`Inter, "Noto Sans SC", sans-serif`). A quoted name runs to its closing
// quote, commas and all, and is always a family's name. Text is set in
// the first family a platform has, and a character that family lacks in
// the next that has it.
func FontFamilies(value string) []Family {
	var out []Family
	for rest := value; ; {
		rest = strings.TrimSpace(rest)
		if rest == "" {
			return out
		}
		var name string
		quoted := rest[0] == '"' || rest[0] == '\''
		if quoted {
			body := rest[1:]
			end := strings.IndexByte(body, rest[0])
			if end < 0 {
				end = len(body)
			}
			name = strings.TrimSpace(body[:end])
			rest = ""
			if end < len(body) {
				if _, after, ok := strings.Cut(body[end+1:], ","); ok {
					rest = after
				}
			}
		} else {
			name, rest, _ = strings.Cut(rest, ",")
			name = strings.TrimSpace(name)
		}
		if name == "" {
			continue
		}
		f := Family{Name: name}
		if !quoted {
			switch name {
			case "system-ui", "sans-serif", "ui-sans-serif", "-apple-system", "BlinkMacSystemFont":
				f = Family{Kind: FamilySystem}
			case "serif", "ui-serif":
				f = Family{Kind: FamilySerif}
			case "monospace", "ui-monospace":
				f = Family{Kind: FamilyMonospace}
			case "ui-rounded":
				f = Family{Kind: FamilyRounded}
			}
		}
		out = append(out, f)
	}
}

// FontDataFamilies extracts the distinct family names (name IDs 1 and 16)
// declared in a TrueType, OpenType, TrueType Collection, or WOFF 1.0 font file.
// It returns nil when data is not a recognized valid font file or declares no
// family names, signaling callers to fall back to full font invalidation.
func FontDataFamilies(data []byte) []string {
	sfnt, err := NormalizeFontData(data)
	if err != nil {
		return nil
	}
	var out []string
	seen := map[string]struct{}{}
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, name)
	}
	if string(sfnt[:4]) == "ttcf" {
		count := binary.BigEndian.Uint32(sfnt[8:12])
		for i := range count {
			off := binary.BigEndian.Uint32(sfnt[12+4*i:])
			if !sfntFaceFamilies(sfnt, uint64(off), add) {
				return nil
			}
		}
		return out
	}
	if !sfntFaceFamilies(sfnt, 0, add) {
		return nil
	}
	return out
}

// FontRegisteredFamilies returns the unique primary family names registered by
// a TrueType, OpenType, TrueType Collection, or WOFF 1.0 font file, formatted
// so each entry can be used directly in Style.FontFamily. Each face prefers its
// typographic family (name ID 16) over its legacy family (name ID 1), matching
// platform font registration; duplicates across faces are collapsed
// case-insensitively while preserving distinct families in collections.
func FontRegisteredFamilies(data []byte) []string {
	sfnt, err := NormalizeFontData(data)
	if err != nil {
		return nil
	}
	var out []string
	seen := map[string]struct{}{}
	addFace := func(offset uint64) bool {
		tbl := sfntNameTable(sfnt, offset)
		if tbl == nil {
			return false
		}
		name := readSFNTPreferredName(tbl, 16)
		if name == "" {
			name = readSFNTPreferredName(tbl, 1)
		}
		name = strings.TrimSpace(name)
		if name == "" {
			return true
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			return true
		}
		seen[key] = struct{}{}
		out = append(out, formatFontFamilyName(name))
		return true
	}
	if string(sfnt[:4]) == "ttcf" {
		count := binary.BigEndian.Uint32(sfnt[8:12])
		for i := range count {
			off := binary.BigEndian.Uint32(sfnt[12+4*i:])
			if !addFace(uint64(off)) {
				return nil
			}
		}
		return out
	}
	if !addFace(0) {
		return nil
	}
	return out
}

func isGenericFontFamily(name string) bool {
	switch name {
	case "system-ui", "sans-serif", "ui-sans-serif", "-apple-system", "BlinkMacSystemFont",
		"serif", "ui-serif", "monospace", "ui-monospace", "ui-rounded":
		return true
	}
	return false
}

// formatFontFamilyName returns name unchanged unless quoting is required for
// FontFamilies to parse it back as a single FamilyNamed entry.
func formatFontFamilyName(name string) string {
	if !isGenericFontFamily(name) && !strings.ContainsAny(name, ",\"'") {
		return name
	}
	if !strings.ContainsRune(name, '"') {
		return `"` + name + `"`
	}
	if !strings.ContainsRune(name, '\'') {
		return `'` + name + `'`
	}
	return `"` + strings.ReplaceAll(name, `"`, "") + `"`
}

func sfntNameTable(data []byte, offset uint64) []byte {
	size := uint64(len(data))
	if offset+12 > size {
		return nil
	}
	switch string(data[offset : offset+4]) {
	case "\x00\x01\x00\x00", "OTTO", "true":
	default:
		return nil
	}
	numTables := uint64(binary.BigEndian.Uint16(data[offset+4 : offset+6]))
	if offset+12+16*numTables > size {
		return nil
	}
	for i := range numTables {
		rec := offset + 12 + 16*i
		if string(data[rec:rec+4]) != "name" {
			continue
		}
		at := uint64(binary.BigEndian.Uint32(data[rec+8 : rec+12]))
		length := uint64(binary.BigEndian.Uint32(data[rec+12 : rec+16]))
		if at > size || length > size-at || length < 6 {
			return nil
		}
		return data[at : at+length]
	}
	return nil
}

func sfntFaceFamilies(data []byte, offset uint64, add func(string)) bool {
	tbl := sfntNameTable(data, offset)
	if tbl == nil {
		return false
	}
	readSFNTNameFamilies(tbl, add)
	return true
}

// readSFNTPreferredName returns the preferred string for nameID in a name
// table, preferring Windows Unicode English, then any Unicode record, then
// Macintosh Roman.
func readSFNTPreferredName(tbl []byte, id uint16) string {
	count := int(binary.BigEndian.Uint16(tbl[2:4]))
	stringsOff := int(binary.BigEndian.Uint16(tbl[4:6]))
	if stringsOff > len(tbl) {
		return ""
	}
	var unicodeAny, mac string
	for i := range count {
		rec := 6 + 12*i
		if rec+12 > len(tbl) {
			break
		}
		platform := binary.BigEndian.Uint16(tbl[rec : rec+2])
		encoding := binary.BigEndian.Uint16(tbl[rec+2 : rec+4])
		language := binary.BigEndian.Uint16(tbl[rec+4 : rec+6])
		nameID := binary.BigEndian.Uint16(tbl[rec+6 : rec+8])
		if nameID != id {
			continue
		}
		length := int(binary.BigEndian.Uint16(tbl[rec+8 : rec+10]))
		at := stringsOff + int(binary.BigEndian.Uint16(tbl[rec+10:rec+12]))
		if length == 0 || at < stringsOff || at+length > len(tbl) {
			continue
		}
		raw := tbl[at : at+length]
		switch {
		case platform == 3 && (encoding == 1 || encoding == 10):
			if len(raw)%2 != 0 {
				continue
			}
			s := strings.TrimSpace(decodeUTF16BE(raw))
			if s == "" {
				continue
			}
			if language == 0x0409 || language&0xff == 0x09 {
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
				unicodeAny = strings.TrimSpace(decodeUTF16BE(raw))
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

func decodeUTF16BE(raw []byte) string {
	units := make([]uint16, len(raw)/2)
	for k := range units {
		units[k] = binary.BigEndian.Uint16(raw[2*k : 2*k+2])
	}
	return string(utf16.Decode(units))
}

func readSFNTNameFamilies(tbl []byte, add func(string)) {
	count := int(binary.BigEndian.Uint16(tbl[2:4]))
	stringsOff := int(binary.BigEndian.Uint16(tbl[4:6]))
	if stringsOff > len(tbl) {
		return
	}
	for i := range count {
		rec := 6 + 12*i
		if rec+12 > len(tbl) {
			break
		}
		platform := binary.BigEndian.Uint16(tbl[rec : rec+2])
		encoding := binary.BigEndian.Uint16(tbl[rec+2 : rec+4])
		nameID := binary.BigEndian.Uint16(tbl[rec+6 : rec+8])
		if nameID != 1 && nameID != 16 {
			continue
		}
		length := int(binary.BigEndian.Uint16(tbl[rec+8 : rec+10]))
		at := stringsOff + int(binary.BigEndian.Uint16(tbl[rec+10:rec+12]))
		if length == 0 || at < stringsOff || at+length > len(tbl) {
			continue
		}
		raw := tbl[at : at+length]
		switch {
		case platform == 0 || (platform == 3 && (encoding == 1 || encoding == 10)):
			if len(raw)%2 != 0 {
				continue
			}
			add(decodeUTF16BE(raw))
		case platform == 1 && encoding == 0:
			add(string(raw))
		}
	}
}

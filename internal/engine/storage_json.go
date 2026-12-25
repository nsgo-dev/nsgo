package engine

import (
	"bytes"
	"errors"
	"maps"
	"slices"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// encodeStringMap encodes entries as a JSON object without importing encoding/json,
// keeping reflect and encoding/json unlinked from apps that do not otherwise use JSON.
func encodeStringMap(entries map[string]string) []byte {
	if len(entries) == 0 {
		return []byte("{}")
	}
	keys := slices.Sorted(maps.Keys(entries))
	b := []byte{'{'}
	for i, k := range keys {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendJSONString(b, k)
		b = append(b, ':')
		b = appendJSONString(b, entries[k])
	}
	b = append(b, '}')
	return b
}

func appendJSONString(b []byte, s string) []byte {
	b = append(b, '"')
	start := 0
	for i := 0; i < len(s); {
		if c := s[i]; c < utf8.RuneSelf {
			if c >= 0x20 && c != '"' && c != '\\' && c != '<' && c != '>' && c != '&' {
				i++
				continue
			}
			b = append(b, s[start:i]...)
			switch c {
			case '"', '\\':
				b = append(b, '\\', c)
			case '\b':
				b = append(b, '\\', 'b')
			case '\f':
				b = append(b, '\\', 'f')
			case '\n':
				b = append(b, '\\', 'n')
			case '\r':
				b = append(b, '\\', 'r')
			case '\t':
				b = append(b, '\\', 't')
			default:
				const hex = "0123456789abcdef"
				b = append(b, '\\', 'u', '0', '0', hex[c>>4], hex[c&0xf])
			}
			i++
			start = i
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			b = append(b, s[start:i]...)
			b = append(b, `\ufffd`...)
			i++
			start = i
			continue
		}
		if r == '\u2028' || r == '\u2029' {
			b = append(b, s[start:i]...)
			b = append(b, `\u202`...)
			b = append(b, byte('8'+(r-'\u2028')))
			i += size
			start = i
			continue
		}
		i += size
	}
	b = append(b, s[start:]...)
	b = append(b, '"')
	return b
}

// appendChange appends c to b as a line of the storage log: a JSON array,
// ["set", key, value], ["remove", key] or ["clear"], and a line feed, which
// no JSON string holds raw.
func appendChange(b []byte, c driver.StorageChange) []byte {
	switch c.Op {
	case driver.StorageSet:
		b = append(b, `["set",`...)
		b = appendJSONString(b, c.Key)
		b = append(b, ',')
		b = appendJSONString(b, c.Value)
	case driver.StorageRemove:
		b = append(b, `["remove",`...)
		b = appendJSONString(b, c.Key)
	case driver.StorageClear:
		b = append(b, `["clear"`...)
	default:
		return b
	}
	return append(b, ']', '\n')
}

// decodeChange returns the change a line of the storage log holds, without
// its line feed, and false when it holds none.
func decodeChange(line []byte) (driver.StorageChange, bool) {
	p := jsonParser{b: line}
	p.skipWS()
	if !p.consumeByte('[') {
		return driver.StorageChange{}, false
	}
	var fields []string
	for {
		p.skipWS()
		if len(fields) == 0 && p.consumeByte(']') {
			break
		}
		field, err := p.readString()
		if err != nil {
			return driver.StorageChange{}, false
		}
		fields = append(fields, field)
		p.skipWS()
		if p.consumeByte(']') {
			break
		}
		if !p.consumeByte(',') || len(fields) == 3 {
			return driver.StorageChange{}, false
		}
	}
	p.skipWS()
	if p.i != len(p.b) || len(fields) == 0 {
		return driver.StorageChange{}, false
	}
	switch {
	case fields[0] == "set" && len(fields) == 3:
		return driver.StorageChange{Op: driver.StorageSet, Key: fields[1], Value: fields[2]}, true
	case fields[0] == "remove" && len(fields) == 2:
		return driver.StorageChange{Op: driver.StorageRemove, Key: fields[1]}, true
	case fields[0] == "clear" && len(fields) == 1:
		return driver.StorageChange{Op: driver.StorageClear}, true
	}
	return driver.StorageChange{}, false
}

// replayLog applies the changes log holds to entries, when not nil, up to
// its first line that is not a whole change, such as one a crash cut short,
// and returns the bytes of those it applied.
func replayLog(entries map[string]string, log []byte) int64 {
	applied := 0
	for {
		end := bytes.IndexByte(log[applied:], '\n')
		if end < 0 {
			break
		}
		c, ok := decodeChange(log[applied : applied+end])
		if !ok {
			break
		}
		if entries != nil {
			applyChange(entries, c)
		}
		applied += end + 1
	}
	return int64(applied)
}

func applyChange(entries map[string]string, c driver.StorageChange) {
	switch c.Op {
	case driver.StorageSet:
		entries[c.Key] = c.Value
	case driver.StorageRemove:
		delete(entries, c.Key)
	case driver.StorageClear:
		clear(entries)
	}
}

var errInvalidStorageJSON = errors.New("invalid storage JSON")

// decodeStringMap decodes a JSON object (or null) of string values into a map.
func decodeStringMap(data []byte) (map[string]string, error) {
	p := jsonParser{b: data}
	p.skipWS()
	if p.consumeLiteral("null") {
		p.skipWS()
		if p.i != len(p.b) {
			return nil, errInvalidStorageJSON
		}
		return nil, nil
	}
	if !p.consumeByte('{') {
		return nil, errInvalidStorageJSON
	}
	p.skipWS()
	out := map[string]string{}
	if p.consumeByte('}') {
		p.skipWS()
		if p.i != len(p.b) {
			return nil, errInvalidStorageJSON
		}
		return out, nil
	}
	for {
		p.skipWS()
		k, err := p.readString()
		if err != nil {
			return nil, err
		}
		p.skipWS()
		if !p.consumeByte(':') {
			return nil, errInvalidStorageJSON
		}
		p.skipWS()
		v, err := p.readString()
		if err != nil {
			return nil, err
		}
		out[k] = v
		p.skipWS()
		if p.consumeByte('}') {
			break
		}
		if !p.consumeByte(',') {
			return nil, errInvalidStorageJSON
		}
	}
	p.skipWS()
	if p.i != len(p.b) {
		return nil, errInvalidStorageJSON
	}
	return out, nil
}

type jsonParser struct {
	b []byte
	i int
}

func (p *jsonParser) skipWS() {
	for p.i < len(p.b) {
		switch p.b[p.i] {
		case ' ', '\t', '\r', '\n':
			p.i++
		default:
			return
		}
	}
}

func (p *jsonParser) consumeByte(c byte) bool {
	if p.i < len(p.b) && p.b[p.i] == c {
		p.i++
		return true
	}
	return false
}

func (p *jsonParser) consumeLiteral(lit string) bool {
	if len(p.b)-p.i < len(lit) {
		return false
	}
	for j := range len(lit) {
		if p.b[p.i+j] != lit[j] {
			return false
		}
	}
	p.i += len(lit)
	return true
}

func (p *jsonParser) readString() (string, error) {
	if !p.consumeByte('"') {
		return "", errInvalidStorageJSON
	}
	start := p.i
	var buf []byte
	for p.i < len(p.b) {
		c := p.b[p.i]
		if c == '"' {
			if buf == nil {
				s := string(p.b[start:p.i])
				p.i++
				return s, nil
			}
			buf = append(buf, p.b[start:p.i]...)
			p.i++
			return string(buf), nil
		}
		if c < 0x20 {
			return "", errInvalidStorageJSON
		}
		if c == '\\' {
			buf = append(buf, p.b[start:p.i]...)
			p.i++
			if p.i >= len(p.b) {
				return "", errInvalidStorageJSON
			}
			esc := p.b[p.i]
			p.i++
			switch esc {
			case '"', '\\', '/':
				buf = append(buf, esc)
			case 'b':
				buf = append(buf, '\b')
			case 'f':
				buf = append(buf, '\f')
			case 'n':
				buf = append(buf, '\n')
			case 'r':
				buf = append(buf, '\r')
			case 't':
				buf = append(buf, '\t')
			case 'u':
				r, err := p.readHex4()
				if err != nil {
					return "", err
				}
				if utf16.IsSurrogate(r) {
					if p.i+6 <= len(p.b) && p.b[p.i] == '\\' && p.b[p.i+1] == 'u' {
						saved := p.i
						p.i += 2
						r2, err := p.readHex4()
						if err == nil {
							r = utf16.DecodeRune(r, r2)
						} else {
							p.i = saved
							r = utf8.RuneError
						}
					} else {
						r = utf8.RuneError
					}
				}
				buf = utf8.AppendRune(buf, r)
			default:
				return "", errInvalidStorageJSON
			}
			start = p.i
			continue
		}
		p.i++
	}
	return "", errInvalidStorageJSON
}

func (p *jsonParser) readHex4() (rune, error) {
	if p.i+4 > len(p.b) {
		return 0, errInvalidStorageJSON
	}
	v, err := strconv.ParseUint(string(p.b[p.i:p.i+4]), 16, 16)
	if err != nil {
		return 0, errInvalidStorageJSON
	}
	p.i += 4
	return rune(v), nil
}

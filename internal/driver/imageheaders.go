package driver

import (
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// CanonicalHeaderKey returns name with its first byte and each byte after '-'
// upper-cased and remaining ASCII letters lower-cased, matching
// net/textproto.CanonicalMIMEHeaderKey.
func CanonicalHeaderKey(name string) string {
	b := []byte(strings.TrimSpace(name))
	upper := true
	for i, c := range b {
		switch {
		case upper && 'a' <= c && c <= 'z':
			b[i] = c - 'a' + 'A'
		case !upper && 'A' <= c && c <= 'Z':
			b[i] = c - 'A' + 'a'
		}
		upper = c == '-'
	}
	return string(b)
}

// NormalizeImageHeaders returns a freshly allocated, canonicalized copy of
// headers, dropping invalid names, values with control characters, empty
// values, and hop-by-hop/framing headers. It returns nil when no headers remain.
func NormalizeImageHeaders(headers map[string]string) map[string]string {
	if len(headers) == 0 {
		return nil
	}
	out := make(map[string]string, len(headers))
	for _, rawKey := range slices.Sorted(maps.Keys(headers)) {
		trimmedKey := strings.Trim(rawKey, " \t")
		if !isValidHeaderName(trimmedKey) {
			continue
		}
		canon := CanonicalHeaderKey(trimmedKey)
		if isSkippedImageHeader(canon) {
			continue
		}
		val, ok := cleanHeaderValue(headers[rawKey])
		if !ok {
			continue
		}
		out[canon] = val
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// SameImageHeaders reports whether a and b normalize to the same header set.
func SameImageHeaders(a, b map[string]string) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return maps.Equal(NormalizeImageHeaders(a), NormalizeImageHeaders(b))
}

// ImageHeadersKey returns a deterministic SHA-256 hex digest identifying
// headers after normalization, or "" if none remain. It never exposes raw
// header values.
func ImageHeadersKey(headers map[string]string) string {
	norm := NormalizeImageHeaders(headers)
	if len(norm) == 0 {
		return ""
	}
	var buf []byte
	for _, k := range slices.Sorted(maps.Keys(norm)) {
		v := norm[k]
		buf = binary.BigEndian.AppendUint32(buf, uint32(len(k)))
		buf = append(buf, k...)
		buf = binary.BigEndian.AppendUint32(buf, uint32(len(v)))
		buf = append(buf, v...)
	}
	return fmt.Sprintf("%x", Sum256(buf))
}

func isValidHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for i := range len(name) {
		c := name[i]
		if ('0' <= c && c <= '9') || ('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z') {
			continue
		}
		switch c {
		case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			continue
		default:
			return false
		}
	}
	return true
}

func cleanHeaderValue(val string) (string, bool) {
	for i := range len(val) {
		c := val[i]
		if c == '\r' || c == '\n' || c == 0 || (c < 0x20 && c != '\t') || c == 0x7f {
			return "", false
		}
	}
	val = strings.Trim(val, " \t")
	if val == "" {
		return "", false
	}
	return val, true
}

func isSkippedImageHeader(canon string) bool {
	switch canon {
	case "Connection", "Content-Length", "Host", "Keep-Alive",
		"Proxy-Authenticate", "Proxy-Authorization", "Proxy-Connection",
		"Te", "Trailer", "Transfer-Encoding", "Upgrade",
		"Range", "If-Range", "Accept-Encoding":
		return true
	}
	return false
}

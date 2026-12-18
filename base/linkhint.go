package base

import (
	"fmt"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/core"
)

// LinkHint is where a link goes, as the hint shown while the pointer rests
// on it tells it, so a user can check a link's destination before following
// it: Link's, textview's links' and richeditor's link marks'. Head is the
// scheme, the host and the port, which a hint shows whole; Rest the path,
// query and fragment, whose middle is already cut to an ellipsis when long,
// and which alone gives way, cut in its middle, in a hint narrower than the
// line. Title is the link's title, when it has one, shown above them.
//
// An absolute URL shows as it parses, so what it hides shows: an
// international host in its ASCII form (punycode, so a letter of another
// script passing for a Latin one shows as what it is), the host after a
// user@, at most 16 characters of a user:password@ before it, and
// percent-escapes in place of characters that turn or hide text. A
// scheme-relative href shows the same without its scheme; a path of the
// app's, which names a file, shows its percent-escapes decoded; any other
// href, as it is written, with an empty Head.
type LinkHint struct {
	Title, Head, Rest string
}

// linkHintChars is the characters of a destination's line that Rest is cut
// to fit in after Head; a longer Head, a long host, is still shown whole.
const linkHintChars = 64

// linkHintRest is the fewest characters Rest keeps, its ellipsis aside.
const linkHintRest = 12

// linkHintUserinfo is the most characters of a user:password@ shown
// before the host: past them it is cut, its @ kept.
const linkHintUserinfo = 16

// LinkHintOf returns the hint of a link to href titled title, false when
// both are empty, as a link going nowhere shows none.
func LinkHintOf(href, title string) (LinkHint, bool) {
	title = strings.TrimSpace(title)
	href = strings.TrimSpace(href)
	if href == "" {
		return LinkHint{Title: title}, title != ""
	}
	head, rest := hintParts(href)
	return LinkHint{Title: title, Head: head, Rest: cutMiddle(rest, linkHintChars-utf8.RuneCountInString(head))}, true
}

// linkHintTooltip is the tooltip of a link to href titled title, the
// hint look draws, or nil without a look; it follows href and title as
// they change and shows nothing while both are empty.
func linkHintTooltip(look func(LinkHint) core.Node, href, title func() string) core.Node {
	if look == nil {
		return nil
	}
	return core.Dynamic(func(*core.Scope) core.Node {
		h, ok := LinkHintOf(href(), title())
		if !ok {
			return nil
		}
		return look(h)
	})
}

// hintParts returns href's head and rest, before any cut.
func hintParts(href string) (head, rest string) {
	if strings.HasPrefix(href, "//") {
		// As a page of a secure site would resolve it, with no scheme of
		// its own to show.
		if u, err := url.Parse("https:" + href); err == nil && u.Host != "" {
			head, rest = urlParts(u)
			return strings.TrimPrefix(head, "https:"), rest
		}
		return "", escapeHidden(href, hintASCII)
	}
	if !hasScheme(href) {
		// A path of the app's names a file, as its host resolves it.
		return "", fileHint(href)
	}
	u, err := url.Parse(href)
	if err != nil {
		return "", escapeHidden(href, hintASCII)
	}
	head, rest = urlParts(u)
	if u.Scheme == "file" || len(u.Scheme) == 1 {
		// A file: URL or a Windows path (C:/…) names a file.
		return head, fileHint(rest)
	}
	return head, rest
}

// specialSchemes are those whose empty path is "/", as URLs parse them.
var specialSchemes = map[string]bool{"http": true, "https": true, "ws": true, "wss": true, "ftp": true, "file": true}

// urlParts returns u's head, its scheme, user info (escaped already, and
// cut), host and port, and its rest.
func urlParts(u *url.URL) (head, rest string) {
	if u.Opaque != "" || u.Host == "" && u.User == nil && !specialSchemes[u.Scheme] {
		// No host: the scheme and its colon (mailto:).
		rest = u.Opaque
		if rest == "" {
			rest = u.EscapedPath()
		}
		if u.RawQuery != "" || u.ForceQuery {
			rest += "?" + u.RawQuery
		}
		if u.Fragment != "" {
			rest += "#" + u.EscapedFragment()
		}
		return u.Scheme + ":", escapeHidden(rest, hintURL)
	}
	var b strings.Builder
	b.WriteString(u.Scheme)
	b.WriteString("://")
	if u.User != nil {
		info := []rune(u.User.String())
		if len(info) > linkHintUserinfo {
			info = append(info[:linkHintUserinfo-1], '…')
		}
		b.WriteString(string(info))
		b.WriteByte('@')
	}
	host := asciiHost(u.Hostname())
	if port := u.Port(); port != "" {
		host += ":" + port
	}
	b.WriteString(escapeHidden(host, hintASCII))
	rest = u.EscapedPath()
	if rest == "" && specialSchemes[u.Scheme] {
		rest = "/"
	}
	if u.RawQuery != "" || u.ForceQuery {
		rest += "?" + u.RawQuery
	}
	if u.Fragment != "" {
		rest += "#" + u.EscapedFragment()
	}
	return b.String(), escapeHidden(rest, hintURL)
}

// asciiHost is host in lower case, each label that is not ASCII in its
// punycode form, an IPv6 address in its brackets.
func asciiHost(host string) string {
	if strings.Contains(host, ":") {
		return "[" + strings.ToLower(host) + "]"
	}
	labels := strings.Split(strings.ToLower(host), ".")
	for i, l := range labels {
		if encoded, ok := punycode(l); ok {
			labels[i] = "xn--" + encoded
		}
	}
	return strings.Join(labels, ".")
}

// punycode encodes label by RFC 3492, false when it is ASCII already.
func punycode(label string) (string, bool) {
	const (
		base, tMin, tMax, skew, damp = 36, 1, 26, 38, 700
		initialBias, initialN        = 72, 128
	)
	runes := []rune(label)
	var out []byte
	for _, r := range runes {
		if r < 0x80 {
			out = append(out, byte(r))
		}
	}
	basic := len(out)
	if basic == len(runes) {
		return "", false
	}
	if basic > 0 {
		out = append(out, '-')
	}
	digit := func(d int) byte {
		if d < 26 {
			return byte('a' + d)
		}
		return byte('0' + d - 26)
	}
	adapt := func(delta, points int, first bool) int {
		if first {
			delta /= damp
		} else {
			delta /= 2
		}
		delta += delta / points
		k := 0
		for delta > ((base-tMin)*tMax)/2 {
			delta /= base - tMin
			k += base
		}
		return k + (base-tMin+1)*delta/(delta+skew)
	}
	n, delta, bias, h := initialN, 0, initialBias, basic
	for h < len(runes) {
		m := int(unicode.MaxRune) + 1
		for _, r := range runes {
			if int(r) >= n && int(r) < m {
				m = int(r)
			}
		}
		delta += (m - n) * (h + 1)
		n = m
		for _, r := range runes {
			if int(r) < n {
				delta++
			}
			if int(r) != n {
				continue
			}
			q := delta
			for k := base; ; k += base {
				t := k - bias
				if t < tMin {
					t = tMin
				} else if t > tMax {
					t = tMax
				}
				if q < t {
					break
				}
				out = append(out, digit(t+(q-t)%(base-t)))
				q = (q - t) / (base - t)
			}
			out = append(out, digit(q))
			bias = adapt(delta, h+1, h == basic)
			delta = 0
			h++
		}
		delta++
		n++
	}
	return string(out), true
}

// fileHint is a file path's hint: its percent-escapes decoded, but those of
// /, \, ?, # and :, and what that reveals of hidden characters escaped
// again; a query or fragment after the path as written.
func fileHint(s string) string {
	end := strings.IndexAny(s, "?#")
	if end < 0 {
		end = len(s)
	}
	path, more := s[:end], s[end:]
	return escapeHidden(decodedPath(path), hintFile) + escapeHidden(more, hintURL)
}

// decodedPath is path with its percent-escapes decoded but for /, \, ?, #
// and :, or path as written when an escape is malformed or the bytes it
// decodes to are not UTF-8.
func decodedPath(path string) string {
	if !strings.Contains(path, "%") {
		return path
	}
	var b strings.Builder
	for i := 0; i < len(path); i++ {
		if path[i] != '%' {
			b.WriteByte(path[i])
			continue
		}
		if i+2 >= len(path) || !isHex(path[i+1]) || !isHex(path[i+2]) {
			return path
		}
		c := unhex(path[i+1])<<4 | unhex(path[i+2])
		if strings.IndexByte(`:/\?#`, c) >= 0 {
			b.WriteString(path[i : i+3])
		} else {
			b.WriteByte(c)
		}
		i += 2
	}
	if !utf8.ValidString(b.String()) {
		return path
	}
	return b.String()
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

func unhex(c byte) byte {
	switch {
	case c <= '9':
		return c - '0'
	case c <= 'F':
		return c - 'A' + 10
	}
	return c - 'a' + 10
}

// hasScheme reports whether href starts with a scheme, a name and a colon
// before any /, ? or #, as an absolute URL does.
func hasScheme(href string) bool {
	scheme, _, ok := strings.Cut(href, ":")
	if !ok || scheme == "" || !('a' <= scheme[0]|0x20 && scheme[0]|0x20 <= 'z') {
		return false
	}
	for i := 1; i < len(scheme); i++ {
		c := scheme[i]
		if !('a' <= c|0x20 && c|0x20 <= 'z' || '0' <= c && c <= '9' || c == '+' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

// hintText is how escapeHidden shows an href's characters.
type hintText uint8

const (
	// hintURL is as written, hidden characters escaped.
	hintURL hintText = iota
	// hintFile is a file's path decoded: its spaces show as spaces.
	hintFile
	// hintASCII is as hintURL, every character that is not ASCII escaped too.
	hintASCII
)

// escapeHidden is s with the characters a hint must not show as they are,
// controls, white space (a file path's spaces aside), bidi controls and
// invisible marks, and with hintASCII all that are not ASCII, as the
// percent-escapes of their UTF-8 bytes.
func escapeHidden(s string, how hintText) string {
	var b strings.Builder
	for _, c := range s {
		if !hiddenInHint(c, how) {
			b.WriteRune(c)
			continue
		}
		var buf [utf8.UTFMax]byte
		for _, x := range buf[:utf8.EncodeRune(buf[:], c)] {
			fmt.Fprintf(&b, "%%%02X", x)
		}
	}
	return b.String()
}

func hiddenInHint(c rune, how hintText) bool {
	switch {
	case unicode.IsControl(c), unicode.IsSpace(c) && !(how == hintFile && c == ' '):
		return true
	case how == hintASCII && c >= utf8.RuneSelf:
		return true
	}
	switch {
	case c == 0x061C, c == 0x115F, c == 0x1160, c == 0x180E, 0x200B <= c && c <= 0x200F,
		0x202A <= c && c <= 0x202E, 0x2060 <= c && c <= 0x206F, c == 0x3164,
		0xFE00 <= c && c <= 0xFE0F, c == 0xFEFF, c == 0xFFA0:
		return true
	}
	return false
}

// cutMiddle is rest in at most room characters, but at least linkHintRest
// besides the ellipsis: its middle cut to an ellipsis, its start and end
// kept.
func cutMiddle(rest string, room int) string {
	runes := []rune(rest)
	if len(runes) <= room {
		return rest
	}
	keep := max(room-1, linkHintRest)
	if keep >= len(runes) {
		return rest
	}
	back := keep / 2
	front := keep - back
	return string(runes[:front]) + "…" + string(runes[len(runes)-back:])
}

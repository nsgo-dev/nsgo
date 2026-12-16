package updater

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// plainText is release notes' Markdown as the text an alert shows, which renders no Markdown: a line for each heading, after a blank one unless it comes first, and paragraph, its wrapped lines joined, and for each list item, behind "• " or its number, indented by its depth; code blocks as they are; and inline, links' and images' text, code without its backticks, and neither emphasis' marks, HTML tags, link definitions nor rules. It is hand-written, rather than with regular expressions, which every app that links the updater would compile.
func plainText(markdown string) string {
	var out []string
	para := false // the last line out is a paragraph's, which a lazy line continues
	fence := ""
	for line := range strings.SplitSeq(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n") {
		line = strings.TrimRight(line, " \t")
		if fence != "" {
			if strings.HasPrefix(strings.TrimSpace(line), fence) {
				fence = ""
				continue
			}
			out = append(out, line)
			continue
		}
		text := strings.TrimLeft(line, " ")
		indent := len(line) - len(text)
		for strings.HasPrefix(text, ">") {
			text = strings.TrimLeft(text[1:], " ")
		}
		switch {
		case text == "":
			para = false
			continue
		case strings.HasPrefix(text, "```") || strings.HasPrefix(text, "~~~"):
			fence, para = text[:3], false
			continue
		case rule(text):
			// A rule, or a setext heading's underline, whose heading line is out already.
			para = false
			continue
		case strings.HasPrefix(text, "#"):
			level := len(text) - len(strings.TrimLeft(text, "#"))
			if rest := text[level:]; level <= 6 && (rest == "" || rest[0] == ' ') {
				heading := strings.TrimRight(strings.TrimSpace(rest), "#")
				if len(out) > 0 && out[len(out)-1] != "" {
					// A heading after text starts a section of its own.
					out = append(out, "")
				}
				out = append(out, inline(strings.TrimSpace(heading)))
				para = false
				continue
			}
		case strings.HasPrefix(text, "[") && linkDefinition(text):
			continue
		case strings.HasPrefix(text, "|"):
			if cells := tableRow(text); cells != "" {
				out = append(out, cells)
			}
			para = false
			continue
		}
		if marker, rest, ok := listItem(text); ok {
			out = append(out, strings.Repeat("  ", indent/2)+marker+inline(rest))
			para = true
			continue
		}
		if para && len(out) > 0 {
			out[len(out)-1] += " " + inline(text)
			continue
		}
		out = append(out, inline(text))
		para = true
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// rule reports whether line is a thematic break or a setext underline: three or more of one of -, * , _ or =, spaces between.
func rule(line string) bool {
	c, n := line[0], 0
	if !strings.ContainsRune("-*_=", rune(c)) {
		return false
	}
	for i := range len(line) {
		switch line[i] {
		case c:
			n++
		case ' ':
		default:
			return false
		}
	}
	return n >= 3 || c == '=' || (c == '-' && n >= 2)
}

// listItem splits a list item into the marker the text shows and its content.
func listItem(line string) (marker, rest string, ok bool) {
	if len(line) >= 2 && strings.ContainsRune("-*+", rune(line[0])) && line[1] == ' ' {
		rest = strings.TrimLeft(line[2:], " ")
		for _, box := range []string{"[ ] ", "[x] ", "[X] "} {
			rest = strings.TrimPrefix(rest, box)
		}
		return "• ", rest, true
	}
	digits := len(line) - len(strings.TrimLeft(line, "0123456789"))
	if digits > 0 && digits <= 9 && len(line) > digits+1 && (line[digits] == '.' || line[digits] == ')') && line[digits+1] == ' ' {
		return line[:digits] + ". ", strings.TrimLeft(line[digits+2:], " "), true
	}
	return "", "", false
}

// linkDefinition reports whether line defines a link reference, "[label]: URL".
func linkDefinition(line string) bool {
	end := strings.Index(line, "]:")
	return end > 1 && !strings.Contains(line[1:end], "]")
}

// tableRow is a table's row as its cells' text, two spaces apart; "" for its delimiter row.
func tableRow(line string) string {
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	var cells []string
	delimiter := true
	for cell := range strings.SplitSeq(line, "|") {
		cell = strings.TrimSpace(cell)
		if strings.Trim(cell, ":-") != "" || cell == "" {
			delimiter = false
		}
		cells = append(cells, inline(cell))
	}
	if delimiter {
		return ""
	}
	return strings.Join(cells, "  ")
}

// inline is a line of Markdown's text without its inline marks.
func inline(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s) && isPunct(s[i+1]):
			b.WriteByte(s[i+1])
			i += 2
			continue
		case c == '`':
			n := run(s, i, '`')
			if end := strings.Index(s[i+n:], strings.Repeat("`", n)); end >= 0 {
				code := s[i+n : i+n+end]
				if len(code) > 2 && code[0] == ' ' && code[len(code)-1] == ' ' {
					code = code[1 : len(code)-1]
				}
				b.WriteString(code)
				i += 2*n + end
				continue
			}
			b.WriteString(s[i : i+n])
			i += n
			continue
		case c == '!' && i+1 < len(s) && s[i+1] == '[':
			if text, n, ok := link(s[i+1:]); ok {
				b.WriteString(inline(text))
				i += 1 + n
				continue
			}
		case c == '[':
			if text, n, ok := link(s[i:]); ok {
				b.WriteString(inline(text))
				i += n
				continue
			}
		case c == '<':
			if end := strings.IndexByte(s[i:], '>'); end > 1 {
				tag := s[i+1 : i+end]
				switch {
				case strings.HasPrefix(tag, "http://") || strings.HasPrefix(tag, "https://") || strings.HasPrefix(tag, "mailto:"):
					b.WriteString(strings.TrimPrefix(tag, "mailto:"))
					i += end + 1
					continue
				case isLetter(tag[0]) || tag[0] == '/' || tag[0] == '!':
					// An HTML tag, which shows nothing as text.
					i += end + 1
					continue
				}
			}
		case c == '*' || c == '_' || c == '~':
			n := run(s, i, c)
			if inner, ok := emphasis(s, i, n); ok {
				b.WriteString(inline(inner))
				i += 2*n + len(inner)
				continue
			}
			b.WriteString(s[i : i+n])
			i += n
			continue
		}
		b.WriteByte(c)
		i++
	}
	return b.String()
}

// run counts the c at s[i:].
func run(s string, i int, c byte) int {
	n := 0
	for i+n < len(s) && s[i+n] == c {
		n++
	}
	return n
}

// link reads "[text](url)", "[text][label]" or "[text]" at the start of s, and how long it is.
func link(s string) (text string, n int, ok bool) {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '[':
			depth++
		case ']':
			depth--
			if depth > 0 {
				continue
			}
			text = s[1:i]
			rest := s[i+1:]
			switch {
			case strings.HasPrefix(rest, "("):
				if end := strings.IndexByte(rest, ')'); end >= 0 {
					return text, i + 1 + end + 1, true
				}
			case strings.HasPrefix(rest, "["):
				if end := strings.IndexByte(rest, ']'); end >= 0 {
					return text, i + 1 + end + 1, true
				}
			}
			return "", 0, false
		}
	}
	return "", 0, false
}

// emphasis reads the text between the n marks at s[i:] and the closing ones of as many: an opener followed by no space, a closer after none, and for _, neither inside a word. A single ~ is no mark.
func emphasis(s string, i, n int) (string, bool) {
	c := s[i]
	if c == '~' && n != 2 || i+n >= len(s) || s[i+n] == ' ' || c == '_' && i > 0 && isWord(lastRune(s[:i])) {
		return "", false
	}
	marks := strings.Repeat(string(c), n)
	for from := i + n; from < len(s); {
		end := strings.Index(s[from:], marks)
		if end < 0 {
			return "", false
		}
		at := from + end
		if run(s, at, c) == n && s[at-1] != ' ' && at > i+n && !(c == '_' && at+n < len(s) && isWord(firstRune(s[at+n:]))) {
			return s[i+n : at], true
		}
		from = at + run(s, at, c)
	}
	return "", false
}

func isPunct(c byte) bool {
	return c < 0x80 && unicode.IsPunct(rune(c)) || strings.IndexByte("$+<=>^`|~", c) >= 0
}
func isLetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }
func isWord(r rune) bool   { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func lastRune(s string) rune  { r, _ := utf8.DecodeLastRuneInString(s); return r }
func firstRune(s string) rune { r, _ := utf8.DecodeRuneInString(s); return r }

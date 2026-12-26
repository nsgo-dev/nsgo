// Package mdlist continues Markdown lists as a text field's user breaks lines, for core's native fields and base's token editor alike.
package mdlist

import (
	"strconv"
	"strings"
)

// maxDigits is how long a list number may be, as CommonMark has it.
const maxDigits = 9

// Break is what a line break typed over text[start:end], a caret when both are equal, does where text's line is an item of a Markdown list: insert replaces text[from:to], and the caret goes after it. In an item with words it breaks the line and starts the next item, a task as an open one, and in an item without any it takes the item's marker away, which ends the list. ok is false in a line that is no item, where the break is a plain one.
func Break(text string, start, end int) (from, to int, insert string, ok bool) {
	line := strings.LastIndexByte(text[:start], '\n') + 1
	marker, words := item(text[line:start])
	if marker == "" {
		return 0, 0, "", false
	}
	rest := len(text)
	if i := strings.IndexByte(text[end:], '\n'); i >= 0 {
		rest = end + i
	}
	if start == end && blank(words) && blank(text[end:rest]) {
		return line, rest, "", true
	}
	return start, end, "\n" + marker, true
}

// item splits the start of a line into the marker of the item after it, "" when the line is no item, and the words of its own.
func item(line string) (next, words string) {
	i := spaces(line, 0)
	indent := line[:i]
	var sign string
	switch digits := digitsAt(line, i); {
	case digits > 0 && digits <= maxDigits && i+digits < len(line) && (line[i+digits] == '.' || line[i+digits] == ')'):
		n, _ := strconv.Atoi(line[i : i+digits])
		sign = strconv.Itoa(n+1) + line[i+digits:i+digits+1]
		i += digits + 1
	case i < len(line) && strings.IndexByte("-*+", line[i]) >= 0:
		sign = line[i : i+1]
		i++
	default:
		return "", ""
	}
	after := spaces(line, i)
	if after == i {
		return "", ""
	}
	next = indent + sign + line[i:after]
	if box := line[after:]; len(box) > 3 && box[0] == '[' && box[2] == ']' && strings.IndexByte(" xX", box[1]) >= 0 {
		if end := spaces(box, 3); end > 3 {
			return next + "[ ]" + box[3:end], box[end:]
		}
	}
	return next, line[after:]
}

// spaces is where the spaces and tabs of s from i on end.
func spaces(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return i
}

func digitsAt(s string, i int) int {
	n := 0
	for i+n < len(s) && s[i+n] >= '0' && s[i+n] <= '9' {
		n++
	}
	return n
}

func blank(s string) bool { return spaces(s, 0) == len(s) }

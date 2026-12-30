package diff

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// FileStatus is what a patch did to a file.
type FileStatus uint8

const (
	FileModified FileStatus = iota
	FileAdded
	FileDeleted
	FileRenamed
	FileCopied
)

// filePatch is a file of a patch: its paths, status and hunks.
type filePatch struct {
	oldPath, path string
	status        FileStatus
	binary        bool
	hunks         []patchHunk
}

// patchHunk is a hunk of a patch: where its lines start on each side, its
// header (the text after the second @@) and its lines, each with its
// first character (' ', '-' or '+').
type patchHunk struct {
	oldStart, newStart int
	header             string
	lines              []string
	// noEOL holds the 1-based index in lines of the old (0) and new (1)
	// sides' line that lacks a trailing line break (0 means none).
	noEOL [2]int
}

// parsePatch reads the files of a unified diff: git diff's and git
// format-patch's (renames, copies, new, deleted and binary files; text
// before the first file skipped) and diff -u's.
func parsePatch(text string) ([]filePatch, error) {
	var files []filePatch
	var f *filePatch
	var h *patchHunk
	oldLeft, newLeft := 0, 0
	newFile := func() {
		files = append(files, filePatch{})
		f, h = &files[len(files)-1], nil
	}
	strip := func(p string) string {
		// A tab separates the timestamp. Spaces on either end belong to the path.
		if strings.HasPrefix(p, `"`) {
			if unquoted, rest, ok := cutGitQuoted(p); ok && (rest == "" || strings.HasPrefix(rest, "\t")) {
				return stripGitPath(unquoted)
			}
		}
		if i := strings.IndexByte(p, '\t'); i >= 0 {
			p = p[:i]
		}
		return stripGitPath(p)
	}
	unquote := func(p string) string {
		if strings.HasPrefix(p, `"`) {
			if unquoted, rest, ok := cutGitQuoted(p); ok && rest == "" {
				return unquoted
			}
		}
		return p
	}
	rest := text
	for n, more := 0, true; more; n++ {
		var line string
		if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
			line = rest[:nl]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			rest = rest[nl+1:]
		} else {
			line = rest
			more = false
		}
		if h != nil && (oldLeft > 0 || newLeft > 0) {
			switch {
			case len(line) > 0 && line[0] == ' ':
				oldLeft--
				newLeft--
				h.lines = append(h.lines, line)
				continue
			case line == "":
				oldLeft--
				newLeft--
				h.lines = append(h.lines, " ")
				continue
			case line[0] == '-':
				oldLeft--
				h.lines = append(h.lines, line)
				continue
			case line[0] == '+':
				newLeft--
				h.lines = append(h.lines, line)
				continue
			}
		}
		switch {
		case strings.HasPrefix(line, `\ `):
			if h != nil && len(h.lines) > 0 {
				idx := len(h.lines)
				switch h.lines[idx-1][0] {
				case '-':
					h.noEOL[0] = idx
				case '+':
					h.noEOL[1] = idx
				default:
					h.noEOL = [2]int{idx, idx}
				}
			}
		case strings.HasPrefix(line, "diff --git "):
			newFile()
			if old, path, ok := splitGitHeader(strings.TrimPrefix(line, "diff --git ")); ok {
				f.oldPath, f.path = stripGitPath(old), stripGitPath(path)
			}
		case strings.HasPrefix(line, "--- "):
			if f == nil || len(f.hunks) > 0 {
				newFile()
			}
			if p := strip(line[4:]); p != "" {
				f.oldPath = p
			} else {
				f.status = FileAdded
			}
		case strings.HasPrefix(line, "+++ "):
			if f == nil {
				newFile()
			}
			if p := strip(line[4:]); p != "" {
				f.path = p
			} else {
				f.status, f.path = FileDeleted, f.oldPath
			}
		case f != nil && strings.HasPrefix(line, "new file mode"):
			f.status = FileAdded
		case f != nil && strings.HasPrefix(line, "deleted file mode"):
			f.status = FileDeleted
		case f != nil && strings.HasPrefix(line, "rename from "):
			f.status, f.oldPath = FileRenamed, unquote(line[len("rename from "):])
		case f != nil && strings.HasPrefix(line, "rename to "):
			f.path = unquote(line[len("rename to "):])
		case f != nil && strings.HasPrefix(line, "copy from "):
			f.status, f.oldPath = FileCopied, unquote(line[len("copy from "):])
		case f != nil && strings.HasPrefix(line, "copy to "):
			f.path = unquote(line[len("copy to "):])
		case f != nil && (strings.HasPrefix(line, "Binary files") || strings.HasPrefix(line, "GIT binary patch")):
			f.binary = true
		case strings.HasPrefix(line, "@@ "):
			if f == nil {
				return nil, fmt.Errorf("line %d: a hunk before any file", n+1)
			}
			rangeText, after, ok := strings.Cut(line[3:], " @@")
			if !ok {
				return nil, fmt.Errorf("line %d: a hunk header without its closing @@", n+1)
			}
			r0, r1, ok := splitTwoFields(rangeText)
			if !ok {
				return nil, fmt.Errorf("line %d: a hunk header needs two ranges", n+1)
			}
			os, oc, err1 := hunkRange(r0, '-')
			ns, nc, err2 := hunkRange(r1, '+')
			if err1 != nil || err2 != nil {
				return nil, fmt.Errorf("line %d: a malformed hunk range", n+1)
			}
			// The text after the second @@, a function's name; the ranges
			// without one.
			header := strings.TrimSpace(after)
			if header == "" {
				header = "@@ " + rangeText + " @@"
			}
			linesCap := min(max(oc, nc, 0), 1024)
			var hunkLines []string
			if linesCap > 0 {
				hunkLines = make([]string, 0, linesCap)
			}
			f.hunks = append(f.hunks, patchHunk{
				oldStart: os,
				newStart: ns,
				header:   header,
				lines:    hunkLines,
			})
			h = &f.hunks[len(f.hunks)-1]
			oldLeft, newLeft = oc, nc
		}
	}
	for i := range files {
		if files[i].path == "" {
			files[i].path = files[i].oldPath
		}
		if files[i].oldPath == "" && files[i].status != FileAdded {
			files[i].oldPath = files[i].path
		}
	}
	return files, nil
}

// stripGitPath is strip for a path of a diff --git header, which has no
// timestamp and may hold a tab.
func stripGitPath(p string) string {
	if p == "/dev/null" {
		return ""
	}
	if strings.HasPrefix(p, "a/") || strings.HasPrefix(p, "b/") {
		return p[2:]
	}
	return p
}

// splitGitHeader splits a diff --git header into its old and new paths: a
// path git wrote C-quoted is unquoted, else the old path runs to the " b/"
// before the new one.
func splitGitHeader(rest string) (old, path string, ok bool) {
	if strings.HasPrefix(rest, `"`) {
		if old, rest, ok = cutGitQuoted(rest); !ok {
			return "", "", false
		}
		if rest, ok = strings.CutPrefix(rest, " "); !ok {
			return "", "", false
		}
		if strings.HasPrefix(rest, `"`) {
			path, rest, ok = cutGitQuoted(rest)
			return old, path, ok && rest == ""
		}
		return old, rest, rest != ""
	}
	if i := strings.Index(rest, ` "`); i >= 0 {
		if path, tail, ok := cutGitQuoted(rest[i+1:]); ok && tail == "" {
			return rest[:i], path, true
		}
	}
	if len(rest)%2 == 1 {
		mid := len(rest) / 2
		if rest[mid] == ' ' && strings.HasPrefix(rest, "a/") && strings.HasPrefix(rest[mid+1:], "b/") && rest[2:mid] == rest[mid+3:] {
			return rest[:mid], rest[mid+1:], true
		}
	}
	if i := strings.Index(rest, " b/"); i >= 0 {
		return rest[:i], rest[i+1:], true
	}
	if old, path, ok = strings.Cut(rest, " "); ok && old != "" && path != "" {
		return old, path, true
	}
	return "", "", false
}

// cutGitQuoted reads one C-quoted path from s, the escapes git writes for
// a path's bytes, and returns what follows its closing quote.
func cutGitQuoted(s string) (value, rest string, ok bool) {
	if !strings.HasPrefix(s, `"`) {
		return "", "", false
	}
	var b strings.Builder
	for i := 1; i < len(s); {
		c := s[i]
		switch {
		case c == '"':
			return b.String(), s[i+1:], true
		case c != '\\':
			b.WriteByte(c)
			i++
			continue
		}
		i++
		if i == len(s) {
			return "", "", false
		}
		switch e := s[i]; e {
		case 'a':
			b.WriteByte('\a')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'v':
			b.WriteByte('\v')
		case '\\', '"':
			b.WriteByte(e)
		default:
			if e < '0' || e > '7' {
				b.WriteByte('\\')
				b.WriteByte(e)
				i++
				continue
			}
			v := 0
			for n := 0; n < 3 && i < len(s) && s[i] >= '0' && s[i] <= '7'; n++ {
				v = v*8 + int(s[i]-'0')
				i++
			}
			b.WriteByte(byte(v))
			continue
		}
		i++
	}
	return "", "", false
}

// splitTwoFields splits s into exactly two whitespace-separated fields without
// allocating on ASCII inputs, falling back to strings.Fields for non-ASCII.
func splitTwoFields(s string) (a, b string, ok bool) {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			fields := strings.Fields(s)
			if len(fields) != 2 {
				return "", "", false
			}
			return fields[0], fields[1], true
		}
	}
	i, n := 0, len(s)
	for i < n && isASCIISpaceByte(s[i]) {
		i++
	}
	aStart := i
	for i < n && !isASCIISpaceByte(s[i]) {
		i++
	}
	aEnd := i
	if aStart == aEnd {
		return "", "", false
	}
	for i < n && isASCIISpaceByte(s[i]) {
		i++
	}
	bStart := i
	for i < n && !isASCIISpaceByte(s[i]) {
		i++
	}
	bEnd := i
	if bStart == bEnd {
		return "", "", false
	}
	for i < n && isASCIISpaceByte(s[i]) {
		i++
	}
	if i != n {
		return "", "", false
	}
	return s[aStart:aEnd], s[bStart:bEnd], true
}

// hunkRange reads "-start,count" or "+start".
func hunkRange(s string, sign byte) (int, int, error) {
	if s == "" || s[0] != sign {
		return 0, 0, fmt.Errorf("no %c", sign)
	}
	start, count, ok := strings.Cut(s[1:], ",")
	a, err := strconv.Atoi(start)
	if err != nil {
		return 0, 0, err
	}
	c := 1
	if ok {
		if c, err = strconv.Atoi(count); err != nil {
			return 0, 0, err
		}
	}
	return a, c, nil
}

// texts is what a view shows of a patched file: its hunks' lines on each
// side, and each line's number in the file.
func (f filePatch) texts() (old, new string, oldNums, newNums []int) {
	oldBytes, newBytes, oldCount, newCount := 0, 0, 0, 0
	for _, h := range f.hunks {
		for _, l := range h.lines {
			n := len(l) // len(l[1:]) + 1 for '\n'
			switch l[0] {
			case '-':
				oldBytes += n
				oldCount++
			case '+':
				newBytes += n
				newCount++
			default:
				oldBytes += n
				newBytes += n
				oldCount++
				newCount++
			}
		}
	}
	var o, n strings.Builder
	if oldBytes > 0 {
		o.Grow(oldBytes)
	}
	if newBytes > 0 {
		n.Grow(newBytes)
	}
	if oldCount > 0 {
		oldNums = make([]int, 0, oldCount)
	}
	if newCount > 0 {
		newNums = make([]int, 0, newCount)
	}
	for _, h := range f.hunks {
		oi, ni := h.oldStart, h.newStart
		for k, l := range h.lines {
			text := l[1:]
			lineIdx := k + 1
			switch l[0] {
			case '-':
				o.WriteString(text)
				if lineIdx != h.noEOL[0] {
					o.WriteByte('\n')
				}
				oldNums = append(oldNums, oi)
				oi++
			case '+':
				n.WriteString(text)
				if lineIdx != h.noEOL[1] {
					n.WriteByte('\n')
				}
				newNums = append(newNums, ni)
				ni++
			default:
				o.WriteString(text)
				if lineIdx != h.noEOL[0] {
					o.WriteByte('\n')
				}
				n.WriteString(text)
				if lineIdx != h.noEOL[1] {
					n.WriteByte('\n')
				}
				oldNums, newNums = append(oldNums, oi), append(newNums, ni)
				oi, ni = oi+1, ni+1
			}
		}
	}
	return o.String(), n.String(), oldNums, newNums
}

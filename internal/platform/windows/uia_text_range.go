//go:build windows

package windows

import (
	"cmp"
	"regexp"
	"strings"
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

func (r *uiaTextRange) sameOwner(other *uiaTextRange) bool {
	uiaElementsMu.Lock()
	defer uiaElementsMu.Unlock()
	return uiaTextRanges[other] != 0 && r.el == other.el
}

func (r *uiaTextRange) text() (string, bool) {
	in := r.el.textField()
	if in == nil {
		return "", false
	}
	t := in.uiaDocument().Text
	n := driver.UTF16Len(t)
	r.span.Start = min(max(r.span.Start, 0), n)
	r.span.End = min(max(r.span.End, r.span.Start), n)
	return t, true
}

func uiaTextClone(r *uiaTextRange, out **uiaTextRange) uintptr {
	if _, ok := r.text(); !ok {
		return uiaElementGone
	}
	*out = newTextRange(r.el, r.span)
	return sOK
}

func uiaTextCompare(r, other *uiaTextRange, out *int32) uintptr {
	*out = 0
	if r.sameOwner(other) && r.span == other.span {
		*out = 1
	}
	return sOK
}

func (r *uiaTextRange) endpoint(end uintptr) int {
	if end == 0 {
		return r.span.Start
	}
	return r.span.End
}

func (r *uiaTextRange) setEndpoint(end uintptr, at int) {
	if end == 0 {
		r.span.Start = at
		r.span.End = max(at, r.span.End)
	} else {
		r.span.End = at
		r.span.Start = min(at, r.span.Start)
	}
}

func uiaTextCompareEndpoints(r *uiaTextRange, end uintptr, other *uiaTextRange, otherEnd uintptr, out *int32) uintptr {
	if !r.sameOwner(other) || end > 1 || otherEnd > 1 {
		return uiaBadArgument
	}
	*out = int32(cmp.Compare(r.endpoint(end), other.endpoint(otherEnd)))
	return sOK
}

func uiaTextSetEndpoint(r *uiaTextRange, end uintptr, other *uiaTextRange, otherEnd uintptr) uintptr {
	if !r.sameOwner(other) || end > 1 || otherEnd > 1 {
		return uiaBadArgument
	}
	r.setEndpoint(end, other.endpoint(otherEnd))
	return sOK
}

func uiaTextRead(r *uiaTextRange, limit int32, out *uintptr) uintptr {
	text, ok := r.text()
	if !ok {
		return uiaElementGone
	}
	if limit < -1 {
		return uiaBadArgument
	}
	text = text[driver.UTF16Offset(text, r.span.Start):driver.UTF16Offset(text, r.span.End)]
	if limit == 0 {
		text = ""
	} else if limit > 0 {
		text = driver.ClipUTF16(text, int(limit))
	}
	b := ffi.SysAllocString(wide(text))
	*out = b
	return sOK
}

func uiaTextFind(r *uiaTextRange, query *uint16, back, fold int32, out **uiaTextRange) uintptr {
	*out = nil
	text, ok := r.text()
	if !ok {
		return uiaElementGone
	}
	if query == nil {
		return uiaBadArgument
	}
	needle := syscall.UTF16ToString(unsafe.Slice(query, wcslen(query)))
	if needle == "" {
		return uiaBadArgument
	}
	part := text[driver.UTF16Offset(text, r.span.Start):driver.UTF16Offset(text, r.span.End)]
	pattern := regexp.QuoteMeta(needle)
	if fold != 0 {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return uiaBadArgument
	}
	m := re.FindStringIndex(part)
	if m == nil {
		return sOK
	}
	if back != 0 {
		matches := re.FindAllStringIndex(part, -1)
		m = matches[len(matches)-1]
	}
	*out = newTextRange(r.el, driver.TextRange{Start: r.span.Start + driver.UTF16Units(part, m[0]), End: r.span.Start + driver.UTF16Units(part, m[1])})
	return sOK
}

// UIA counts UTF-16 units. The field's cluster and word movement use byte offsets. Lines and paragraphs use explicit breaks, and larger unsupported units expand to the document.
func uiaStep(text string, at int, unit uintptr, forward bool) int {
	switch unit {
	case 0:
		if forward {
			return nextCluster(text, at)
		}
		return prevCluster(text, at)
	case 2:
		if forward {
			return wordRight(text, at)
		}
		return wordLeft(text, at)
	case 3, 4:
		if forward {
			if i := strings.IndexByte(text[at:], '\n'); i >= 0 {
				return at + i + 1
			}
		} else if at > 0 {
			return strings.LastIndexByte(text[:at-1], '\n') + 1
		}
	}
	if forward {
		return len(text)
	}
	return 0
}

func uiaUnit(text string, at int, unit uintptr) (int, int) {
	if text == "" {
		return 0, 0
	}
	if at == len(text) {
		at = prevCluster(text, at)
	}
	switch unit {
	case 0:
		return at, nextCluster(text, at)
	case 2:
		start, end := wordAt(text, at)
		if start == end {
			return at, nextCluster(text, at)
		}
		return start, end
	case 3, 4:
		return strings.LastIndexByte(text[:at], '\n') + 1, uiaStep(text, at, unit, true)
	}
	return 0, len(text)
}

func uiaTextExpand(r *uiaTextRange, unit uintptr) uintptr {
	text, ok := r.text()
	if !ok {
		return uiaElementGone
	}
	a, b := uiaUnit(text, driver.UTF16Offset(text, r.span.Start), unit)
	r.span = driver.TextRange{Start: driver.UTF16Units(text, a), End: driver.UTF16Units(text, b)}
	return sOK
}

func advanceUIA(text string, at int, unit uintptr, count int32, whole bool) (int, int32) {
	var moved int32
	for moved != count {
		next := uiaStep(text, at, unit, count > 0)
		if next == at || whole && next == len(text) {
			break
		}
		at = next
		if count > 0 {
			moved++
		} else {
			moved--
		}
	}
	return at, moved
}

func uiaTextMove(r *uiaTextRange, unit uintptr, count int32, out *int32) uintptr {
	text, ok := r.text()
	if !ok {
		return uiaElementGone
	}
	whole := r.span.Start != r.span.End
	at := driver.UTF16Offset(text, r.span.Start)
	if whole {
		at, _ = uiaUnit(text, at, unit)
	}
	at, *out = advanceUIA(text, at, unit, count, whole)
	end := at
	if whole {
		at, end = uiaUnit(text, at, unit)
	}
	r.span = driver.TextRange{Start: driver.UTF16Units(text, at), End: driver.UTF16Units(text, end)}
	return sOK
}

func uiaTextMoveEndpoint(r *uiaTextRange, end, unit uintptr, count int32, out *int32) uintptr {
	if end > 1 {
		return uiaBadArgument
	}
	text, ok := r.text()
	if !ok {
		return uiaElementGone
	}
	at := driver.UTF16Offset(text, r.endpoint(end))
	at, *out = advanceUIA(text, at, unit, count, false)
	r.setEndpoint(end, driver.UTF16Units(text, at))
	return sOK
}

package harmonyos

import (
	"encoding/json"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// ArkUI exposes no ArkTS accessibility delegate to override a TextInput's text
// or selection separately from its value, so a custom editor's field
// (ViewProps.Document) mounts as a TextArea holding the document text and
// selection while the backend maps user edits and selection updates back to
// the sink value through AccessibilityDocument.Value, and sends Runs so the
// ArkTS host resolves per-range bounds against the rendered Text layouts.

// fieldDoc tracks a field currently displaying a custom editor's
// AccessibilityDocument.
type fieldDoc struct {
	// latest is the document the app last reported, shown once it matches the
	// field's known value (current).
	latest *driver.AccessibilityDocument
	// shown is the document text the host field holds, and span is the UTF-16
	// range of shown that the sink's value stands for as edits move it.
	shown    string
	span     driver.TextRange
	hasShown bool
}

// current reports whether latest matches the field's known sink value: either
// known is empty (replacing span) or span is as many UTF-16 units as known.
// A document that arrives before its matching ItemInputValue waits for it.
func (f *fieldDoc) current(known string) bool {
	d := f.latest
	return d != nil && (known == "" || d.Value.End-d.Value.Start == driver.UTF16Len(known))
}

// show records that the host field now holds latest's text and value span.
func (f *fieldDoc) show() {
	f.shown = f.latest.Text
	f.span = f.latest.Value
	f.hasShown = true
}

// oneForOne reports whether known maps one-for-one onto span's UTF-16 units.
func (f *fieldDoc) oneForOne(known string) bool {
	return f.span.End-f.span.Start == driver.UTF16Len(known)
}

// edited maps the host field's text now, after a user edit, back to the sink
// value. An edit outside what the value stands for returns false so the caller
// can restore the host field.
func (f *fieldDoc) edited(known, now string) (string, bool) {
	old, text := utf16.Encode([]rune(f.shown)), utf16.Encode([]rune(now))
	p := 0
	for p < len(old) && p < len(text) && p < f.span.End && old[p] == text[p] {
		p++
	}
	if p > 0 && utf16.IsSurrogate(rune(old[p-1])) && old[p-1] < 0xdc00 {
		p--
	}
	q := 0
	for q < len(old)-p && q < len(text)-p && q < len(old)-f.span.Start && old[len(old)-1-q] == text[len(text)-1-q] {
		q++
	}
	if q > 0 && old[len(old)-q] >= 0xdc00 && old[len(old)-q] < 0xe000 {
		q--
	}
	a, b, insert := p, len(old)-q, text[p:len(text)-q]
	if a < f.span.Start || b > f.span.End {
		return "", false
	}
	var value []uint16
	if f.oneForOne(known) {
		k := utf16.Encode([]rune(known))
		value = append(append(append(value, k[:a-f.span.Start]...), insert...), k[b-f.span.Start:]...)
	} else {
		if a != f.span.Start || b != f.span.End {
			return "", false
		}
		value = insert
	}
	f.shown = now
	f.span.End += len(insert) - (b - a)
	return string(utf16.Decode(value)), true
}

// replaceValue returns shown with span replaced by nextKnown, used by the
// HarmonyOS test host when simulating keyboard typing on a document field.
func (f *fieldDoc) replaceValue(nextKnown string) string {
	u := utf16.Encode([]rune(f.shown))
	start := min(max(f.span.Start, 0), len(u))
	end := min(max(f.span.End, start), len(u))
	ins := utf16.Encode([]rune(nextKnown))
	out := make([]uint16, 0, start+len(ins)+len(u)-end)
	out = append(out, u[:start]...)
	out = append(out, ins...)
	out = append(out, u[end:]...)
	return string(utf16.Decode(out))
}

// toValue maps a UTF-16 selection range in the host document field back to the
// sink value's range, returning false when it lies outside span.
func (f *fieldDoc) toValue(r driver.TextRange, known string) (driver.TextRange, bool) {
	if r.Start > r.End {
		r.Start, r.End = r.End, r.Start
	}
	if r.Start < f.span.Start || r.End > f.span.End {
		return driver.TextRange{}, false
	}
	if !f.oneForOne(known) {
		return driver.TextRange{}, true
	}
	return driver.TextRange{Start: r.Start - f.span.Start, End: r.End - f.span.Start}, true
}

// toField maps a UTF-16 selection range in the sink value to the host document
// field's coordinates.
func (f *fieldDoc) toField(r driver.TextRange, known string) driver.TextRange {
	if r.Start > r.End {
		r.Start, r.End = r.End, r.Start
	}
	if !f.oneForOne(known) {
		return f.span
	}
	return driver.TextRange{Start: f.span.Start + r.Start, End: f.span.Start + r.End}
}

type harmonyDocOp struct {
	Text  string `json:"t"`
	Start int    `json:"s"`
	End   int    `json:"e"`
	Runs  []int  `json:"r,omitempty"`
}

// encodeDocumentOp serializes d for the ArkTS host's "doc" op: text, clamped
// UTF-16 selection [s, e], and runs flattened as [start, end, view, from, to]
// five ints each matching driver.AccessibilityRun.
func encodeDocumentOp(d *driver.AccessibilityDocument) string {
	if d == nil {
		return ""
	}
	n := driver.UTF16Len(d.Text)
	start, end := d.Selection.Start, d.Selection.End
	if start > end {
		start, end = end, start
	}
	start = min(max(start, 0), n)
	end = min(max(end, start), n)
	var runs []int
	if len(d.Runs) > 0 {
		runs = make([]int, 0, len(d.Runs)*5)
		for _, r := range d.Runs {
			runs = append(runs, r.Start, r.End, int(r.View), r.From, r.To)
		}
	}
	data, _ := json.Marshal(harmonyDocOp{
		Text:  d.Text,
		Start: start,
		End:   end,
		Runs:  runs,
	})
	return string(data)
}

// encodeDocumentShown encodes f's currently shown document text with sel mapped
// into document coordinates, used to revert an out-of-span edit on the host.
func encodeDocumentShown(f *fieldDoc, sel driver.TextRange, known string) string {
	if f == nil || !f.hasShown {
		return ""
	}
	var runs []driver.AccessibilityRun
	if f.latest != nil {
		runs = f.latest.Runs
	}
	return encodeDocumentOp(&driver.AccessibilityDocument{
		Text:      f.shown,
		Selection: f.toField(sel, known),
		Runs:      runs,
	})
}

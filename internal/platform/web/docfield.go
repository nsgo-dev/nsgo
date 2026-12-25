package web

import (
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A browser's screen reader reads the focused element's own text and
// selection, so a custom editor's field (ViewProps.Document) shows the
// document there in place of its value, and the backend maps what the user
// and input methods do in it back to the value: the value stands for the
// document's units Value, one for one when as long, and else replaces them,
// as an empty value replaces a selection.

// fieldDoc is what a field showing a document tracks.
type fieldDoc struct {
	// latest is the document the app last reported, shown once it is
	// current (show).
	latest *driver.AccessibilityDocument
	// shown is the text the element holds, and span what of it the value
	// stands for, as edits since the document was shown moved it.
	shown string
	span  driver.TextRange
}

// current reports whether the latest document follows the field's value,
// known: the value it reports stands for as many units, or is empty. A
// document that comes before the value it goes with waits for it.
func (f *fieldDoc) current(known string) bool {
	d := f.latest
	return d != nil && (known == "" || d.Value.End-d.Value.Start == driver.UTF16Len(known))
}

// show records that the element shows the latest document.
func (f *fieldDoc) show() {
	f.shown, f.span = f.latest.Text, f.latest.Value
}

// oneForOne reports whether the value, known, is the span's units one for one.
func (f *fieldDoc) oneForOne(known string) bool {
	return f.span.End-f.span.Start == driver.UTF16Len(known)
}

// edited maps the element's text now, after an edit, to the value: known
// with the edit made in it. An edit outside what the value stands for is
// not the value's, and gives false.
func (f *fieldDoc) edited(known, now string) (string, bool) {
	old, text := utf16.Encode([]rune(f.shown)), utf16.Encode([]rune(now))
	// The edit is the part between the texts' common start and end, kept
	// within the span where a typed character repeats the next one.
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

// toValue maps a selection in the element to the value's, false when it is
// outside what the value stands for.
func (f *fieldDoc) toValue(r driver.TextRange, known string) (driver.TextRange, bool) {
	if r.Start < f.span.Start || r.End > f.span.End {
		return driver.TextRange{}, false
	}
	if !f.oneForOne(known) {
		return driver.TextRange{}, true
	}
	return driver.TextRange{Start: r.Start - f.span.Start, End: r.End - f.span.Start}, true
}

// toField maps a selection in the value to the element's.
func (f *fieldDoc) toField(r driver.TextRange, known string) driver.TextRange {
	if !f.oneForOne(known) {
		return f.span
	}
	return driver.TextRange{Start: f.span.Start + r.Start, End: f.span.Start + r.End}
}

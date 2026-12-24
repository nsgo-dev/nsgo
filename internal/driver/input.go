package driver

import (
	"slices"
	"strings"
	"unicode/utf16"
)

// TextRange is a selection in a text field, in UTF-16 units as the
// platforms' text APIs count; Start equals End for a caret.
type TextRange struct {
	Start, End int
}

// AccessibilityDocument lets a custom editor use a native input for typing while reporting its displayed document to assistive technology. Selection is in UTF-16 units of Text. Value is the part of Text the field's own value stands for, one for one when as long and else replaced by it. Runs say which views show Text, in its order, so backends measure any range where it is drawn.
type AccessibilityDocument struct {
	Text      string
	Selection TextRange
	Value     TextRange
	Runs      []AccessibilityRun
}

// AccessibilityRun is a part of a document, Text's UTF-16 units Start to End, shown by View. When View is a text, the run is its UTF-16 units From to To, one for one when both are as long, else the whole of them; any other view shows the run as a whole.
type AccessibilityRun struct {
	Start, End int
	View       NodeID
	From, To   int
}

// Equal reports whether d and o report the same document.
func (d *AccessibilityDocument) Equal(o *AccessibilityDocument) bool {
	if d == nil || o == nil {
		return d == o
	}
	return d.Text == o.Text && d.Selection == o.Selection && d.Value == o.Value && slices.Equal(d.Runs, o.Runs)
}

// AccessibilityPiece is where a part of a document's range shows: units From to To of View's text, a caret when they are equal, or the whole view when it is no text.
type AccessibilityPiece struct {
	View     NodeID
	From, To int
}

// Pieces returns where the document's range r shows, in order. An empty r gives the caret's one piece, in the run after it when it stands between two. A range shown by no run, such as a line break between blocks, gives none.
func (d *AccessibilityDocument) Pieces(r TextRange) []AccessibilityPiece {
	if r.Start > r.End {
		r.Start, r.End = r.End, r.Start
	}
	at := func(run AccessibilityRun, offset int) int {
		if run.End-run.Start == run.To-run.From {
			return run.From + offset - run.Start
		}
		if offset > run.Start {
			return run.To
		}
		return run.From
	}
	if r.Start == r.End {
		found := -1
		for i, run := range d.Runs {
			if run.Start <= r.Start && r.Start < run.End {
				found = i
				break
			}
			if run.Start <= r.Start && r.Start == run.End {
				found = i
			}
		}
		if found < 0 {
			return nil
		}
		run := d.Runs[found]
		o := at(run, r.Start)
		return []AccessibilityPiece{{View: run.View, From: o, To: o}}
	}
	var out []AccessibilityPiece
	for _, run := range d.Runs {
		if run.Start >= r.End || run.End <= r.Start {
			continue
		}
		from, to := run.From, run.To
		if run.End-run.Start == run.To-run.From {
			from, to = at(run, max(r.Start, run.Start)), at(run, min(r.End, run.End))
		}
		if n := len(out); n > 0 && out[n-1].View == run.View && out[n-1].To == from {
			out[n-1].To = to
			continue
		}
		out = append(out, AccessibilityPiece{View: run.View, From: from, To: to})
	}
	return out
}

// CompositionClause is a part of an input method's composition that the
// input method styles on its own, as Windows' TSF display attributes say:
// the dotted line under what is still being typed, the bold one under the
// clause it converts.
type CompositionClause struct {
	// Range is the clause's part of the composition's text, in UTF-16
	// units.
	Range TextRange
	// Underline is the line the input method draws under the clause.
	Underline CompositionUnderline
	// Thick says the line is bold.
	Thick bool
	// Color, Background and LineColor are the clause's text, fill and
	// line colors, 0 for the field's own.
	Color, Background, LineColor Color
}

// CompositionUnderline is the line under a composition's clause.
type CompositionUnderline uint8

const (
	// CompositionUnderlineSolid is a solid line, what a field draws under
	// a composition its input method does not style.
	CompositionUnderlineSolid CompositionUnderline = iota
	CompositionUnderlineDotted
	CompositionUnderlineDashed
	CompositionUnderlineWavy
	// CompositionUnderlineNone is no line.
	CompositionUnderlineNone
)

// Segments returns the pieces of the line from x0 to x1, width thick, for
// a view that draws a composition itself: each piece's start, end and
// offset down from the line's top. A dotted line is square dots a dot
// apart, a dashed one dashes three dots long two apart, and a wavy one
// dots alternating up and down; none is no piece.
func (u CompositionUnderline) Segments(x0, x1, width float32) [][3]float32 {
	if x1 <= x0 || width <= 0 {
		return nil
	}
	var on, off float32
	switch u {
	case CompositionUnderlineNone:
		return nil
	case CompositionUnderlineDotted, CompositionUnderlineWavy:
		on, off = width, width
	case CompositionUnderlineDashed:
		on, off = 3*width, 2*width
	default:
		return [][3]float32{{x0, x1, 0}}
	}
	var pieces [][3]float32
	for i, x := 0, x0; x < x1; i, x = i+1, x+on+off {
		var dy float32
		if u == CompositionUnderlineWavy && i%2 == 1 {
			dy = -width
		}
		pieces = append(pieces, [3]float32{x, min(x+on, x1), dy})
	}
	return pieces
}

// SubmitBehavior is what Return does in a text field.
type SubmitBehavior uint8

const (
	// SubmitBehaviorDefault inserts a line break in a multiline field,
	// and blurs and submits in a single line.
	SubmitBehaviorDefault SubmitBehavior = iota
	// SubmitBehaviorSubmit reports OnSubmit and keeps the focus.
	SubmitBehaviorSubmit
	// SubmitBehaviorBlurAndSubmit reports OnSubmit and takes the focus
	// away.
	SubmitBehaviorBlurAndSubmit
	// SubmitBehaviorNewline inserts a line break in a multiline field; a
	// single line blurs and submits.
	SubmitBehaviorNewline
)

// Submit is what Return does, as SubmitBehavior and Multiline say
// together, as NSH's InputConfig::submit: never SubmitBehaviorDefault,
// and SubmitBehaviorNewline only when multiline. Platforms read only
// this. A multiline field that submits still takes a line break from
// Shift, Option or Alt with Return on hardware keyboards, and a Return
// that commits an input method's composition never submits.
func (c *InputConfig) Submit() SubmitBehavior {
	switch b := c.SubmitBehavior; {
	case b == SubmitBehaviorNewline && !c.Multiline:
		return SubmitBehaviorBlurAndSubmit
	case b != SubmitBehaviorDefault:
		return b
	case c.Multiline:
		return SubmitBehaviorNewline
	}
	return SubmitBehaviorBlurAndSubmit
}

// ReturnKeyType labels the software keyboard's return key.
type ReturnKeyType uint8

const (
	ReturnKeyDefault ReturnKeyType = iota
	ReturnKeyDone
	ReturnKeyGo
	ReturnKeyNext
	ReturnKeySearch
	ReturnKeySend
)

// AutoCapitalize is a field's automatic capitalization; sentences are
// the default.
type AutoCapitalize uint8

const (
	AutoCapitalizeSentences AutoCapitalize = iota
	AutoCapitalizeNone
	AutoCapitalizeWords
	AutoCapitalizeCharacters
)

// KeyboardAppearance is the look of iOS's keyboard; the default follows
// the app's appearance.
type KeyboardAppearance uint8

// AutoComplete says what a field holds, for the system's autofill and
// suggestions: React Native's autoComplete, which iOS maps to its
// textContentType.
type AutoComplete uint8

const (
	// AutoCompleteDefault lets the platform decide.
	AutoCompleteDefault AutoComplete = iota
	AutoCompleteOff
	AutoCompleteUsername
	// AutoCompletePassword is an existing password.
	AutoCompletePassword
	// AutoCompleteNewPassword is a password being chosen.
	AutoCompleteNewPassword
	// AutoCompleteOneTimeCode is a code from a text message or e-mail.
	AutoCompleteOneTimeCode
	AutoCompleteEmail
	AutoCompleteTel
	AutoCompleteName
	AutoCompleteGivenName
	AutoCompleteFamilyName
	AutoCompleteMiddleName
	AutoCompleteNickname
	AutoCompleteOrganization
	// AutoCompleteStreetAddress is every line of a street address.
	AutoCompleteStreetAddress
	AutoCompleteAddressLine1
	AutoCompleteAddressLine2
	AutoCompleteCity
	// AutoCompleteRegion is a state or region.
	AutoCompleteRegion
	AutoCompletePostalCode
	AutoCompleteCountry
	AutoCompleteCreditCardNumber
	AutoCompleteCreditCardExpiration
	AutoCompleteCreditCardSecurityCode
	AutoCompleteCreditCardName
	AutoCompleteURL
	AutoCompleteBirthdate
)

var autoCompleteNames = [...]string{"", "off", "username", "current-password", "new-password", "one-time-code",
	"email", "tel", "name", "given-name", "family-name", "additional-name", "nickname", "organization",
	"street-address", "address-line1", "address-line2", "address-level2", "address-level1", "postal-code",
	"country-name", "cc-number", "cc-exp", "cc-csc", "cc-name", "url", "bday"}

// String returns the HTML autocomplete token, empty for the default.
func (a AutoComplete) String() string {
	if int(a) < len(autoCompleteNames) {
		return autoCompleteNames[a]
	}
	return ""
}

// UTF16Len is the length of s in UTF-16 units.
func UTF16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// ClipUTF16 cuts s to at most max UTF-16 units, never inside a
// character; max 0 or less keeps all of it.
func ClipUTF16(s string, max int) string {
	if max <= 0 {
		return s
	}
	n := 0
	for i, r := range s {
		if n += utf16.RuneLen(r); n > max {
			return s[:i]
		}
	}
	return s
}

// UTF16Offset converts a UTF-16 offset in s to a byte offset, clamped
// to s.
func UTF16Offset(s string, units int) int {
	n := 0
	for i, r := range s {
		if n >= units {
			return i
		}
		n += utf16.RuneLen(r)
	}
	return len(s)
}

// UTF16Units converts a byte offset in s to UTF-16 units.
func UTF16Units(s string, bytes int) int {
	return UTF16Len(s[:min(max(bytes, 0), len(s))])
}

// CaretAfter is where a field's caret goes, in UTF-16 units, when the app
// replaces old, with the caret at caret, by text: it stays in front of
// what follows it, as after an edit the app rejected or reformatted
// before it, or else behind what precedes it. When neither is left it
// keeps its offset, within text.
func CaretAfter(old string, caret int, text string) int {
	at := UTF16Offset(old, caret)
	if rest := old[at:]; strings.HasSuffix(text, rest) {
		return UTF16Units(text, len(text)-len(rest))
	}
	if before := old[:at]; strings.HasPrefix(text, before) {
		return UTF16Units(text, at)
	}
	return UTF16Units(text, UTF16Offset(text, caret))
}

// LimitEdit is what a field with maxLength keeps of an edit replacing
// replaced units of text with insert: insert cut to the room left, as
// the platforms' own limits do. ok is false when nothing of a non-empty
// insert fits.
func LimitEdit(text string, replaced int, insert string, maxLength int) (kept string, ok bool) {
	if maxLength <= 0 {
		return insert, true
	}
	room := maxLength - (UTF16Len(text) - replaced)
	kept = ClipUTF16(insert, max(room, 0))
	if room <= 0 {
		kept = ""
	}
	return kept, kept != "" || insert == ""
}

// LineFeeds makes every line break one line feed, as a multiline field holds them.
func LineFeeds(s string) string {
	if !strings.Contains(s, "\r") {
		return s
	}
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// SingleLine replaces line breaks with spaces, as a single-line field holds
// them.
func SingleLine(s string) string {
	out := []byte(nil)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '\n' && c != '\r' {
			if out != nil {
				out = append(out, c)
			}
			continue
		}
		if out == nil {
			out = append([]byte{}, s[:i]...)
		}
		if c == '\r' && i+1 < len(s) && s[i+1] == '\n' {
			i++
		}
		out = append(out, ' ')
	}
	if out == nil {
		return s
	}
	return string(out)
}

// InsertEdit is the resolved result of replacing a text field's selection with
// plain text under its editing rules (ApplyInsert).
type InsertEdit struct {
	// Start and End are the clamped UTF-16 selection bounds in the original
	// text, aligned to Unicode scalar value boundaries.
	Start, End int
	// Text is the normalized, MaxLength-clamped replacement text.
	Text string
	// Value is the resulting field text after replacing [Start, End) with Text.
	Value string
	// Caret is the UTF-16 caret offset right after Text (Start + UTF16Len(Text)).
	Caret int
}

// ApplyInsert computes the single edit that replaces sel in current with
// insert under c's Readonly, Disabled, Multiline and MaxLength rules. It
// returns ok == false when the edit is a no-op (read-only, disabled, nothing
// fits under MaxLength, or empty insert at a collapsed caret).
func ApplyInsert(current string, sel TextRange, insert string, c InputConfig) (InsertEdit, bool) {
	if c.Readonly || c.Disabled {
		return InsertEdit{}, false
	}
	curLen := UTF16Len(current)
	rawStart := min(max(sel.Start, 0), curLen)
	rawEnd := min(max(sel.End, rawStart), curLen)
	left := UTF16Offset(current, rawStart)
	right := UTF16Offset(current, rawEnd)
	start := UTF16Units(current, left)
	end := UTF16Units(current, right)
	replaced := end - start
	if insert == "" {
		if replaced == 0 {
			return InsertEdit{}, false
		}
		return InsertEdit{
			Start: start,
			End:   end,
			Text:  "",
			Value: current[:left] + current[right:],
			Caret: start,
		}, true
	}
	normalized := insert
	if !c.Multiline {
		normalized = SingleLine(normalized)
	}
	kept, ok := LimitEdit(current, replaced, normalized, c.MaxLength)
	if !ok {
		return InsertEdit{}, false
	}
	return InsertEdit{
		Start: start,
		End:   end,
		Text:  kept,
		Value: current[:left] + kept + current[right:],
		Caret: start + UTF16Len(kept),
	}, true
}

// KeyOf is what EventKeyPress reports for an edit inserting text: the
// text, or "Enter" for a line break.
func KeyOf(text string) string {
	if text == "\n" || text == "\r" || text == "\r\n" {
		return "Enter"
	}
	return text
}

// Highlight is what selected text shows on: SelectionColor's highlight at
// HighlightTint; 0 is the platform's.
func (c *InputConfig) Highlight() Color {
	return c.SelectionColor.SelectionHighlight(HighlightTint)
}

// Caret is the color of the caret: CaretColor, or else SelectionColor.
func (c *InputConfig) Caret() Color {
	if c.CaretColor != 0 {
		return c.CaretColor
	}
	return c.SelectionColor
}

// PieceRects returns the boxes a piece shows in, in its text's view: the caret's, a point wide, for an empty piece, else its lines', each moved by content, the text's content box in its view. A text that does not hit-test gives none.
func PieceRects(l TextLayout, content Bounds, p AccessibilityPiece) []Bounds {
	var out []Bounds
	if p.From == p.To {
		if b, ok := CaretRect(l, Caret{Offset: p.From}); ok {
			// Screen readers skip empty boxes.
			b.Size.Width = max(b.Size.Width, 1)
			out = append(out, b)
		}
	} else {
		out = RangeRects(l, p.From, p.To, nil)
	}
	for i := range out {
		out[i].Origin.X += content.Origin.X
		out[i].Origin.Y += content.Origin.Y
	}
	return out
}

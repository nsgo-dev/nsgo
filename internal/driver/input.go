package driver

import (
	"unicode/utf16"
)

// TextRange is a selection in a text field, in UTF-16 units as the
// platforms' text APIs count; Start equals End for a caret.
type TextRange struct {
	Start, End int
}

// AccessibilityDocument lets a custom editor use a native input for typing while reporting its displayed document to assistive technology. Selection is in UTF-16 units of Text. SelectionBounds is relative to the field's parent.
type AccessibilityDocument struct {
	Text            string
	Selection       TextRange
	SelectionBounds Bounds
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

// Highlight is what selected text shows on: SelectionColor, at 30% when
// it is opaque, as a translucent one already says its strength; 0 is the
// platform's.
func (c *InputConfig) Highlight() Color {
	if c.SelectionColor&0xff == 0xff {
		return c.SelectionColor.Faded(0.3)
	}
	return c.SelectionColor
}

// Caret is the color of the caret: CaretColor, or else SelectionColor.
func (c *InputConfig) Caret() Color {
	if c.CaretColor != 0 {
		return c.CaretColor
	}
	return c.SelectionColor
}

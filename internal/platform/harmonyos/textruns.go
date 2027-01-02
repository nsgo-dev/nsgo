//go:build js && wasm

package harmonyos

import (
	"encoding/json"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/textruns"
	"github.com/nsgo-dev/nsgo/internal/platform/webstyle"
)

// textRun is one styled run of a text with spans, as the host draws a Span
// for it, or an explicitly positioned run when X and Y are set (tabbed text).
type textRun struct {
	T string  `json:"t"`
	C string  `json:"c,omitempty"`
	S float32 `json:"s,omitempty"`
	W int     `json:"w,omitempty"`
	I bool    `json:"i,omitempty"`
	F string  `json:"f,omitempty"`
	// L says the run's Han forms are its font's own (hostFamily).
	L  bool            `json:"l,omitempty"`
	D  int             `json:"d,omitempty"`
	DS int             `json:"ds,omitempty"`
	DC string          `json:"dc,omitempty"`
	DT float32         `json:"dt,omitempty"`
	UO *float32        `json:"uo,omitempty"`
	B  *textBackground `json:"b,omitempty"`
	X  *float32        `json:"x,omitempty"`
	Y  *float32        `json:"y,omitempty"`
	RW *float32        `json:"rw,omitempty"`
	RH *float32        `json:"rh,omitempty"`
	LS float32         `json:"ls,omitempty"`
}

// textBackground keeps inset units until ArkUI supplies each line's font box.
type textBackground struct {
	C  string  `json:"c"`
	R  float32 `json:"r,omitempty"`
	T  float32 `json:"t,omitempty"`
	B  float32 `json:"b,omitempty"`
	TP bool    `json:"tp,omitempty"`
	BP bool    `json:"bp,omitempty"`
}

// decorationLines encodes d's visible line bits: 1 underline, 2 line-through, 3 both.
func decorationLines(d driver.TextDecoration) int {
	lines := 0
	if d&driver.TextDecorationUnderline != 0 {
		lines |= 1
	}
	if d&driver.TextDecorationLineThrough != 0 {
		lines |= 2
	}
	return lines
}

// needsCustomTextDecoration reports whether st requires SpanTextView's Canvas
// decoration painter: DecorationZigzag (which ArkUI's TextDecorationStyle enum
// lacks) or simultaneous underline + line-through (ArkUI's decoration() takes
// a single TextDecorationType).
func needsCustomTextDecoration(st driver.TextStyle) bool {
	lines := decorationLines(st.Decoration)
	if lines == 0 {
		return false
	}
	return st.DecorationStyle == driver.DecorationZigzag || lines == 3
}

func makeTextRun(text string, st driver.TextStyle, fallbackColor driver.Color, base driver.Font, hidden bool, bg driver.TextBackground, locale string) textRun {
	f := st.Font
	if f.Size == 0 {
		f.Size = base.Size
	}
	if f.Weight == 0 {
		f.Weight = base.Weight
	}
	if f.Family == "" {
		f.Family = base.Family
	}
	if f.Language == "" {
		f.Language = base.Language
	}
	family, ownForms := hostFamily(f, locale)
	c := st.Color
	if hidden {
		c = 0
	} else if c == 0 {
		c = fallbackColor
	}
	run := textRun{
		T: drawnText(text),
		C: webstyle.Color(c),
		S: float32(f.Size),
		W: int(f.Weight),
		I: f.Italic,
		F: family,
		L: ownForms,
	}
	if !hidden && run.T != "" {
		if lines := decorationLines(st.Decoration); lines != 0 {
			dc := st.DecorationColor
			if dc == 0 {
				dc = c
			}
			run.D = lines
			run.DS = int(st.DecorationStyle)
			run.DC = webstyle.Color(dc)
			if st.DecorationThickness > 0 {
				run.DT = float32(st.DecorationThickness)
			}
			if off, ok := st.UnderlineOffset.Points(); ok {
				v := float32(off)
				run.UO = &v
			}
		}
		if bg.Color != 0 {
			run.B = makeTextBackground(bg)
		}
	}
	return run
}

func makeTextBackground(bg driver.TextBackground) *textBackground {
	out := &textBackground{C: webstyle.Color(bg.Color), R: float32(max(0, bg.Radius))}
	if n, ok := bg.Top.Percent(); ok {
		out.T, out.TP = n, true
	} else if n, ok := bg.Top.Points(); ok {
		out.T = float32(n)
	}
	if n, ok := bg.Bottom.Percent(); ok {
		out.B, out.BP = n, true
	} else if n, ok := bg.Bottom.Points(); ok {
		out.B = float32(n)
	}
	return out
}

// tabRunsJSON serializes a tabbed text's explicitly positioned runs so
// SpanTextView places each post-tab run at its measured coordinates without
// emitting raw '\t' characters to ArkUI.
func tabRunsJSON(t *driver.TextContent, tl *tabLayout, locale string) string {
	if t == nil || tl == nil {
		return ""
	}
	base := baseFont(t)
	if len(tl.runs) == 0 {
		zero := float32(0)
		b, err := json.Marshal([]textRun{{T: "", X: &zero, Y: &zero, RW: &zero, RH: &zero}})
		if err != nil {
			return ""
		}
		return string(b)
	}
	out := make([]textRun, 0, len(tl.runs))
	for _, r := range tl.runs {
		tr := makeTextRun(r.text, r.style, t.Style.Color, base, r.hidden, r.background, locale)
		if !r.hidden && r.background.Color != 0 && tr.B == nil {
			tr.B = makeTextBackground(r.background)
		}
		x, y, rw, rh := float32(r.x), float32(r.y), float32(r.w), float32(r.h)
		tr.X, tr.Y, tr.RW, tr.RH = &x, &y, &rw, &rh
		if r.style.LetterSpacing != 0 {
			tr.LS = float32(r.style.LetterSpacing)
		}
		out = append(out, tr)
	}
	b, err := json.Marshal(out)
	if err != nil {
		return ""
	}
	return string(b)
}

// textRunsJSON draws a text's spans as one run each, taking the text's own
// font and color where a span does not set its own. It returns "" when the
// text has no spans and needs no Canvas decoration layer, which the host draws
// as one Text; a single-run text using DecorationZigzag or combined underline
// and line-through upgrades to SpanTextView.
func textRunsJSON(t *driver.TextContent, locale string) string {
	if t == nil {
		return ""
	}
	if len(t.Spans) == 0 {
		if needsCustomTextDecoration(t.Style) && drawnText(t.Text) != "" {
			return plainRunJSON(t, locale)
		}
		return ""
	}
	runs := textruns.Split(textruns.Input{Text: t.Text, Spans: t.Spans, Style: t.Style})
	if len(runs) == 0 {
		return ""
	}
	base := baseFont(t)
	out := make([]textRun, 0, len(runs))
	for _, r := range runs {
		out = append(out, makeTextRun(r.Text, r.Style, t.Style.Color, base, r.Hidden, r.Background, locale))
	}
	b, err := json.Marshal(out)
	if err != nil {
		return ""
	}
	return string(b)
}

// baseFont is t's font, with the size and weight a text has by default.
func baseFont(t *driver.TextContent) driver.Font {
	f := t.Style.Font
	if f.Size == 0 {
		f.Size = 16
	}
	if f.Weight == 0 {
		f.Weight = 400
	}
	return f
}

// plainRunJSON draws a text with no spans as one run.
func plainRunJSON(t *driver.TextContent, locale string) string {
	b, err := json.Marshal([]textRun{makeTextRun(t.Text, t.Style, t.Style.Color, baseFont(t), false, driver.TextBackground{}, locale)})
	if err != nil {
		return ""
	}
	return string(b)
}

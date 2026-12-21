//go:build darwin

package apple

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestFontListTakesTheFirstFamilyInstalled(t *testing.T) {
	family := func(list string) string {
		font := Font(driver.Font{Family: list, Size: 12})
		defer Release(font)
		name := ffi.CTFontCopyFamilyName(font)
		defer Release(name)
		return GoString(objc.ID(name))
	}
	if got := family(`"No Such Family", Menlo, monospace`); got != "Menlo" {
		t.Errorf("the list set in %q, want Menlo", got)
	}
	if got := family("Menlo"); got != "Menlo" {
		t.Errorf("one family set in %q", got)
	}
}

func TestStyledFacesOfNamedFamilies(t *testing.T) {
	face := func(f driver.Font) string {
		font := Font(f)
		defer Release(font)
		name := ffi.CTFontCopyPostScriptName(font)
		defer Release(name)
		return GoString(objc.ID(name))
	}
	for _, family := range []string{driver.FontMonospace, "Menlo", `"No Such Family", Menlo`} {
		for want, f := range map[string]driver.Font{
			"Menlo-Bold":       {Family: family, Size: 12, Weight: 700},
			"Menlo-Italic":     {Family: family, Size: 12, Italic: true},
			"Menlo-BoldItalic": {Family: family, Size: 12, Weight: 700, Italic: true},
		} {
			if family == driver.FontMonospace && face(driver.Font{Family: family, Size: 12}) != "Menlo-Regular" {
				continue // the user's fixed-pitch font is not Menlo
			}
			if got := face(f); got != want {
				t.Errorf("%s: %+v sets in %s", want, f, got)
			}
		}
	}
	if got := face(driver.Font{Size: 12, Weight: 700}); !strings.Contains(got, "Bold") && !strings.Contains(got, "SFNS") {
		t.Errorf("the system's bold sets in %s", got)
	}
}

func TestStyledFacesOfFallbackFamilies(t *testing.T) {
	font := Font(driver.Font{Family: "Menlo, Times New Roman", Size: 12, Weight: 700, Italic: true})
	defer Release(font)
	desc := ffi.CTFontCopyFontDescriptor(font)
	defer Release(desc)
	cascade := ffi.CTFontDescriptorCopyAttribute(desc, attrCascadeList)
	defer Release(cascade)
	if n := ffi.CFArrayGetCount(cascade); n != 1 {
		t.Fatalf("cascade has %d entries, want Times New Roman", n)
	}
	fallback := ffi.CTFontCreateWithFontDescriptor(ffi.CFArrayGetValueAtIndex(cascade, 0), 12, 0)
	defer Release(fallback)
	name := ffi.CTFontCopyPostScriptName(fallback)
	defer Release(name)
	if got := GoString(objc.ID(name)); !strings.Contains(got, "TimesNewRomanPS-BoldItalic") {
		t.Fatalf("styled fallback face is %s, want Times New Roman bold italic", got)
	}
}

// TestListsFallBackInTheStyledFace lays out characters the first family lacks and checks the face CoreText sets them in is the later family's at the weight and slant asked for, as that family alone would be.
func TestListsFallBackInTheStyledFace(t *testing.T) {
	for _, c := range []struct {
		list, fallback, text string
		weight               driver.FontWeight
		italic               bool
	}{
		{"Menlo, Hiragino Sans", "Hiragino Sans", "a中", 700, false},
		{"system-ui, Hiragino Sans", "Hiragino Sans", "a中", 700, false},
		{"Didot, Times New Roman", "Times New Roman", "aЖ", driver.FontWeightNormal, true},
	} {
		if f := familyFont(driver.Family{Name: c.fallback}, 12, ""); f == 0 {
			t.Logf("%s is not installed", c.fallback)
			continue
		} else {
			Release(f)
		}
		alone := Font(driver.Font{Family: c.fallback, Size: 12, Weight: c.weight, Italic: c.italic})
		name := ffi.CTFontCopyPostScriptName(alone)
		want := GoString(objc.ID(name))
		Release(name)
		Release(alone)
		st := driver.TextStyle{Font: driver.Font{Family: c.list, Size: 12, Weight: c.weight, Italic: c.italic}, Color: driver.RGB(0)}
		faces := runFaces(st, c.text)
		if len(faces) != 2 || faces[1] != want {
			t.Errorf("%q at %d, italic %v: runs set in %v, want the second in %s", c.list, c.weight, c.italic, faces, want)
		}
	}
}

// TestLanguagePicksHanForms sets the same Han character in Japanese and in Chinese and checks CoreText falls back to each language's face, whatever the system prefers, and that the font cache keeps the two apart.
func TestLanguagePicksHanForms(t *testing.T) {
	face := func(lang string) string {
		faces := runFaces(driver.TextStyle{Font: driver.Font{Size: 12, Weight: driver.FontWeightNormal, Language: lang}, Color: driver.RGB(0)}, "直")
		if len(faces) != 1 {
			t.Fatalf("%s: runs set in %v, want one", lang, faces)
		}
		return faces[0]
	}
	for range 2 { // the second round reads the cache
		if got := face("ja"); !strings.Contains(got, "Hira") {
			t.Errorf("Japanese sets in %s, want a Hiragino face", got)
		}
		if got := face("zh-Hans"); !strings.Contains(got, "PingFang") || !strings.Contains(got, "SC") {
			t.Errorf("Simplified Chinese sets in %s, want a PingFang SC face", got)
		}
		if got := face("ko-KR"); !strings.Contains(got, "SDGothicNeo") {
			t.Errorf("Korean sets in %s, want an Apple SD Gothic Neo face", got)
		}
	}
}

// TestKoreanBreaksBetweenWords checks that Korean text breaks lines between words as CSS's word-break: keep-all does while still splitting a word wider than the line, and that a Korean span keeps its words whole inside text of another language.
func TestKoreanBreaksBetweenWords(t *testing.T) {
	layoutLines := func(at *driver.AttributedText, width driver.Points) []string {
		p := TextEngine{}.Prepare(at)
		defer p.Release()
		l := p.Layout(driver.Size{Width: width, Height: 400}).(*Layout)
		defer l.Release()
		var out []string
		for _, ln := range l.TextLines() {
			out = append(out, at.Text[ln.Start:ln.End])
		}
		return out
	}
	text := "안녕하세요 반갑습니다 세계입니다"
	ko := driver.TextStyle{Font: driver.Font{Size: 14, Weight: driver.FontWeightNormal, Language: "ko-KR"}, Color: driver.RGB(0)}
	if got := layoutLines(&driver.AttributedText{Text: text, Style: ko}, 100); strings.Join(got, "|") != "안녕하세요 |반갑습니다 |세계입니다" {
		t.Errorf("Korean lines at 100pt = %q, want word-based breaks", got)
	}
	// A single word wider than the line still breaks rather than overflowing.
	if got := layoutLines(&driver.AttributedText{Text: "안녕하세요", Style: ko}, 40); len(got) < 2 {
		t.Errorf("long Korean word at 40pt = %q, want emergency wrap across lines", got)
	}
	// A Korean span inside English text keeps its Korean words whole.
	en := driver.TextStyle{Font: driver.Font{Size: 14, Weight: driver.FontWeightNormal, Language: "en"}, Color: driver.RGB(0)}
	spanned := &driver.AttributedText{
		Text:  text,
		Style: en,
		Spans: []driver.TextSpan{{Start: 0, End: len(text), Style: ko}},
	}
	if got := layoutLines(spanned, 100); strings.Join(got, "|") != "안녕하세요 |반갑습니다 |세계입니다" {
		t.Errorf("Korean span lines at 100pt = %q, want word-based breaks", got)
	}
}

// TestEmojiOnlySkipsCJKFontCascadeKeepsParity verifies that pure color emoji
// text under CJK locales measures and renders identically to un-languaged text
// while mixed CJK+emoji text still selects each language's Han face.
func TestEmojiOnlySkipsCJKFontCascadeKeepsParity(t *testing.T) {
	var eng TextEngine
	for _, em := range []string{"😀", "👋🏽", "❤️", "🏳️‍🌈", "1️⃣"} {
		baseAt := &driver.AttributedText{
			Text:  em,
			Style: driver.TextStyle{Font: driver.Font{Size: 20}, Align: driver.TextAlignCenter, Color: driver.RGB(0)},
		}
		bp := eng.Prepare(baseAt)
		baseSize := bp.Measure(driver.Points(36))
		baseImg, _ := renderWith(t, bp, driver.Size{Width: 36, Height: baseSize.Height + 2})
		bp.Release()

		for _, lang := range []string{"zh-Hans", "ja", "ko-KR"} {
			at := &driver.AttributedText{
				Text:  em,
				Style: driver.TextStyle{Font: driver.Font{Size: 20, Language: lang}, Align: driver.TextAlignCenter, Color: driver.RGB(0)},
			}
			p := eng.Prepare(at)
			gotSize := p.Measure(driver.Points(36))
			gotImg, _ := renderWith(t, p, driver.Size{Width: 36, Height: baseSize.Height + 2})
			p.Release()
			if gotSize != baseSize {
				t.Errorf("%q (%s): size = %v, want %v", em, lang, gotSize, baseSize)
			}
			if !bytes.Equal(gotImg.Pix, baseImg.Pix) {
				t.Errorf("%q (%s): pixels differ from un-languaged emoji", em, lang)
			}
		}
	}
	// Mixed Han + emoji must still pick each language's Han font.
	if faces := runFaces(driver.TextStyle{Font: driver.Font{Size: 12, Language: "ja"}, Color: driver.RGB(0)}, "直😀"); len(faces) == 0 || !strings.Contains(faces[0], "Hira") {
		t.Errorf("ja mixed Han+emoji faces = %v, want Hiragino first", faces)
	}
	if faces := runFaces(driver.TextStyle{Font: driver.Font{Size: 12, Language: "zh-Hans"}, Color: driver.RGB(0)}, "直😀"); len(faces) == 0 || !strings.Contains(faces[0], "PingFang") {
		t.Errorf("zh-Hans mixed Han+emoji faces = %v, want PingFang first", faces)
	}
}

// runFaces returns the PostScript names of the faces text's runs are set in.
func runFaces(st driver.TextStyle, text string) []string {
	str := attributed(&driver.AttributedText{Text: text, Style: st}, text, nil, nil)
	defer Release(str)
	line := ffi.CTLineCreateWithAttributedString(str)
	defer Release(line)
	var out []string
	runs := ffi.CTLineGetGlyphRuns(line)
	for i := range ffi.CFArrayGetCount(runs) {
		font := ffi.CFDictionaryGetValue(ffi.CTRunGetAttributes(ffi.CFArrayGetValueAtIndex(runs, i)), attrFont)
		name := ffi.CTFontCopyPostScriptName(font)
		out = append(out, GoString(objc.ID(name)))
		Release(name)
	}
	return out
}

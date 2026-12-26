//go:build linux && !android

package linux

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// shownGlyphs counts the glyphs of each of l's lines that draw something.
func shownGlyphs(l uintptr) (lines []int) {
	iter := pangoLayoutGetIter(l)
	defer pangoLayoutIterFree(iter)
	at := uintptr(0)
	for more := true; more; more = pangoLayoutIterNextRun(iter) != 0 {
		if line := pangoLayoutIterGetLine(iter); line != at {
			at, lines = line, append(lines, 0)
		}
		if run := pangoLayoutIterGetRun(iter); run != 0 {
			gs := (*pangoGlyphItem)(cPointer(run)).glyphs
			for _, g := range unsafe.Slice(gs.glyphs, gs.numGlyphs) {
				if g.glyph != pangoGlyphEmpty {
					lines[len(lines)-1]++
				}
			}
		}
	}
	return lines
}

// A word broken because it is wider than its box gets no hyphen its text does not have, measured and drawn alike, and a soft hyphen still shows where a line breaks after it.
func TestBrokenWordsGetNoHyphen(t *testing.T) {
	w := baselineTestWindow(t)
	st := driver.TextStyle{Font: driver.Font{Size: 14}}
	for _, c := range []struct {
		name, text string
		width      driver.Points
		hyphens    int // drawn in all
		first      int // glyphs of the first line, where the test knows them
	}{
		{"letters", strings.Repeat("abcdeghk", 8), 90, 0, 0},
		{"letters and digits", strings.Repeat("aed1db5b", 8), 90, 0, 0},
		{"Cyrillic", strings.Repeat("абвгд", 8), 90, 0, 0},
		{"soft hyphen", "extra\u00adordinary", 70, 1, 6},
		{"soft hyphen in a line", "extra\u00adordinary", 400, 0, 13},
		{"after a soft hyphen", "extra\u00ad" + strings.Repeat("abcdeghk", 8), 90, 1, 6},
	} {
		for _, lang := range []string{"", "en"} {
			s := &textSource{text: c.text, style: st, ui: uiFontFamily()}
			s.style.Font.Language = lang
			if !fontsDraw(w, s.style, c.text) {
				t.Logf("no font draws %q", c.text)
				continue
			}
			for _, drawn := range []bool{false, true} {
				l := pangoLayoutNew(w.measureContext(false))
				applyLayout(l, s, c.width, drawn)
				lines := shownGlyphs(l)
				gObjectUnref(l)
				total := 0
				for _, n := range lines {
					total += n
				}
				if want := len([]rune(strings.ReplaceAll(c.text, "\u00ad", ""))) + c.hyphens; total != want {
					t.Errorf("%s, language %q, drawn %v: lines of %v glyphs, %d in all, want %d", c.name, lang, drawn, lines, total, want)
				}
				if c.width < 400 && len(lines) < 2 {
					t.Errorf("%s: %d lines, want the word broken", c.name, len(lines))
				}
				if c.first > 0 && lines[0] != c.first {
					t.Errorf("%s: the first line has %d glyphs, want %d", c.name, lines[0], c.first)
				}
			}
		}
	}
}

// brokenLines returns text with a line break wherever Pango breaks it at width.
func brokenLines(w *window, s *textSource, width driver.Points) string {
	l := newLayout(w.measureContext(false), s, width)
	defer gObjectUnref(l)
	iter := pangoLayoutGetIter(l)
	defer pangoLayoutIterFree(iter)
	var lines []string
	for more := true; more; more = pangoLayoutIterNextLine(iter) != 0 {
		line := cPointer(pangoLayoutIterGetLine(iter))
		from, n := *(*int32)(unsafe.Add(line, 8)), *(*int32)(unsafe.Add(line, 12))
		lines = append(lines, s.text[from:from+n])
	}
	return strings.Join(lines, "\n")
}

// A multiline input breaks a long word as a text does: it draws what the same letters on lines of their own draw.
func TestMultilineInputBreaksWordsWithoutHyphens(t *testing.T) {
	w, mount, shoot := resetWindow(t)
	style := driver.TextStyle{Font: driver.Font{Size: 14}, Color: driver.RGB(0)}
	word := strings.Repeat("abcdeghk", 8)
	var broken string
	w.onLoop(t, func() {
		broken = brokenLines(w, &textSource{text: word, style: style, ui: uiFontFamily()}, 200)
	})
	first, _, ok := strings.Cut(broken, "\n")
	if !ok {
		t.Fatalf("%q is not broken at 200 points", word)
	}
	id := driver.NodeID(1000)
	draw := func(value string) []byte {
		t.Helper()
		in := driver.InputConfig{Style: style, Multiline: true, Content: driver.Bounds{Size: driver.Size{Width: 200, Height: 100}}}
		id++
		mount(resetItems(w, id, driver.KindInput, driver.MountItem{Kind: driver.ItemInput, Payload: &in})...)
		mount(driver.MountItem{Kind: driver.ItemInputValue, ID: id, Value: value, Count: 1})
		img := shoot()
		mount(driver.MountItem{Kind: driver.ItemDelete, ID: id})
		return slices.Clone(img.Pix)
	}
	lines := draw(broken)
	if bytes.Equal(draw(""), lines) {
		t.Fatal("nothing drawn")
	}
	if !bytes.Equal(draw(word), lines) {
		t.Error("a broken word draws otherwise than its letters on lines of their own")
	}
	// Pango takes the font's hyphen, else its hyphen-minus.
	soft := draw("extra\u00ad" + first)
	if !bytes.Equal(soft, draw("extra\u2010\n"+first)) && !bytes.Equal(soft, draw("extra-\n"+first)) {
		t.Error("a soft hyphen where a line breaks is not drawn as a hyphen")
	}
}

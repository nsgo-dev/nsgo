package editor

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func about(a, b core.Points) bool { return math.Abs(float64(a-b)) < 0.05 }

// atScales runs an editor at text sizes set before it mounts and while it shows.
func atScales(t *testing.T, editor func(ref *Ref) Editor, check func(t *testing.T, app *nsgotest.App, ref *Ref, scale core.Points)) {
	for name, scale := range map[string]float32{"1": 1, "16 over 14": 16.0 / 14, "2": 2, "smaller": 0.8} {
		for _, live := range []bool{false, true} {
			if live {
				name += " while shown"
			}
			t.Run(name, func(t *testing.T) {
				ref := &Ref{}
				var scope *core.Scope
				env := core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, FontScale: scale}
				if live {
					env.FontScale = 1.5
				}
				app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
					scope = cx
					return editor(ref)
				}, nsgotest.Environment(env))
				if live {
					app.Post(func() { scope.SetFontScale(scale) })
				}
				app.Settle()
				check(t, app, ref, core.Points(scale))
			})
		}
	}
}

// TestFontScaleKeepsCaretOnGlyphs checks the caret, the hit test, the selection and the rows against the text as laid out, at the user's text size.
func TestFontScaleKeepsCaretOnGlyphs(t *testing.T) {
	line := strings.Repeat("0123456789", 10)
	atScales(t, func(ref *Ref) Editor {
		return Editor{Ref: ref, DefaultValue: "short\n" + line + "\nend", FontSize: 13, LineHeight: 20, Style: core.Style{Width: core.Pt(2400), Height: core.Pt(400)}}
	}, func(t *testing.T, app *nsgotest.App, ref *Ref, scale core.Points) {
		text := app.Find("text:" + line)
		if got := text.TextStyle.Font.Size; !about(got, 13*scale) {
			t.Fatalf("the font is %v tall, want %v", got, 13*scale)
		}
		if got := text.TextStyle.LineHeight; !about(got, 20*scale) {
			t.Fatalf("the line is %v tall, want %v", got, 20*scale)
		}
		glyphs, ok := ref.e.slotRefs[1].TextCaretBox(80, false)
		if !ok {
			t.Fatal("the line has no layout")
		}
		ref.SetSelections([]Selection{{Position{1, 80}, Position{1, 80}}})
		app.Settle()
		caret := core.Point{X: core.Points(ref.e.xOf(pos{1, 80})), Y: core.Points(ref.e.rowTop(1))}
		if want := pad + glyphs.Origin.X; !about(caret.X, want) || !about(caret.Y, 20*scale) {
			t.Fatalf("the caret at column 80 is at %v, want %v, %v", caret, want, 20*scale)
		}
		if got := ref.e.posAt(core.Point{X: pad + glyphs.Origin.X + 1, Y: 30 * scale}); got != (pos{1, 80}) {
			t.Fatalf("a press on column 80 lands at %v", got)
		}
		boxes := ref.RangeBounds(Range{Position{1, 70}, Position{1, 80}})
		from, _ := ref.e.slotRefs[1].TextCaretBox(70, false)
		if len(boxes) != 1 || !about(boxes[0].Frame.Size.Width, glyphs.Origin.X-from.Origin.X) || !about(boxes[0].Frame.Size.Height, 20*scale) {
			t.Fatalf("columns 70 to 80 are at %v, want %v wide and %v tall", boxes, glyphs.Origin.X-from.Origin.X, 20*scale)
		}
	})
}

// TestFontScaleWrapsAtShownColumns wraps lines where the text as laid out reaches the edge.
func TestFontScaleWrapsAtShownColumns(t *testing.T) {
	atScales(t, func(ref *Ref) Editor {
		return Editor{Ref: ref, DefaultValue: strings.Repeat("0123456789", 40), FontSize: 13, NoLineNumbers: true, NoFolding: true, SoftWrap: true,
			Style: core.Style{Width: core.Pt(600), Height: core.Pt(1000)}}
	}, func(t *testing.T, app *nsgotest.App, ref *Ref, scale core.Points) {
		glyph, ok := ref.e.slotRefs[0].TextCaretBox(1, false)
		if !ok {
			t.Fatal("the first row has no layout")
		}
		want := int((600 - 2*pad) / glyph.Origin.X)
		if got := ref.e.st.disp.row(0, ref.e.st.r()).end; got != want {
			t.Fatalf("the first row holds %d columns of %v, want %d", got, glyph.Origin.X, want)
		}
	})
}

// TestFontScaleFollowsLineStylesAndInlays scales a decoration's font and line height with the text, and makes the room an inlay's text takes.
func TestFontScaleFollowsLineStylesAndInlays(t *testing.T) {
	atScales(t, func(ref *Ref) Editor {
		return Editor{Ref: ref, DefaultValue: "title\nsized\nvalue here", FontSize: 13, LineHeight: 20, Style: core.Style{Width: core.Pt(900), Height: core.Pt(400)},
			Decorations: func() []Decoration {
				return []Decoration{
					{Range: Range{Position{0, 0}, Position{0, 5}}, LineStyle: core.Style{FontSize: 26}},
					{Range: Range{Position{1, 0}, Position{1, 5}}, LineStyle: core.Style{LineHeight: 30}},
					{Range: Range{Position{2, 5}, Position{2, 5}}, Inlay: ": a long type", Style: core.Style{FontSize: 13}},
				}
			}}
	}, func(t *testing.T, app *nsgotest.App, ref *Ref, scale core.Points) {
		var tops []core.Points
		for row := range 4 {
			tops = append(tops, core.Points(ref.e.rowTop(row)))
		}
		if want := []core.Points{0, 40 * scale, 70 * scale, 90 * scale}; !slices.EqualFunc(tops, want, about) {
			t.Fatalf("the rows are at %v, want %v", tops, want)
		}
		title := app.Find("text:title")
		if !about(title.TextStyle.Font.Size, 26*scale) || !about(title.TextStyle.LineHeight, 40*scale) {
			t.Fatalf("the title is laid out in %v", title.TextStyle)
		}
		glyphs, _ := ref.e.slotRefs[0].TextCaretBox(5, false)
		if got := core.Points(ref.e.xOf(pos{0, 5})); !about(got, pad+glyphs.Origin.X) {
			t.Fatalf("the title's end is at %v, want %v", got, pad+glyphs.Origin.X)
		}
		inlay := app.Find("text:: a long type").Frame.Size.Width
		if room := core.Points(ref.e.inlayWidth(2, &ref.e.p.Decorations()[2])); math.Abs(float64(room-inlay)) > 0.51 {
			t.Fatalf("an inlay %v wide has %v of room", inlay, room)
		}
	})
}

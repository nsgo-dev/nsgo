package diff

import (
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestFontScaleKeepsWordBoxesOnGlyphs checks the rows, the boxes of changed words and the columns lines wrap at against the text as laid out, at a text size set before the view mounts and while it shows.
func TestFontScaleKeepsWordBoxesOnGlyphs(t *testing.T) {
	// Frames are at whole pixels.
	about := func(a, b core.Points) bool { return math.Abs(float64(a-b)) < 1 }
	const word = core.Color(0xff123456)
	prefix := strings.Repeat("same text ", 8)
	for name, scale := range map[string]float32{"1": 1, "16 over 14": 16.0 / 14, "2": 2, "smaller": 0.8} {
		for _, live := range []bool{false, true} {
			for _, wide := range []string{"", "中文 "} {
				t.Run(name+map[bool]string{true: " while shown"}[live]+" "+wide, func(t *testing.T) {
					env := core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, FontScale: scale}
					if live {
						env.FontScale = 1.5
					}
					ref := &Ref{}
					var scope *core.Scope
					app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
						scope = cx
						return DiffView{Ref: ref, Unified: true, OldValue: func() string { return wide + prefix + "before\n" }, NewValue: func() string { return wide + prefix + "after\n" },
							FontSize: 13, LineHeight: 20, SeparatorHeight: 30, Styles: Styles{WordAdded: core.Style{Background: word}}, Style: core.Style{Width: core.Pt(3000), Height: core.Pt(400)}}
					}, nsgotest.Environment(env))
					if live {
						app.Post(func() { scope.SetFontScale(scale) })
					}
					app.Settle()
					s := core.Points(scale)
					line := app.Find("text:" + wide + prefix + "after")
					if !about(line.TextStyle.Font.Size, 13*s) || !about(line.TextStyle.LineHeight, 20*s) || !about(line.Frame.Size.Height, 20*s) {
						t.Fatalf("the line is laid out in %v, %v tall", line.TextStyle, line.Frame.Size.Height)
					}
					if got := core.Points(ref.v.rowTop(1)); !about(got, 20*s) {
						t.Fatalf("the second row is at %v, want %v", got, 20*s)
					}
					if got := core.Points(ref.v.sepH); !about(got, 30*s) {
						t.Fatalf("separators are %v tall, want %v", got, 30*s)
					}
					var box *nsgotest.View
					for _, v := range line.Parent.Children {
						if v.Style.Background == word {
							box = v
						}
					}
					if box == nil {
						t.Fatal("the changed word has no box")
					}
					font := core.Font{Family: core.FontMonospace, Size: 13 * s}
					width := func(text string) core.Points {
						return core.Points(core.Untracked(scope, func() float32 { return scope.MeasureText(text, font).Width }))
					}
					left, right := width(wide+prefix+"|")-width("|"), width(wide+prefix+"after")
					if got := box.Frame; !about(got.Origin.X, left) || !about(got.Origin.X+got.Size.Width, right) {
						t.Fatalf("the changed word's box is at %v, want %v to %v", got, left, right)
					}
				})
			}
		}
	}
}

// TestFontScaleWrapsAtShownColumns wraps a line at the columns the text as laid out leaves room for, before the view mounts and while it shows.
func TestFontScaleWrapsAtShownColumns(t *testing.T) {
	for _, live := range []bool{false, true} {
		env := core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, FontScale: 2}
		if live {
			env.FontScale = 1
		}
		ref := &Ref{}
		var scope *core.Scope
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			scope = cx
			return DiffView{Ref: ref, Unified: true, SoftWrap: true, NewValue: func() string { return strings.Repeat("0123456789", 30) + "\n" }, Style: core.Style{Width: core.Pt(600), Height: core.Pt(800)}}
		}, nsgotest.Environment(env))
		if live {
			app.Post(func() { scope.SetFontScale(2) })
		}
		app.Settle()
		glyph := core.Untracked(scope, func() float32 {
			return scope.MeasureText("0123456789", core.Font{Family: core.FontMonospace, Size: 26}).Width
		}) / 10
		row := app.Query("text:0123456789")[0]
		room := float32(row.Frame.Size.Width)
		if got, want := len(row.Text), int(room/glyph); math.Abs(float64(got-want)) > 1 {
			t.Errorf("live %v: a row holds %d columns in %v, want about %d", live, got, room, want)
		}
		if got, want := ref.v.height(), float32(ref.v.lineCount(ref.v.rows[0]))*40; got != want {
			t.Errorf("live %v: the rows are %v tall, want %v", live, got, want)
		}
	}
}

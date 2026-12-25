package nsgotest

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestScopeRenderDrawingStubAndUnavailable(t *testing.T) {
	// Unavailable environment returns CodeUnavailable without calling the hook.
	var unavailableErr error
	var canRender bool
	app := Start(t, func(cx *core.Scope) core.Node {
		canRender = cx.Env().CanRenderDrawings()
		d := &core.Drawing{}
		d.SetFillColor(core.RGB(0x112233)).FillRect(0, 0, 8, 8)
		cx.RenderDrawing(d, core.Size{Width: 8, Height: 8}, 1, func(_ image.Image, err error) {
			unavailableErr = err
		})
		return core.View{}
	}, Environment(core.Environment{OS: core.OSAndroid}))
	app.Advance(0)
	if canRender {
		t.Fatal("CanRenderDrawings = true for Android environment")
	}
	if core.ErrorCode(unavailableErr) != core.CodeUnavailable {
		t.Fatalf("error = %v, want CodeUnavailable", unavailableErr)
	}

	// A DrawingRenderer answers Scope.RenderDrawing in headless tests.
	var got image.Image
	var gotErr error
	want := color.RGBA{R: 12, G: 34, B: 56, A: 255}
	var scope *core.Scope
	app2 := Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, DrawingRenderer(func(d *core.Drawing, size core.Size, scale float64) (*image.RGBA, error) {
		img := image.NewRGBA(image.Rect(0, 0, int(float64(size.Width)*scale), int(float64(size.Height)*scale)))
		img.SetRGBA(0, 0, want)
		return img, nil
	}))
	app2.Post(func() {
		d := &core.Drawing{}
		d.SetFillColor(core.RGB(0x0c2238)).FillRect(0, 0, 4, 4)
		scope.RenderDrawing(d, core.Size{Width: 4, Height: 4}, 2, func(img image.Image, err error) {
			got, gotErr = img, err
		})
	})
	app2.Advance(0)
	if gotErr != nil || got == nil {
		t.Fatalf("got = %v, err = %v", got, gotErr)
	}
	if got.Bounds() != image.Rect(0, 0, 8, 8) {
		t.Fatalf("bounds = %v, want 8x8", got.Bounds())
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, got); err != nil {
		t.Fatalf("png.Encode failed: %v", err)
	}
	decoded, err := png.Decode(&encoded)
	if err != nil {
		t.Fatalf("png.Decode failed: %v", err)
	}
	if c := color.RGBAModel.Convert(decoded.At(0, 0)).(color.RGBA); c != want {
		t.Fatalf("decoded pixel = %v, want %v", c, want)
	}
}

func TestDrawingRendererReportsCanRenderDrawings(t *testing.T) {
	// Without Environment the default follows the host's player (none on Linux without Pango and Cairo); an Environment saying false is a target without one. The renderer answers in both, from the first frame.
	for _, tc := range []struct {
		name string
		opts []Option
	}{
		{"host default", nil},
		{"no player", []Option{Environment(core.Environment{OS: core.OSAndroid})}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int
			var gotSize core.Size
			var gotScale float64
			render := func(d *core.Drawing, size core.Size, scale float64) (*image.RGBA, error) {
				calls++
				gotSize, gotScale = size, scale
				return image.NewRGBA(image.Rect(0, 0, 1, 1)), nil
			}
			var canRender bool
			var gotErr error
			done := false
			app := Start(t, func(cx *core.Scope) core.Node {
				canRender = cx.Env().CanRenderDrawings()
				d := &core.Drawing{}
				d.SetFillColor(core.RGB(0x112233)).FillRect(0, 0, 3, 2)
				cx.RenderDrawing(d, core.Size{Width: 3, Height: 2}, 2, func(_ image.Image, err error) {
					gotErr, done = err, true
				})
				return core.View{}
			}, append(tc.opts, DrawingRenderer(render))...)
			app.Advance(0)
			if !canRender {
				t.Fatal("CanRenderDrawings = false at the first frame with a DrawingRenderer")
			}
			if !done || gotErr != nil {
				t.Fatalf("done = %t, err = %v, want the renderer's image", done, gotErr)
			}
			if calls != 1 || gotSize != (core.Size{Width: 3, Height: 2}) || gotScale != 2 {
				t.Fatalf("renderer called %d times with %v at %v, want once with 3x2 at 2", calls, gotSize, gotScale)
			}
		})
	}
}

func TestDrawingRendererAnswersOpenedWindows(t *testing.T) {
	var calls int
	var gotErr error
	done := false
	app := StartApp(t, func(cx *core.Scope) {
		cx.SetMainView(func(*core.Scope) core.Node { return core.Text{Content: "main"} })
		cx.OpenWindow(core.WindowOptions{Title: "Detail", Width: 200, Height: 120}, func(cx *core.Scope) core.Node {
			return core.View{Role: core.RoleButton, Label: "export", TestID: "export", OnPress: func(core.PressEvent) {
				d := &core.Drawing{}
				d.SetFillColor(core.RGB(0x112233)).FillRect(0, 0, 4, 4)
				cx.RenderDrawing(d, core.Size{Width: 4, Height: 4}, 1, func(_ image.Image, err error) {
					gotErr, done = err, true
				})
			}, Style: core.Style{Width: core.Pt(40), Height: core.Pt(40)}}
		})
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}), DrawingRenderer(func(*core.Drawing, core.Size, float64) (*image.RGBA, error) {
		calls++
		return image.NewRGBA(image.Rect(0, 0, 4, 4)), nil
	}))
	app.Surface("title:Detail").Press("id:export")
	app.Advance(0)
	if !done || gotErr != nil || calls != 1 {
		t.Fatalf("done = %t, err = %v, renderer calls = %d, want the window's drawing answered by the renderer once", done, gotErr, calls)
	}
}

func TestRenderStandaloneResolvesSemanticColors(t *testing.T) {
	if !canRenderDrawings() {
		t.Skip("no windowless canvas player on this target")
	}
	light := core.DefaultTheme().Light
	inset, _ := light.Color("inset")
	cases := []struct {
		name  string
		color core.Color
		want  core.Color
	}{
		{"accent", core.ColorAccent, light.Accent},
		{"current", core.CurrentColor, light.Text},
		{"inset", core.ThemeColor("inset"), inset},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := &core.Drawing{}
			d.SetFillColor(tc.color).FillRect(0, 0, 4, 4)
			img, err := Render(d, core.Size{Width: 4, Height: 4}, 1)
			if err != nil {
				t.Fatalf("Render failed: %v", err)
			}
			got := img.RGBAAt(2, 2)
			want := color.RGBA{
				R: byte(tc.want >> 24),
				G: byte(tc.want >> 16),
				B: byte(tc.want >> 8),
				A: byte(tc.want),
			}
			if got != want {
				t.Fatalf("pixel = %v, want %v", got, want)
			}
			if !d.Ops[0].Color.IsDeferred() {
				t.Fatal("Render mutated caller's deferred drawing")
			}
		})
	}
}

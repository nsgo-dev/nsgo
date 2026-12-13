package ui

import (
	"image"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestImage keeps its well's ratio and shows the placeholder until the
// picture loads.
func TestImage(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		app, p := start(t, e, func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Width: core.Pt(300)}, Children: []core.Node{
				Image{Source: core.Src("https://example.com/coast.jpg"), Label: "Coast", TestID: "coast"},
			}}
		})
		well := app.Find("role:image Coast").Parent
		if s := well.Frame.Size; s.Width != 300 || s.Height != 200 || well.Style.Background != p.Inset {
			t.Fatalf("well = %v, %x; want 300 by 200 on the inset color", s, well.Style.Background)
		}
		if len(well.Children) != 2 {
			t.Fatalf("well holds %d views while loading, want the placeholder and the picture", len(well.Children))
		}
		app.Load("coast", core.Size{Width: 1200, Height: 800})
		if len(well.Children) != 1 {
			t.Fatal("the placeholder stays over the loaded picture")
		}
	})
}

// Pixel sources never fire a load event. A transparent pixel must show
// the well, not the loading icon behind it.
func TestImagePixels(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		pixels := image.NewRGBA(image.Rect(0, 0, 12, 3))
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Width: core.Pt(300)}, Children: []core.Node{
				Image{Source: core.ImageSource{Pixels: pixels, Frozen: true}, Label: "Preview", TestID: "preview",
					Placeholder: core.Text{TestID: "loading", Content: "Loading"}, OnLoad: func(core.Size) { t.Error("unexpected load event") }},
			}}
		})
		if !app.Exists("id:preview") {
			t.Fatal("ui.Image did not mount an image for a pixel buffer")
		}
		v := app.Find("role:image Preview")
		if v.Image.Source.Pixels != pixels || app.Exists("id:loading") {
			t.Fatal("expected just the frozen pixels")
		}
		if s := v.Parent.Frame.Size; s.Width != 300 || s.Height != 75 {
			t.Fatalf("well = %v, want the pixel buffer's 4:1 ratio", s)
		}
	})
}

func TestImagePixelRatio(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		src := core.ImageSource{Pixels: image.NewRGBA(image.Rect(0, 0, 4, 1)), Size: core.Size{Width: 2, Height: 1}}
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Width: core.Pt(120)}, Children: []core.Node{
				Image{Source: src, TestID: "sized"},
				Image{Source: src, TestID: "ratio", AspectRatio: 3},
				Image{Source: core.ImageSource{Pixels: &image.RGBA{}}, TestID: "empty", Placeholder: core.Text{TestID: "fallback", Content: "Missing"}},
			}}
		})
		if app.Find("sized").Parent.Frame.Size.Height != 60 || app.Find("ratio").Parent.Frame.Size.Height != 40 {
			t.Fatal("pixel dimensions overrode an explicit size or ratio")
		}
		if app.Exists("id:empty") || !app.Exists("id:fallback") {
			t.Fatal("an empty pixel buffer should leave the placeholder visible")
		}
	})
}

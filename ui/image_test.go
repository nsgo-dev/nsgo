package ui

import (
	"image"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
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

func TestImageSourcesAndInvalidPixels(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		base := image.NewRGBA(image.Rect(0, 0, 8, 8))
		sub := base.SubImage(image.Rect(2, 1, 6, 3)).(*image.RGBA) // 4x2 (2:1)
		comp := &core.CompressedImage{
			Format: core.CompressedBC7RGBAUnormSRGB,
			Width:  40,
			Height: 10,
			Levels: []core.CompressedLevel{{Width: 40, Height: 10, Data: make([]byte, 16)}},
		}
		var compLoaded, dataLoaded, variantLoaded, fallbackURILoaded int
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			off := cx.NewOffscreenImage(core.Size{Width: 60, Height: 20}, 1, func(d *core.Drawing) {})
			return core.View{Style: core.Style{Width: core.Pt(120)}, Children: []core.Node{
				Image{Source: core.ImageSource{Pixels: sub}, TestID: "sub",
					Placeholder: core.Text{TestID: "sub-ph", Content: "Loading"}},
				Image{Source: core.ImageSource{Pixels: &image.RGBA{Rect: image.Rect(0, 0, 4, 2)}}, TestID: "nil-pix",
					Placeholder: core.Text{TestID: "nil-pix-ph", Content: "Missing"}},
				Image{Source: core.ImageSource{Pixels: &image.RGBA{Rect: image.Rect(0, 0, 4, 2), Stride: 16, Pix: make([]byte, 20)}}, TestID: "short-pix",
					Placeholder: core.Text{TestID: "short-pix-ph", Content: "Missing"}},
				Image{Source: core.ImageSource{Pixels: &image.RGBA{Rect: image.Rect(0, 0, 4, 2), Stride: 8, Pix: make([]byte, 32)}}, TestID: "bad-stride",
					Placeholder: core.Text{TestID: "bad-stride-ph", Content: "Missing"}},
				Image{Source: core.ImageSource{Pixels: &image.RGBA{}, URI: "https://example.com/fallback.png"}, TestID: "empty-pix-uri",
					Placeholder: core.Text{TestID: "empty-pix-uri-ph", Content: "Loading"},
					OnLoad:      func(core.Size) { fallbackURILoaded++ }},
				Image{Source: off.Source(), TestID: "offscreen",
					Placeholder: core.Text{TestID: "offscreen-ph", Content: "Loading"},
					OnLoad:      func(core.Size) { t.Error("unexpected load event for offscreen source") }},
				Image{Source: core.ImageSource{Compressed: comp}, TestID: "compressed",
					Placeholder: core.Text{TestID: "compressed-ph", Content: "Loading"},
					OnLoad:      func(core.Size) { compLoaded++ }},
				Image{Source: core.ImageSource{Data: []byte{1, 2, 3, 4}}, TestID: "bytes",
					Placeholder: core.Text{TestID: "bytes-ph", Content: "Loading"},
					OnLoad:      func(core.Size) { dataLoaded++ }},
				Image{Source: core.ImageSource{URI: "asset:/hero.png", Scales: core.ScalesOf(1, 2), Variants: map[float32]string{2: "data:image/png;base64,AA"}}, TestID: "variant",
					Placeholder: core.Text{TestID: "variant-ph", Content: "Loading"},
					OnLoad:      func(core.Size) { variantLoaded++ }},
			}}
		})

		// Sub-image pixel buffer mounts immediately with 2:1 ratio and no placeholder.
		if !app.Exists("id:sub") || app.Exists("id:sub-ph") {
			t.Fatal("sub-image pixel buffer should mount without placeholder")
		}
		if got := app.Find("sub").Parent.Frame.Size.Height; got != 60 {
			t.Fatalf("sub-image height = %v, want 60 for 2:1 ratio", got)
		}

		// Malformed pixel buffers keep the placeholder and never mount core.Image.
		for _, tc := range []struct{ img, ph string }{
			{"id:nil-pix", "id:nil-pix-ph"},
			{"id:short-pix", "id:short-pix-ph"},
			{"id:bad-stride", "id:bad-stride-ph"},
		} {
			if app.Exists(tc.img) || !app.Exists(tc.ph) {
				t.Fatalf("%s: malformed pixel buffer should leave placeholder visible", tc.img)
			}
		}

		// Empty Pixels alongside a URI clears Pixels so the URI still loads and dismisses its placeholder.
		if !app.Exists("id:empty-pix-uri") || !app.Exists("id:empty-pix-uri-ph") {
			t.Fatal("URI paired with empty pixel buffer should mount with placeholder")
		}
		app.Load("empty-pix-uri", core.Size{Width: 100, Height: 100})
		if app.Exists("id:empty-pix-uri-ph") || fallbackURILoaded != 1 {
			t.Fatalf("empty-pix-uri load: ph=%v loads=%d, want hidden and 1", app.Exists("id:empty-pix-uri-ph"), fallbackURILoaded)
		}

		// Offscreen source shows immediately with its 3:1 aspect ratio.
		if !app.Exists("id:offscreen") || app.Exists("id:offscreen-ph") {
			t.Fatal("offscreen source should mount immediately without placeholder")
		}
		if got := app.Find("offscreen").Parent.Frame.Size.Height; got != 40 {
			t.Fatalf("offscreen height = %v, want 40 for 3:1 ratio", got)
		}

		// Compressed source uses its 4:1 dimensions and dismisses placeholder on load.
		if !app.Exists("id:compressed") || !app.Exists("id:compressed-ph") {
			t.Fatal("compressed source should mount with placeholder while loading")
		}
		if got := app.Find("compressed").Parent.Frame.Size.Height; got != 30 {
			t.Fatalf("compressed height = %v, want 30 for 4:1 ratio", got)
		}
		app.Load("compressed", core.Size{Width: 40, Height: 10})
		if app.Exists("id:compressed-ph") || compLoaded != 1 {
			t.Fatalf("compressed load: ph=%v loads=%d, want hidden and 1", app.Exists("id:compressed-ph"), compLoaded)
		}

		// Encoded Data and Variants sources load normally.
		app.Load("bytes", core.Size{Width: 10, Height: 10})
		app.Load("variant", core.Size{Width: 10, Height: 10})
		if app.Exists("id:bytes-ph") || dataLoaded != 1 || app.Exists("id:variant-ph") || variantLoaded != 1 {
			t.Fatalf("data/variant load failed: data=%d variant=%d", dataLoaded, variantLoaded)
		}
	})
}

func TestImageTransitions(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		p1 := image.NewRGBA(image.Rect(0, 0, 12, 3)) // 4:1
		p2 := image.NewRGBA(image.Rect(0, 0, 6, 6))  // 1:1
		var src *core.Signal[core.ImageSource]
		var loads, errs int
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			src = core.NewSignalFunc(cx, core.ImageSource{Pixels: p1, Frozen: true}, nil)
			return core.View{Style: core.Style{Width: core.Pt(120)}, Children: []core.Node{
				core.Dynamic(func(*core.Scope) core.Node {
					return Image{
						Source:      src.Get(),
						TestID:      "pic",
						Placeholder: core.Text{TestID: "ph", Content: "Loading"},
						OnLoad:      func(core.Size) { loads++ },
						OnError:     func(error) { errs++ },
					}
				}),
			}}
		})

		// Initial: Pixels (4:1), no placeholder.
		if !app.Exists("id:pic") || app.Exists("id:ph") || app.Find("pic").Parent.Frame.Size.Height != 30 {
			t.Fatal("initial pixel source did not render immediately at 4:1")
		}
		setSrc := func(next core.ImageSource) {
			app.Post(func() { src.Set(next) })
			app.Settle()
		}

		// Pixels -> URI: placeholder appears until OnLoad fires.
		setSrc(core.Src("https://example.com/photo.jpg"))
		if !app.Exists("id:pic") || !app.Exists("id:ph") {
			t.Fatal("Pixels -> URI should show placeholder while loading")
		}
		app.Load("pic", core.Size{Width: 300, Height: 200})
		if app.Exists("id:ph") || loads != 1 {
			t.Fatalf("after URI load: ph=%v loads=%d, want hidden and 1", app.Exists("id:ph"), loads)
		}

		// URI -> Pixels: placeholder stays hidden, new pixels show immediately.
		setSrc(core.ImageSource{Pixels: p2, Frozen: true})
		if !app.Exists("id:pic") || app.Exists("id:ph") || app.Find("pic").Parent.Frame.Size.Height != 120 {
			t.Fatal("URI -> Pixels should render immediately at 1:1 without placeholder")
		}

		// Pixels -> new Pixels: updates buffer and aspect ratio immediately with no placeholder.
		setSrc(core.ImageSource{Pixels: p1, Frozen: true})
		if !app.Exists("id:pic") || app.Exists("id:ph") || app.Find("pic").Image.Source.Pixels != p1 || app.Find("pic").Parent.Frame.Size.Height != 30 {
			t.Fatal("Pixels -> new Pixels should update immediately to 4:1 without placeholder")
		}

		// Pixels -> empty: unmounts image and shows placeholder.
		setSrc(core.ImageSource{})
		if app.Exists("id:pic") || !app.Exists("id:ph") {
			t.Fatal("Pixels -> empty should show placeholder and unmount image")
		}

		// empty -> Pixels -> failed URI: OnError fires, image unmounts, placeholder stays.
		setSrc(core.ImageSource{Pixels: p1, Frozen: true})
		setSrc(core.Src("https://example.com/broken.jpg"))
		v := app.Find("pic")
		app.Report(nsgotest.Event{Kind: nsgotest.EventError, ID: v.ID, Text: "load failed"})
		if app.Exists("id:pic") || !app.Exists("id:ph") || errs != 1 {
			t.Fatalf("Pixels -> failed URI: pic=%v ph=%v errs=%d", app.Exists("id:pic"), app.Exists("id:ph"), errs)
		}

		// failed URI -> new Pixels: recovers immediately without placeholder.
		setSrc(core.ImageSource{Pixels: p2, Frozen: true})
		if !app.Exists("id:pic") || app.Exists("id:ph") || app.Find("pic").Parent.Frame.Size.Height != 120 {
			t.Fatal("failed URI -> new Pixels should recover immediately at 1:1")
		}
	})
}

func TestUIImageIgnoresInvalidDeclaredSize(t *testing.T) {
	nan := core.Points(math.NaN())
	inf := core.Points(math.Inf(1))
	for _, bad := range []core.Size{
		{Width: nan, Height: 10},
		{Width: 10, Height: inf},
		{Width: -5, Height: 10},
		{Width: 1e38, Height: 1e-38},
	} {
		each(t, func(t *testing.T, e core.Environment) {
			app, _ := start(t, e, func(cx *core.Scope) core.Node {
				return core.View{Style: core.Style{Width: core.Pt(300)}, Children: []core.Node{
					Image{Source: core.ImageSource{URI: "https://example.com/a.jpg", Size: bad}, TestID: "bad"},
				}}
			})
			well := app.Find("bad").Parent.Frame.Size
			if well.Width != 300 || well.Height != 200 {
				t.Errorf("bad declared size %v gave well %v, want 300x200 default 3:2 ratio", bad, well)
			}
		})
	}
}

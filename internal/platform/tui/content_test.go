package tui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const red, blue driver.Color = 0xff0000ff, 0x0000ffff

func TestCellCanvasDots(t *testing.T) {
	d := driver.NewDrawing(nil).SetFillColor(red).FillRect(0, 0, 8, 16)
	g := playCanvas(d, d.Ops, driver.Size{Width: 32, Height: 32})
	if s, c, ok := g.braille(0, 0); !ok || s != "⣿" || c != red {
		t.Fatalf("filled cell: %q %x %v", s, c, ok)
	}
	if _, _, ok := g.braille(1, 0); ok {
		t.Fatal("the fill spread past its rectangle")
	}

	// A stroke is one dot wide; the cell takes its last painted dot's color.
	d = driver.NewDrawing(nil).SetStrokeColor(red).BeginPath().MoveTo(2, 2).LineTo(30, 2).Stroke().
		SetStrokeColor(blue).BeginPath().MoveTo(2, 2).LineTo(2, 30).Stroke()
	g = playCanvas(d, d.Ops, driver.Size{Width: 32, Height: 32})
	if s, c, _ := g.braille(0, 0); s != "⡏" || c != blue {
		t.Fatalf("corner cell: %q %x", s, c)
	}
	if s, c, _ := g.braille(2, 0); s != "⠉" || c != red {
		t.Fatalf("top line: %q %x", s, c)
	}

	// Transforms, even-odd fills and clips.
	d = driver.NewDrawing(nil).Translate(8, 0).SetFillColor(red).BeginPath().Rect(0, 0, 16, 16).Rect(4, 4, 8, 8).FillEvenOdd()
	g = playCanvas(d, d.Ops, driver.Size{Width: 32, Height: 16})
	if g.on[0] || !g.on[2] || g.on[1*g.w+3] {
		t.Fatalf("translated even-odd ring:\n%s", dotRows(g))
	}
	d = driver.NewDrawing(nil).BeginPath().Rect(0, 0, 8, 8).Clip().SetFillColor(red).FillRect(0, 0, 32, 32)
	g = playCanvas(d, d.Ops, driver.Size{Width: 32, Height: 32})
	if !g.on[0] || g.on[2] || g.on[2*g.w] {
		t.Fatalf("clipped fill:\n%s", dotRows(g))
	}
	// A nearly transparent paint draws nothing.
	d = driver.NewDrawing(nil).SetFillColor(0xff000010).FillRect(0, 0, 32, 32)
	g = playCanvas(d, d.Ops, driver.Size{Width: 32, Height: 32})
	if g.on[0] {
		t.Fatal("a transparent fill drew")
	}
}

func dotRows(g *dots) string {
	var b strings.Builder
	for y := range g.h {
		for x := range g.w {
			if g.on[y*g.w+x] {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func contentTree(kind driver.ViewKind, size driver.Size, items ...driver.MountItem) (*tree, *[]driver.Event) {
	events := &[]driver.Event{}
	tr := newTree(func(e driver.Event) { *events = append(*events, e) })
	tr.apply(&driver.MountBatch{Root: 1, Items: append([]driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView}, {Kind: driver.ItemFrame, ID: 1, Frame: driver.Bounds{Size: driver.Size{Width: 320, Height: 160}}},
		{Kind: driver.ItemCreate, ID: 2, View: kind}, {Kind: driver.ItemInsert, ID: 2, Parent: 1},
		{Kind: driver.ItemFrame, ID: 2, Frame: driver.Bounds{Origin: driver.Point{X: 16, Y: 16}, Size: size}},
	}, items...)})
	return tr, events
}

func TestCellCanvasViewDrawsDotsAndTexts(t *testing.T) {
	d := driver.NewDrawing(nil).SetFillColor(red).FillRect(0, 0, 80, 16).SetFillColor(blue).FillText("42", 24, 12, driver.Font{Weight: driver.FontWeightBold})
	tr, _ := contentTree(driver.KindCanvas, driver.Size{Width: 80, Height: 32}, driver.MountItem{Kind: driver.ItemCanvas, ID: 2, Drawing: d})
	g := tr.render(40, 10)
	if got := string([]rune(row(g, 1))[2:12]); got != "⣿⣿ 42 ⣿⣿⣿⣿" {
		t.Fatalf("canvas row = %q", got)
	}
	if c := g.at(5, 1); c.fg != blue || !c.bold {
		t.Fatalf("canvas text cell: %+v", c)
	}
	if c := g.at(2, 1); c.fg != red {
		t.Fatalf("dot cell: %+v", c)
	}
	// A new drawing replaces the dots.
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemCanvas, ID: 2, Drawing: driver.NewDrawing(nil)}}})
	if got := row(tr.render(40, 10), 1); strings.TrimSpace(got) != "" {
		t.Fatalf("cleared canvas row = %q", got)
	}
}

func TestCellImageHalfBlocks(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	img.Set(0, 1, color.RGBA{0, 0, 255, 255})
	tr, _ := contentTree(driver.KindImage, driver.Size{Width: 16, Height: 32}, driver.MountItem{Kind: driver.ItemImage, ID: 2,
		Payload: &driver.ImageConfig{Source: driver.ImageSource{Pixels: img}, ResizeMode: driver.Stretch}})
	g := tr.render(10, 5)
	// Two cells across and two down: red above, blue below.
	if c := g.at(2, 1); c.text != "▀" || c.fg != red || c.bg != red {
		t.Fatalf("upper cell: %+v", c)
	}
	if c := g.at(3, 2); c.text != "▀" || c.fg != blue || c.bg != blue {
		t.Fatalf("lower cell: %+v", c)
	}

	// Contain leaves the rest of the box to what is under it; a pixel
	// mostly transparent shows nothing.
	half := image.NewRGBA(image.Rect(0, 0, 2, 1))
	half.Set(0, 0, color.RGBA{255, 0, 0, 255})
	tr, _ = contentTree(driver.KindImage, driver.Size{Width: 16, Height: 32}, driver.MountItem{Kind: driver.ItemImage, ID: 2,
		Payload: &driver.ImageConfig{Source: driver.ImageSource{Pixels: half}, ResizeMode: driver.Contain}})
	g = tr.render(10, 5)
	if c := g.at(2, 1); c.text != "▄" || c.fg != red {
		t.Fatalf("contained image's left cell: %+v", c)
	}
	if c := g.at(3, 1); c.text != " " {
		t.Fatalf("transparent half drew %+v", c)
	}
}

func TestCellImageLoadsOffTheLoop(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	posted := make(chan func(), 1)
	events := &[]driver.Event{}
	tr := newTree(func(e driver.Event) { *events = append(*events, e) })
	tr.post = func(fn func()) { posted <- fn }
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindImage}, {Kind: driver.ItemFrame, ID: 1, Frame: driver.Bounds{Size: driver.Size{Width: 8, Height: 16}}},
		{Kind: driver.ItemImage, ID: 1, Payload: &driver.ImageConfig{Source: driver.ImageSource{Data: data.Bytes()}}},
	}})
	(<-posted)()
	kinds := []driver.EventKind{}
	for _, e := range *events {
		kinds = append(kinds, e.Kind)
	}
	if len(kinds) != 3 || kinds[0] != driver.EventLoadStart || kinds[1] != driver.EventLoad || kinds[2] != driver.EventLoadEnd {
		t.Fatalf("load events: %+v", *events)
	}
	if (*events)[1].Size != (driver.Size{Width: 2, Height: 2}) {
		t.Fatalf("load size: %+v", (*events)[1].Size)
	}
	if c := tr.render(1, 1).at(0, 0); c.text != "▀" || c.fg != 0xffffffff {
		t.Fatalf("loaded image cell: %+v", c)
	}
}

func TestCellHostedContentKeepsItsBoxWithItsLabel(t *testing.T) {
	tr, _ := contentTree(driver.KindWeb, driver.Size{Width: 160, Height: 48}, driver.MountItem{Kind: driver.ItemAccessibilityLabel, ID: 2, Value: "Map"})
	g := tr.render(40, 10)
	x, y := find(t, g, "Map")
	if x != 11 || y != 2 || !g.at(x, y).dim {
		t.Fatalf("label at %d,%d:\n%s", x, y, screenText(g))
	}
}

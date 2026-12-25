package ui

import (
	"image"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// Image is a picture in a rounded well that shows Placeholder while it
// loads and if it fails: a faint picture icon when nil. It keeps
// AspectRatio, else the ratio of Source.Size or the source's intrinsic
// dimensions, else 3:2, unless its style sizes both sides. Pixels and
// offscreen drawings show immediately with no load event. With a Label
// it is an image to assistive technology; without one, decoration.
type Image struct {
	Source core.ImageSource
	Label  string
	// ResizeMode fits the picture into the well: Cover when 0.
	ResizeMode  core.ResizeMode
	AspectRatio float32
	Placeholder core.Node
	OnLoad      func(pixels core.Size)
	OnError     func(err error)
	// TestID names the picture, which tests report loads on.
	TestID string
	// Style merges over the well's.
	Style core.Style
}

// Render implements core.Node.
func (i Image) Render(cx *core.Scope) core.Node {
	src := i.Source
	pixReady := validPixels(src.Pixels)
	if !pixReady {
		src.Pixels = nil
	}
	offReady := src.Offscreen != nil && validImageSize(src.Offscreen.Size)
	if !offReady {
		src.Offscreen = nil
	}
	ready := pixReady || offReady
	ratio := i.AspectRatio
	if ratio == 0 && validImageSize(src.Size) {
		ratio = float32(src.Size.Width / src.Size.Height)
	}
	if ratio == 0 && offReady {
		ratio = float32(src.Offscreen.Size.Width / src.Offscreen.Size.Height)
	}
	if ratio == 0 && pixReady {
		ratio = float32(src.Pixels.Rect.Dx()) / float32(src.Pixels.Rect.Dy())
	}
	if ratio == 0 && src.Compressed != nil && src.Compressed.Width > 0 && src.Compressed.Height > 0 {
		ratio = float32(src.Compressed.Width) / float32(src.Compressed.Height)
	}
	if ratio == 0 {
		ratio = 3.0 / 2
	}
	loaded, failed := core.NewSignal(cx, ready), core.NewSignal(cx, false)
	fade := 200 * time.Millisecond
	if ReduceMotion(cx) {
		fade = time.Nanosecond
	}
	placeholder := func() core.Node {
		if i.Placeholder != nil {
			return i.Placeholder
		}
		return core.Icon{
			SVGFunc: func() *core.SVG {
				if failed.Get() {
					return lucide.ImageOff()
				}
				return lucide.Image()
			},
			Style: core.Style{Width: core.Pt(ButtonHeight), Height: core.Pt(ButtonHeight), Color: ColorFaint},
		}
	}
	fill := core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)}
	children := []core.Node{
		core.Show{When: func() bool { return !loaded.Get() }, Then: func(cx *core.Scope) core.Node {
			return core.View{Style: fill.Merge(core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}),
				Children: []core.Node{placeholder()}}
		}},
	}
	if !src.Empty() {
		children = append(children, core.Show{When: func() bool { return !failed.Get() }, Then: func(cx *core.Scope) core.Node {
			return core.Image{Source: src, ResizeMode: i.ResizeMode, FadeDuration: fade, Label: i.Label, TestID: i.TestID, Style: fill,
				OnLoad: func(px core.Size) {
					loaded.Set(true)
					if i.OnLoad != nil {
						i.OnLoad(px)
					}
				},
				OnError: func(err error) {
					failed.Set(true)
					if i.OnError != nil {
						i.OnError(err)
					}
				}}
		}})
	}
	return core.View{Style: core.Style{AspectRatio: ratio, Overflow: core.Hidden, CornerRadius: RadiusControl, Background: ColorInset}.Merge(i.Style),
		Children: children}
}

func validImageSize(s core.Size) bool {
	w, h := float64(s.Width), float64(s.Height)
	if math.IsNaN(w) || math.IsInf(w, 0) || w <= 0 || math.IsNaN(h) || math.IsInf(h, 0) || h <= 0 {
		return false
	}
	r := float64(s.Width / s.Height)
	return !math.IsNaN(r) && !math.IsInf(r, 0) && r > 0
}

// validPixels reports whether p has positive bounds and enough backing bytes
// for driver.CopyPixels.
func validPixels(p *image.RGBA) bool {
	if p == nil || p.Rect.Empty() {
		return false
	}
	w, h := p.Rect.Dx(), p.Rect.Dy()
	if w <= 0 || h <= 0 {
		return false
	}
	row := int64(w) * 4
	maxLen := int64(len(p.Pix))
	if maxLen < row {
		return false
	}
	if h == 1 {
		return true
	}
	return int64(p.Stride) >= row && (maxLen-row)/int64(p.Stride) >= int64(h-1)
}

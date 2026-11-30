package main

import (
	"fmt"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// The measured paths, in a 300 by 150 box the canvas scales to fit.
const measureW, measureH = 300, 150

// measuring draws a path on as it grows and moves an arrow along it by
// its tangent, and runs a part of a closed shape around past its start,
// its segments' ends marked: what core.Path measures, at a progress a
// slider sets or a loop plays.
func measuring(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	wave := core.MustParsePath("M 14 120 C 40 20 90 20 110 80 S 150 140 170 70 Q 180 30 200 40")
	shape := (&core.Path{}).RoundRect(222, 30, 64, 90, 18)
	progress := core.NewSignal(cx, 0.6)
	playing := core.NewSignal(cx, false)
	var stop func()
	var last time.Time
	var loop func(at time.Time)
	loop = func(at time.Time) {
		if !last.IsZero() {
			p := progress.Get() + at.Sub(last).Seconds()/4
			progress.Set(p - math.Floor(p))
		}
		last = at
		stop = cx.RequestAnimationFrame(loop)
	}
	toggle := func() {
		if playing.Get() {
			if stop != nil {
				stop()
			}
			playing.Set(false)
			return
		}
		last = time.Time{}
		playing.Set(true)
		stop = cx.RequestAnimationFrame(loop)
	}
	cx.Cleanup(func() {
		if stop != nil {
			stop()
		}
	})
	draw := func(d *core.Drawing, size core.Size) {
		c := colors.Now()
		s := float32(min(size.Width/measureW, size.Height/measureH))
		d.Translate((float32(size.Width)-measureW*s)/2, (float32(size.Height)-measureH*s)/2).Scale(s, s)
		t := float32(progress.Get())
		d.SetLineCap(core.CapRound).SetLineJoin(core.JoinRound)

		// The wave drawn on up to the progress, an arrow at its end.
		l := wave.Length() * t
		d.SetStrokeColor(c.Border).SetLineWidth(2).StrokePath(wave)
		d.SetStrokeColor(c.Accent).SetLineWidth(5).StrokePath(wave.Trim(0, l))
		x, y := wave.PointAt(l)
		dx, dy := wave.TangentAt(l)
		d.Save().Translate(x, y).Rotate(float32(math.Atan2(float64(dy), float64(dx)))).SetFillColor(c.Text).
			BeginPath().MoveTo(9, 0).LineTo(-6, -6).LineTo(-3, 0).LineTo(-6, 6).ClosePath().Fill().Restore()

		// A third of the shape running around it, past its start.
		total := shape.Length()
		from := total * t
		to := from + total/3
		if to > total {
			to -= total
		}
		d.SetStrokeColor(c.Border).SetLineWidth(2).StrokePath(shape)
		d.SetStrokeColor(c.Info).SetLineWidth(5).StrokePath(shape.Trim(from, to))
		// The ends of its segments, and where it starts.
		d.SetFillColor(c.Muted)
		for seg := range shape.Segments() {
			if seg.Kind != core.PathClose {
				d.BeginPath().Arc(seg.X, seg.Y, 2, 0, tau, false).Fill()
			}
		}
		sx, sy := shape.PointAt(0)
		d.SetFillColor(c.Warn).BeginPath().Arc(sx, sy, 3.5, 0, tau, false).Fill()
	}
	return Card{Title: tr.CanvasMeasuringPaths(), Description: tr.CanvasLengthPointTrimSegments(), Actions: []core.Node{
		ui.Button{TextFunc: func() string {
			if playing.Get() {
				return tr.CanvasPause()
			}
			return tr.CanvasPlay()
		}, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, OnPress: toggle},
	}, Children: []core.Node{
		core.Canvas{Style: core.Style{Height: core.Pt(170)}, Draw: draw, Label: tr.CanvasMeasuredPaths(), TestID: "measuring"},
		ui.Slider{Label: tr.CanvasProgress(), Min: 0, Max: 1, Step: 0.001, Value: progress.Get, OnChange: func(v float64) {
			if playing.Get() {
				toggle()
			}
			progress.Set(v)
		}, Style: core.Style{Width: core.Pct(100)}},
		Caption{Label: tr.CanvasLength(), Note: func() string {
			return fmt.Sprintf("%.1f / %.1f", wave.Length()*float32(progress.Get()), wave.Length())
		}},
		Caption{Label: tr.CanvasPoint(), Note: func() string {
			l := wave.Length() * float32(progress.Get())
			x, y := wave.PointAt(l)
			dx, dy := wave.TangentAt(l)
			return fmt.Sprintf("(%.1f, %.1f) %.0f°", x, y, math.Atan2(float64(dy), float64(dx))*180/math.Pi)
		}},
	}}
}

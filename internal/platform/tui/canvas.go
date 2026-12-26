package tui

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A canvas plays its drawing onto braille dots, 2 across and 4 down a
// cell (4 by 4 points), and prints its texts on whole cells above them.
// Line widths, caps, joins, dashes, shadows, compositing, images and
// shaders are left out: every stroke is one dot wide, and a gradient
// fills with the color the recording sets before it.
const dotSize = 4

// dots is a canvas's dot grid in the view's points, with the texts it
// prints.
type dots struct {
	w, h  int
	on    []bool
	color []driver.Color
	seq   []int // when each dot was painted, for the cell's one color
	texts []canvasText
}

type canvasText struct {
	x, y  driver.Points // the text's top left, in the view's points
	text  string
	style driver.TextStyle
}

type affine struct{ a, b, c, d, e, f float64 }

var identity = affine{a: 1, d: 1}

func (m affine) then(n affine) affine {
	return affine{
		a: m.a*n.a + m.c*n.b, b: m.b*n.a + m.d*n.b,
		c: m.a*n.c + m.c*n.d, d: m.b*n.c + m.d*n.d,
		e: m.a*n.e + m.c*n.f + m.e, f: m.b*n.e + m.d*n.f + m.f,
	}
}

func (m affine) apply(x, y float64) [2]float64 {
	return [2]float64{m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f}
}

type paintState struct {
	m            affine
	fill, stroke driver.Color
	alpha        float32
	clip         []bool
}

type subpath struct {
	pts    [][2]float64
	closed bool
}

// alpha applies a paint's opacity to c as the terminal shows it: a color
// mostly transparent is not drawn.
func paintColor(c driver.Color, alpha float32) (driver.Color, bool) {
	a := float32(c&255) / 255 * alpha
	if a < .15 {
		return 0, false
	}
	return c | 255, true
}

// playCanvas plays ops, d's with its animated arguments in place, onto a
// grid of dots for a view of size.
func playCanvas(d *driver.Drawing, ops []driver.DrawOp, size driver.Size) *dots {
	g := &dots{w: max(int(math.Ceil(float64(size.Width)/dotSize)), 1), h: max(int(math.Ceil(float64(size.Height)/dotSize)), 1)}
	g.on, g.color, g.seq = make([]bool, g.w*g.h), make([]driver.Color, g.w*g.h), make([]int, g.w*g.h)
	if d == nil {
		return g
	}
	st := paintState{m: identity, fill: 0x000000ff, stroke: 0x000000ff, alpha: 1}
	var saved []paintState
	var path []subpath
	current := func() *subpath {
		if len(path) == 0 {
			path = append(path, subpath{})
		}
		return &path[len(path)-1]
	}
	moveTo := func(x, y float64) { path = append(path, subpath{pts: [][2]float64{st.m.apply(x, y)}}) }
	lineTo := func(x, y float64) {
		s := current()
		s.pts = append(s.pts, st.m.apply(x, y))
	}
	last := func() (float64, float64, bool) {
		if len(path) == 0 || len(current().pts) == 0 {
			return 0, 0, false
		}
		p := current().pts[len(current().pts)-1]
		// Back into the drawing's space, for curves continuing from it.
		det := st.m.a*st.m.d - st.m.b*st.m.c
		if det == 0 {
			return 0, 0, false
		}
		x, y := p[0]-st.m.e, p[1]-st.m.f
		return (st.m.d*x - st.m.c*y) / det, (-st.m.b*x + st.m.a*y) / det, true
	}
	arc := func(cx, cy, rx, ry, a0, a1 float64, ccw bool) {
		sweep := a1 - a0
		if !ccw {
			if sweep >= 2*math.Pi {
				sweep = 2 * math.Pi
			} else if sweep < 0 {
				sweep = math.Mod(sweep, 2*math.Pi) + 2*math.Pi
			}
		} else {
			if sweep <= -2*math.Pi {
				sweep = -2 * math.Pi
			} else if sweep > 0 {
				sweep = math.Mod(sweep, 2*math.Pi) - 2*math.Pi
			}
		}
		steps := max(8, int(math.Abs(sweep)*max(rx, ry)/2))
		for i := 0; i <= steps; i++ {
			a := a0 + sweep*float64(i)/float64(steps)
			x, y := cx+rx*math.Cos(a), cy+ry*math.Sin(a)
			if _, _, ok := last(); !ok && i == 0 {
				moveTo(x, y)
			} else {
				lineTo(x, y)
			}
		}
	}
	rectPath := func(x, y, w, h float64) {
		moveTo(x, y)
		lineTo(x+w, y)
		lineTo(x+w, y+h)
		lineTo(x, y+h)
		current().closed = true
	}
	order := 0
	set := func(i int, c driver.Color) {
		if st.clip != nil && !st.clip[i] {
			return
		}
		order++
		g.on[i], g.color[i], g.seq[i] = true, c, order
	}
	for i := range ops {
		op := &ops[i]
		x, y := float64(op.X), float64(op.Y)
		switch op.Kind {
		case driver.DrawSave:
			saved = append(saved, st)
		case driver.DrawRestore:
			if n := len(saved); n > 0 {
				st, saved = saved[n-1], saved[:n-1]
			}
		case driver.DrawTranslate:
			st.m = st.m.then(affine{a: 1, d: 1, e: x, f: y})
		case driver.DrawScale:
			st.m = st.m.then(affine{a: x, d: y})
		case driver.DrawRotate:
			s, c := math.Sincos(float64(op.A()))
			st.m = st.m.then(affine{a: c, b: s, c: -s, d: c})
		case driver.DrawTransform:
			st.m = st.m.then(affine{float64(op.X1), float64(op.Y1), float64(op.X2), float64(op.Y2), x, y})
		case driver.DrawSetTransform:
			st.m = affine{float64(op.X1), float64(op.Y1), float64(op.X2), float64(op.Y2), x, y}
		case driver.DrawBeginPath:
			path = path[:0]
		case driver.DrawMoveTo:
			moveTo(x, y)
		case driver.DrawLineTo:
			lineTo(x, y)
		case driver.DrawQuadTo, driver.DrawCubicTo:
			x0, y0, ok := last()
			if !ok {
				moveTo(float64(op.X1), float64(op.Y1))
				x0, y0 = float64(op.X1), float64(op.Y1)
			}
			for k := 1; k <= 16; k++ {
				t := float64(k) / 16
				u := 1 - t
				var px, py float64
				if op.Kind == driver.DrawQuadTo {
					px = u*u*x0 + 2*u*t*float64(op.X1) + t*t*x
					py = u*u*y0 + 2*u*t*float64(op.Y1) + t*t*y
				} else {
					px = u*u*u*x0 + 3*u*u*t*float64(op.X1) + 3*u*t*t*float64(op.X2) + t*t*t*x
					py = u*u*u*y0 + 3*u*u*t*float64(op.Y1) + 3*u*t*t*float64(op.Y2) + t*t*t*y
				}
				lineTo(px, py)
			}
		case driver.DrawArc:
			arc(x, y, float64(op.R()), float64(op.R()), float64(op.A0()), float64(op.A1()), op.CCW())
		case driver.DrawEllipse:
			path = append(path, subpath{})
			arc(x, y, float64(op.R()), float64(op.RY()), 0, 2*math.Pi, false)
			current().closed = true
		case driver.DrawRect:
			rectPath(x, y, float64(op.W), float64(op.H))
		case driver.DrawRoundRect:
			w, h := float64(op.W), float64(op.H)
			r := min(float64(op.R()), math.Abs(w)/2, math.Abs(h)/2)
			path = append(path, subpath{})
			arc(x+w-r, y+r, r, r, -math.Pi/2, 0, false)
			arc(x+w-r, y+h-r, r, r, 0, math.Pi/2, false)
			arc(x+r, y+h-r, r, r, math.Pi/2, math.Pi, false)
			arc(x+r, y+r, r, r, math.Pi, 3*math.Pi/2, false)
			current().closed = true
		case driver.DrawClosePath:
			if len(path) > 0 {
				s := current()
				s.closed = true
				if len(s.pts) > 0 {
					path = append(path, subpath{pts: [][2]float64{s.pts[0]}})
				}
			}
		case driver.DrawFillColor:
			st.fill = op.Color
		case driver.DrawStrokeColor:
			st.stroke = op.Color
		case driver.DrawAlpha:
			st.alpha = min(max(op.A(), 0), 1)
		case driver.DrawFill:
			if c, ok := paintColor(st.fill, st.alpha); ok {
				g.fill(path, op.EvenOdd(), func(i int) { set(i, c) })
			}
		case driver.DrawStroke:
			if c, ok := paintColor(st.stroke, st.alpha); ok {
				g.stroke(path, func(i int) { set(i, c) })
			}
		case driver.DrawClip:
			mask := make([]bool, len(g.on))
			g.fill(path, op.EvenOdd(), func(i int) { mask[i] = st.clip == nil || st.clip[i] })
			st.clip = mask
		case driver.DrawClear:
			var r []subpath
			path, r = nil, path
			rectPath(x, y, float64(op.W), float64(op.H))
			g.fill(path, false, func(i int) { g.on[i] = false })
			path = r
		case driver.DrawFillText, driver.DrawStrokeText:
			c := st.fill
			if op.Kind == driver.DrawStrokeText {
				c = st.stroke
			}
			text := d.OpText(op)
			c, ok := paintColor(c, st.alpha)
			if !ok || text == "" {
				continue
			}
			p := st.m.apply(x+float64(op.X1), y+float64(op.Y1))
			font := d.OpFont(op)
			style := driver.TextStyle{Color: c}
			if font.Weight >= driver.FontWeightSemibold {
				style.Font.Weight = driver.FontWeightBold
			}
			style.Font.Italic = font.Italic
			// The baseline is three quarters of a row down a cell.
			g.texts = append(g.texts, canvasText{x: driver.Points(p[0]), y: driver.Points(p[1]) - cellHeight*3/4, text: safeLine(text), style: style})
		}
	}
	return g
}

// fill sets the dots whose centers the path's rule puts inside it, every
// subpath closed.
func (g *dots) fill(path []subpath, evenOdd bool, set func(int)) {
	type edge struct{ x0, y0, x1, y1 float64 }
	var edges []edge
	for _, s := range path {
		n := len(s.pts)
		for i := 0; i < n && n > 1; i++ {
			a, b := s.pts[i], s.pts[(i+1)%n]
			if a[1] != b[1] {
				edges = append(edges, edge{a[0], a[1], b[0], b[1]})
			}
		}
	}
	for dy := range g.h {
		cy := (float64(dy) + .5) * dotSize
		type hit struct {
			x   float64
			dir int
		}
		var hits []hit
		for _, e := range edges {
			if (e.y0 <= cy) != (e.y1 <= cy) {
				t := (cy - e.y0) / (e.y1 - e.y0)
				dir := 1
				if e.y1 < e.y0 {
					dir = -1
				}
				hits = append(hits, hit{e.x0 + t*(e.x1-e.x0), dir})
			}
		}
		for dx := range g.w {
			cx := (float64(dx) + .5) * dotSize
			wind := 0
			for _, h := range hits {
				if h.x < cx {
					wind += h.dir
				}
			}
			if evenOdd && wind%2 != 0 || !evenOdd && wind != 0 {
				set(dy*g.w + dx)
			}
		}
	}
}

// stroke sets the dots each segment passes through.
func (g *dots) stroke(path []subpath, set func(int)) {
	line := func(a, b [2]float64) {
		steps := max(int(math.Ceil(math.Max(math.Abs(b[0]-a[0]), math.Abs(b[1]-a[1]))/(dotSize/2))), 1)
		for k := 0; k <= steps; k++ {
			t := float64(k) / float64(steps)
			x, y := int(math.Floor((a[0]+t*(b[0]-a[0]))/dotSize)), int(math.Floor((a[1]+t*(b[1]-a[1]))/dotSize))
			if x >= 0 && y >= 0 && x < g.w && y < g.h {
				set(y*g.w + x)
			}
		}
	}
	for _, s := range path {
		for i := 1; i < len(s.pts); i++ {
			line(s.pts[i-1], s.pts[i])
		}
		if s.closed && len(s.pts) > 2 {
			line(s.pts[len(s.pts)-1], s.pts[0])
		}
	}
}

// braille is the symbol of a cell's 2 by 4 dots and the color of the one
// painted last, from the canvas's cell at col, row.
func (g *dots) braille(col, row int) (string, driver.Color, bool) {
	// Unicode's braille dots, by column and row.
	bits := [2][4]rune{{0x01, 0x02, 0x04, 0x40}, {0x08, 0x10, 0x20, 0x80}}
	var r rune
	var c driver.Color
	latest := -1
	for dx := range 2 {
		for dy := range 4 {
			x, y := col*2+dx, row*4+dy
			if x < 0 || y < 0 || x >= g.w || y >= g.h {
				continue
			}
			if i := y*g.w + x; g.on[i] {
				r |= bits[dx][dy]
				if g.seq[i] > latest {
					c, latest = g.color[i], g.seq[i]
				}
			}
		}
	}
	if r == 0 {
		return "", 0, false
	}
	return string(0x2800 + r), c, true
}

package sheet

import (
	"math"
	"slices"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// How a sheet springs between detents: settled with no visible bounce
// in about 320 ms, as NSH's (a response of 320 ms, a damping ratio of
// 0.9, for a mass of 1).
const (
	detentResponse = 0.32
	detentDamping  = 0.9
)

// A release this fast, in points a second, is a flick: it goes on to
// the next detent its way.
const flick = 500

// pullRoom is how far at most a finger pulls the panel above its
// largest detent, which it follows with resistance, as UIKit's rubber
// band does.
const pullRoom = 48

// far stands for no bound where a node needs one.
const far = 1e6

// Grabber is a handle at the top of a sheet's panel, before its
// content: an adjustable control screen readers move between the
// detents, which a press moves to the next larger one.
type Grabber struct {
	Part      parts.Part
	Content   []core.Node
	Label     string
	LabelFunc func() string
}

// settle is where a release at at (how far the panel stands below its
// top) at velocity (downward, points a second) goes: an index into
// offsets (each detent's distance below the top, sorted, at least one),
// or false to close when canClose allows, the panel height tall.
func settle(offsets []float64, height, at, velocity float64, canClose bool) (int, bool) {
	last := len(offsets) - 1
	lowest := offsets[last]
	if canClose && at > lowest {
		if at-lowest >= (height-lowest)*swipeShare || velocity >= swipeVelocity {
			return 0, false
		}
	}
	if velocity >= flick {
		for i, o := range offsets {
			if o > at {
				return i, true
			}
		}
		return last, true
	}
	if velocity <= -flick {
		for i := last; i >= 0; i-- {
			if offsets[i] < at {
				return i, true
			}
		}
		return 0, true
	}
	best := 0
	for i, o := range offsets {
		if math.Abs(o-at) < math.Abs(offsets[best]-at) {
			best = i
		}
	}
	return best, true
}

// detents is a bottom sheet's detents while it shows: where it rests,
// the spring that takes it there, and where a drag ends.
type detents struct {
	cx *core.Scope
	l  Layer
	m  *Motion
	// viewport is the height of the layer the sheet is presented in, 0
	// until it is laid out; laid is the panel's.
	viewport, laid *core.Signal[core.Points]
	// aimed is where it was sent last, while aiming.
	aimed    float64
	aiming   bool
	dragging bool
}

// heights are each detent's height, tracked: resolved against the layer
// the sheet is presented in, below the insets there, as the viewport it
// shows in on the web or a page sheet's, or the window until the layer
// is laid out.
func (d *detents) heights() []core.Points {
	env := d.cx.Env()
	screen := d.viewport.Get()
	if screen <= 0 {
		screen = env.Window().Height
	}
	return d.l.Detents(screen, max(screen-max(core.Insets(d.cx).Top, 0), 0))
}

// order is the detents' indices from the smallest up.
func order(heights []core.Points) []int {
	o := make([]int, len(heights))
	for i := range o {
		o[i] = i
	}
	slices.SortStableFunc(o, func(a, b int) int {
		switch {
		case heights[a] < heights[b]:
			return -1
		case heights[a] > heights[b]:
			return 1
		}
		return 0
	})
	return o
}

// current is the index of the detent it rests at, tracked: the app's, or
// the smallest.
func (d *detents) current(heights []core.Points) int {
	if len(heights) == 0 {
		return -1
	}
	if i := d.l.Detent(); i >= 0 && i < len(heights) {
		return i
	}
	return order(heights)[0]
}

// resting is the detent it stands at, tracked: the largest while the
// software keyboard is up, so what is typed shows, as UIKit's sheets do.
func (d *detents) resting(heights []core.Points) int {
	if len(heights) > 0 && d.cx.Env().KeyboardHeight() > 0 {
		o := order(heights)
		return o[len(o)-1]
	}
	return d.current(heights)
}

// largest is the panel's height, tracked.
func (d *detents) largest() (core.Points, bool) {
	h := d.heights()
	if len(h) == 0 {
		return 0, false
	}
	return slices.Max(h), true
}

func offsets(laid core.Points, heights []core.Points) []float64 {
	o := make([]float64, len(heights))
	for i, h := range heights {
		o[i] = max(float64(laid-h), 0)
	}
	return o
}

// target is how far below its top the panel rests, tracked.
func (d *detents) target() float64 {
	h := d.heights()
	i := d.resting(h)
	if i < 0 {
		return 0
	}
	return max(float64(d.laid.Get()-h[i]), 0)
}

// shape is where a drag stops (the lowest detent's place, or the bottom
// of the panel where a release may close it), where the backdrop starts
// to fade and over how far, tracked.
func (d *detents) shape() [3]float64 {
	height := max(float64(d.laid.Get()), 1)
	lowest := 0.0
	for _, o := range offsets(d.laid.Get(), d.heights()) {
		lowest = max(lowest, o)
	}
	limit := max(lowest, 0.01)
	if d.l.Swipe {
		limit = height
	}
	return [3]float64{limit, lowest, max(height-lowest, 1)}
}

// follow keeps the motion's rest at the detent and sends the panel there
// when the app, the keyboard or a layout changes it.
func (d *detents) follow() {
	var was bool
	d.cx.Effect(func() {
		t := d.target()
		settled := d.m.settled.Get()
		d.cx.Untrack(func() {
			d.m.rest = t
			if settled && !was {
				// It came in there: a spring now would cut its motion short.
				d.aimed, d.aiming = d.m.cameTo, true
			}
			was = settled
			if settled {
				d.place()
			}
		})
	})
}

// place sends the panel to the detent it rests at, unless a finger has
// it or it is on its way there.
func (d *detents) place() {
	if d.dragging || d.m.closing.GetUntracked() || !d.m.shown.GetUntracked() {
		return
	}
	t := core.Untracked(d.cx, d.target)
	if d.aiming && d.aimed == t {
		return
	}
	d.goTo(t, 0)
}

func (d *detents) goTo(y, velocity float64) {
	d.aimed, d.aiming = y, true
	if d.m.reduced() {
		d.m.drag.Set(y)
		return
	}
	k := math.Pow(2*math.Pi/detentResponse, 2)
	spring := core.Spring(d.m.drag, y, core.SpringConfig{Stiffness: k, Damping: 2 * detentDamping * math.Sqrt(k),
		Mass: 1, Velocity: velocity})
	// The sheet's, not an effect's that ran it, which would stop it as it
	// runs again.
	d.cx.Run(func() { d.cx.StartAnimation(spring, nil) })
}

// grab: a finger took the panel.
func (d *detents) grab() {
	d.dragging, d.aiming = true, false
}

// release: the finger let go of the panel at e. It goes to a detent, or
// asks to close.
func (d *detents) release(e core.PanEvent) {
	d.dragging = false
	if d.m.closing.GetUntracked() {
		return
	}
	var (
		heights []core.Points
		laid    core.Points
		current int
	)
	d.cx.Untrack(func() {
		heights, laid = d.heights(), d.laid.Get()
		current = d.current(heights)
	})
	if current < 0 {
		return
	}
	offs := offsets(laid, heights)
	at, velocity := float64(e.Values.Y), float64(e.Velocity.Y)
	if e.Phase == core.GestureCancelled || math.Abs(at-offs[current]) < 0.5 {
		d.aiming = false
		d.place()
		return
	}
	o := order(heights)
	sorted := make([]float64, len(o))
	for k, i := range o {
		sorted[k] = offs[i]
	}
	// Sorted by height from the smallest, the offsets fall: settle wants
	// them rising.
	slices.Reverse(sorted)
	slices.Reverse(o)
	k, stay := settle(sorted, max(float64(laid), 1), at, velocity, d.l.Swipe)
	if !stay {
		d.l.Swiped()
		// Still open, as a controlled sheet may stay: it goes back.
		d.aiming = false
		d.place()
		return
	}
	next := o[k]
	d.goTo(offs[next], velocity)
	if next != current {
		d.l.DetentChange(next)
		// The app may keep its value: the panel goes back to it.
		d.place()
	}
}

// step moves it by detents up (larger) or down, within them.
func (d *detents) step(by int) {
	heights := core.Untracked(d.cx, d.heights)
	o := order(heights)
	at := slices.Index(o, core.Untracked(d.cx, func() int { return d.current(heights) }))
	if at < 0 {
		return
	}
	to := min(max(at+by, 0), len(o)-1)
	if to != at {
		d.l.DetentChange(o[to])
		d.place()
	}
}

// cycle: a press on the grabber goes to the next larger detent, after
// the largest the smallest.
func (d *detents) cycle() {
	heights := core.Untracked(d.cx, d.heights)
	if len(heights) < 2 {
		return
	}
	o := order(heights)
	at := slices.Index(o, core.Untracked(d.cx, func() int { return d.current(heights) }))
	d.l.DetentChange(o[(at+1)%len(o)])
	d.place()
}

// translateY is the panel's translation with detents: between the
// largest detent and the lowest place a drag may reach it follows drag,
// above the largest with resistance, and it comes in from its edge and
// goes back out with the motion.
func (d *detents) translateY(limit *core.AnimatedValue) core.AnimatedNode {
	m := d.m
	pulled := core.Resist(m.drag, 0, far, pullRoom)
	held := core.Mul(core.Interpolate(core.Div(pulled, limit), core.Interpolation{Input: []float64{0, 1},
		Output: []float64{0, 1}, ExtrapolateLeft: core.ExtrapolateExtend}), limit)
	return core.Add(core.Mul(m.awayY, m.remaining), held)
}

// opacity is the backdrop's with detents: it fades with the motion, and
// below the lowest detent with a drag that may close it.
func (d *detents) opacity(fadeFrom, fadeSpan *core.AnimatedValue) core.AnimatedNode {
	m := d.m
	below := core.Interpolate(core.Div(core.Sub(m.drag, fadeFrom), fadeSpan), core.Interpolation{Input: []float64{0, 1},
		Output: []float64{0, 1}})
	return core.Interpolate(core.Sub(m.fade, below), core.Interpolation{Input: []float64{0, 1}, Output: []float64{0, 1}})
}

// grabber is the grabber's view; d is nil for a sheet without detents.
func grabber(g *Grabber, d *detents) core.Node {
	v := core.View{Class: g.Part.Class, Style: g.Part.Style, StyleFunc: g.Part.Fn, Label: g.Label, LabelFunc: g.LabelFunc, Accessible: true,
		Role: core.RoleAdjustable, AccessibilityOrientation: core.AccessibilityVertical, Children: g.Content, NoFocus: true}
	if d == nil {
		return v
	}
	v.AccessibilityValue = func() core.AccessibilityValue {
		heights := d.heights()
		if len(heights) < 2 {
			return core.AccessibilityValue{}
		}
		at := slices.Index(order(heights), d.current(heights))
		return core.AccessibilityValue{Min: 0, Max: float32(len(heights) - 1), Now: float32(at)}
	}
	v.AccessibilityActions = []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}}
	v.OnAccessibilityAction = func(name string) {
		switch name {
		case core.ActionIncrement:
			d.step(1)
		case core.ActionDecrement:
			d.step(-1)
		}
	}
	v.OnPress = func(core.PressEvent) { d.cycle() }
	return v
}

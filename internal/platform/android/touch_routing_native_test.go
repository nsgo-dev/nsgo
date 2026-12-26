//go:build android && nsgotest

package android

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// touchStage shows views at fixed places, sends them single motion events and collects what their handlers say.
type touchStage struct {
	t   *testing.T
	s   *testSurface
	mu  sync.Mutex
	all []string
}

// pointer is one pointer of a "motion" step, in the surface's points.
type pointer struct {
	ID   int
	X, Y driver.Points
}

const (
	actionDown, actionUp, actionMove, actionPointerDown, actionPointerUp = 0, 1, 2, 5, 6
	actionHoverMove, actionHoverEnter                                    = 7, 9
)

// touchScenes is the app the process opened, as the test host opens one, where the tests that share it show their views in turn.
var touchScenes struct {
	surface *testSurface
	scenes  []func(cx *core.Scope) []core.Node
	show    func(scene int)
}

func openTouchStage(t *testing.T, app func(cx *core.Scope, s *touchStage) []core.Node) *touchStage {
	t.Helper()
	s := &touchStage{t: t}
	o, scene := &touchScenes, len(touchScenes.scenes)
	o.scenes = append(o.scenes, func(cx *core.Scope) []core.Node { return app(cx, s) })
	if o.surface == nil {
		surface, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
			shown := core.NewSignal(cx, scene)
			o.show = func(scene int) { cx.Post(func() { shown.Set(scene) }) }
			return core.Each(func() []int { return []int{shown.Get()} }, func(scene int) int { return scene },
				func(cx *core.Scope, scene func() int, _ func() int) core.Node {
					return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: o.scenes[scene()](cx)}
				})
		}, testhost.Options{})
		if err != nil {
			t.Fatal(err)
		}
		o.surface = surface.(*testSurface)
	} else {
		o.show(scene)
	}
	s.s = o.surface
	s.wait(500 * time.Millisecond)
	s.take()
	return s
}

func (s *touchStage) say(what string) { s.mu.Lock(); s.all = append(s.all, what); s.mu.Unlock() }

func (s *touchStage) press(what string) func(core.PressEvent) {
	return func(core.PressEvent) { s.say(what) }
}

func (s *touchStage) take() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := s.all
	s.all = nil
	return all
}

func (s *touchStage) wait(d time.Duration) { time.Sleep(d); s.s.Sync() }

func (s *touchStage) motion(op map[string]any, at ...pointer) {
	s.t.Helper()
	op["op"], op["pointers"] = "motion", at
	if err := s.s.do(op); err != nil {
		s.t.Fatal(err)
	}
	s.s.Sync()
}

func (s *touchStage) touch(action int, at ...pointer) {
	s.t.Helper()
	index := 0
	if action == actionPointerDown || action == actionPointerUp {
		index = len(at) - 1
	}
	s.motion(map[string]any{"action": action, "index": index}, at...)
	time.Sleep(20 * time.Millisecond)
}

func (s *touchStage) tap(x, y driver.Points) {
	s.t.Helper()
	s.touch(actionDown, pointer{0, x, y})
	s.touch(actionUp, pointer{0, x, y})
	s.wait(150 * time.Millisecond)
}

// drag moves a finger from x, y by dx, dy in eight steps.
func (s *touchStage) drag(x, y, dx, dy driver.Points) {
	s.t.Helper()
	s.touch(actionDown, pointer{0, x, y})
	for i := range 8 {
		part := driver.Points(i+1) / 8
		s.touch(actionMove, pointer{0, x + dx*part, y + dy*part})
	}
	s.wait(200 * time.Millisecond)
	s.touch(actionUp, pointer{0, x + dx, y + dy})
	s.wait(300 * time.Millisecond)
}

func (s *touchStage) want(want ...string) {
	s.t.Helper()
	if got := s.take(); !slices.Equal(got, want) {
		s.t.Errorf("heard %q, want %q", got, want)
	}
}

func boxAt(x, y, w, h core.Points) core.Style {
	return core.Style{Position: core.Absolute, Left: core.Pt(x), Top: core.Pt(y), Width: core.Pt(w), Height: core.Pt(h)}
}

func TestTouchRoutingOcclusion(t *testing.T) {
	covers := map[string]core.Node{
		"view":     core.View{Style: boxAt(0, 100, 200, 200)},
		"text":     core.View{Style: boxAt(0, 100, 200, 200), PointerEvents: core.PointerEventsBoxNone, Children: []core.Node{core.Text{Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)}, Content: "label"}}},
		"disabled": core.View{Style: boxAt(0, 100, 200, 200), Disabled: func() bool { return true }, OnPress: func(core.PressEvent) {}},
		"overlay":  core.Overlay{Style: boxAt(0, 100, 200, 200)},
		"scroll":   core.Scroll{Style: boxAt(0, 100, 200, 200), Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(100)}}}},
		"still":    core.Scroll{Style: boxAt(0, 100, 200, 200), Behavior: core.ScrollBehavior{NoScroll: true}, Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(1000)}}}},
	}
	for name, cover := range covers {
		t.Run(name, func(t *testing.T) {
			s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
				return []core.Node{core.View{Style: boxAt(0, 100, 300, 300), OnPress: s.press("behind")}, cover}
			})
			s.tap(100, 200)
			s.want()
			s.tap(250, 350)
			s.want("behind")
		})
	}
	t.Run("transparent", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			st := boxAt(0, 100, 200, 200)
			st.Opacity = core.Alpha(0)
			return []core.Node{core.View{Style: boxAt(0, 100, 300, 300), OnPress: s.press("behind")}, core.View{Style: st, OnPress: s.press("transparent")}}
		})
		s.tap(100, 200)
		s.want("behind")
	})
	t.Run("popover", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{base.Popover{Style: boxAt(100, 100, 100, 40), Label: "Open", Offset: 8,
				OnOpenChange: func(open bool, why base.Reason) { s.say(fmt.Sprint(open, " ", why)) },
				PopupStyle:   core.Style{Width: core.Pt(200), Height: core.Pt(100)},
				Children:     []core.Node{core.Text{Content: "Some words"}}}}
		})
		s.tap(150, 120)
		s.want("true triggerPress")
		s.tap(150, 158)
		s.tap(150, 210)
		s.want()
		s.tap(20, 500)
		s.want("false pressOutside")
	})
	t.Run("bar", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{
				core.Scroll{Style: boxAt(0, 0, 360, 640), OnScroll: func(core.ScrollEvent) { s.say("scroll") }, Children: []core.Node{
					core.View{Style: core.Style{Height: core.Pt(3000)}, OnPress: s.press("row")}}},
				core.View{Style: boxAt(0, 500, 360, 80), Children: []core.Node{core.View{Style: boxAt(10, 10, 60, 60), OnPress: s.press("tab")}}}}
		})
		s.tap(40, 540)
		s.want("tab")
		s.tap(200, 540)
		s.want()
		s.drag(200, 550, 0, -40)
		s.want()
		s.drag(200, 400, 0, -120)
		if got := s.take(); len(got) == 0 || got[0] != "scroll" || slices.Contains(got, "row") {
			t.Errorf("a drag over the list told %q", got)
		}
	})
}

// Presses, drags and pans go on working through plain views, texts and scroll views inside what hears them.
func TestTouchRoutingThroughPlainViews(t *testing.T) {
	plain := func(kids ...core.Node) core.Node {
		return core.View{Style: core.Style{Padding: core.All(10)}, Children: kids}
	}
	words := core.Text{Style: core.Style{Height: core.Pt(60)}, Content: "Some words"}
	t.Run("scroll", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.Scroll{Style: boxAt(0, 100, 300, 400), OnScroll: func(core.ScrollEvent) { s.say("scroll") },
				Children: []core.Node{plain(plain(words)), core.View{Style: core.Style{Height: core.Pt(2000)}}}}}
		})
		s.drag(50, 150, 0, -40)
		if got := slices.Compact(s.take()); !slices.Equal(got, []string{"scroll"}) {
			t.Errorf("a drag from a text told %q", got)
		}
		s.drag(50, 400, 0, -120)
		if got := slices.Compact(s.take()); !slices.Equal(got, []string{"scroll"}) {
			t.Errorf("a drag from a plain view told %q", got)
		}
	})
	t.Run("pressable", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.View{Style: boxAt(0, 100, 300, 300), OnPress: s.press("press"), OnLongPress: s.press("long"),
				Children: []core.Node{plain(plain(words)), core.View{Style: boxAt(0, 200, 300, 100)}}}}
		})
		s.tap(50, 150)
		s.want("press")
		s.tap(50, 350)
		s.want("press")
		s.touch(actionDown, pointer{0, 50, 150})
		s.wait(900 * time.Millisecond)
		s.touch(actionUp, pointer{0, 50, 150})
		s.want("long")
	})
	t.Run("list row", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.Scroll{Style: boxAt(0, 100, 300, 400), OnScroll: func(core.ScrollEvent) { s.say("scroll") },
				Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(2000)}, OnPress: s.press("row"), Children: []core.Node{plain(plain(words))}}}}}
		})
		s.tap(50, 150)
		s.want("row")
		s.drag(50, 160, 0, -50)
		if got := slices.Compact(s.take()); !slices.Equal(got, []string{"scroll"}) {
			t.Errorf("a drag on a row told %q", got)
		}
	})
	t.Run("pan", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.View{Style: boxAt(0, 100, 300, 300), OnPan: func(e core.PanEvent) { s.say(fmt.Sprint("pan ", e.Phase)) },
				Children: []core.Node{plain(plain(words))}}}
		})
		s.drag(50, 150, 80, 0)
		if got := slices.Compact(s.take()); !slices.Equal(got, []string{"pan 1", "pan 2", "pan 3"}) {
			t.Errorf("a pan from a text told %q", got)
		}
	})
	t.Run("pressable in a pan", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.View{Style: boxAt(0, 100, 300, 300), OnPress: s.press("press"), Children: []core.Node{
				core.Scroll{Style: core.Style{Height: core.Pt(200)}, Children: []core.Node{plain(words)}}}}}
		})
		s.tap(50, 380)
		s.want("press")
	})
}

// What the press of a view says as fingers land, move, hold and lift.
func TestTouchRoutingPresses(t *testing.T) {
	t.Run("press", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.View{Style: boxAt(20, 100, 100, 40), OnPress: s.press("press"), OnPressDown: s.press("down"), OnPressUp: s.press("up")}}
		})
		s.tap(50, 120)
		s.want("down", "up", "press")
	})
	t.Run("scrolled away", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.Scroll{Style: boxAt(0, 0, 360, 560), Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(3000)},
				OnPress: s.press("press"), OnPressDown: s.press("down"), OnPressUp: s.press("up"), OnLongPress: s.press("long")}}}}
		})
		s.drag(100, 400, 0, -80)
		s.wait(700 * time.Millisecond)
		s.want("down", "up")
	})
	t.Run("removed", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			gone := core.NewSignal(cx, false)
			return []core.Node{core.Show{When: func() bool { return !gone.Get() }, Then: func(cx *core.Scope) core.Node {
				return core.View{Style: boxAt(100, 100, 40, 40), HitSlop: core.All(20),
					OnPressDown: func(core.PressEvent) { s.say("down"); gone.Set(true) }, OnPress: s.press("gone")}
			}}, core.View{Style: boxAt(100, 300, 40, 40), OnPress: s.press("other")}}
		})
		s.touch(actionDown, pointer{0, 145, 120})
		s.touch(actionMove, pointer{0, 146, 120})
		s.touch(actionUp, pointer{0, 146, 120})
		s.tap(120, 320)
		s.want("down", "other")
	})
	t.Run("dialog", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.View{Style: boxAt(0, 0, 360, 600), OnPress: s.press("behind")},
				base.Dialog{DefaultOpen: true, BackdropStyle: core.Style{Background: core.RGB(0x808080)},
					OnOpenChange: func(open bool, why base.Reason) { s.say(fmt.Sprint(open, " ", why)) },
					PopupStyle:   core.Style{Width: core.Pt(300), Height: core.Pt(500)},
					Children:     []core.Node{core.Text{Content: "Some words"}}}}
		})
		s.wait(500 * time.Millisecond)
		s.tap(180, 330)
		s.want()
		s.tap(12, 330) // beside the popup
		s.want("false backdropPress")
	})
}

// A view disabled under the finger hears its press end, and nothing of it is left once it is enabled again.
func TestTouchRoutingDisabledMidPress(t *testing.T) {
	s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
		off := core.NewSignal(cx, false)
		st := boxAt(100, 100, 40, 40)
		st.Active = &core.Style{Width: core.Pt(77)}
		return []core.Node{
			core.View{Style: st, Disabled: off.Get, DelayLongPress: time.Second, OnLongPress: s.press("long"), OnPress: s.press("press"), OnPressUp: s.press("up"),
				OnPressDown: func(core.PressEvent) { s.say("down"); off.Set(true) },
				OnLayout:    func(b core.Bounds) { s.say(fmt.Sprint("width ", b.Size.Width)) }},
			core.View{Style: boxAt(100, 300, 40, 40), OnPress: func(core.PressEvent) { off.Set(false) }}}
	})
	s.touch(actionDown, pointer{0, 120, 120})
	s.wait(200 * time.Millisecond)
	s.touch(actionUp, pointer{0, 120, 120})
	s.tap(120, 320)
	s.wait(1500 * time.Millisecond)
	got := s.take()
	width := ""
	for _, what := range got {
		if strings.HasPrefix(what, "width") {
			width = what
		}
	}
	got = slices.DeleteFunc(got, func(what string) bool { return strings.HasPrefix(what, "width") })
	if !slices.Equal(got, []string{"down", "up"}) || width == "width 77" {
		t.Errorf("heard %q and was left at %q", got, width)
	}
}

func TestTouchRoutingHitSlop(t *testing.T) {
	for name, c := range map[string]struct {
		out, move driver.Points
		want      []string
	}{
		"near": {out: 4, want: []string{"press"}}, "far": {out: 16, want: []string{"press"}},
		"far, trembling":  {out: 16, move: 1, want: []string{"press"}},
		"moved out of it": {out: 16, move: 100},
	} {
		t.Run(name, func(t *testing.T) {
			s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
				return []core.Node{core.View{Style: boxAt(100, 100, 40, 40), HitSlop: core.All(24), OnPress: s.press("press")}}
			})
			x := 140 + c.out
			s.touch(actionDown, pointer{0, x, 120})
			if c.move != 0 {
				s.touch(actionMove, pointer{0, x + c.move, 120})
			}
			s.touch(actionUp, pointer{0, x + c.move, 120})
			s.wait(150 * time.Millisecond)
			s.want(c.want...)
		})
	}
	t.Run("long press", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.View{Style: boxAt(100, 100, 40, 40), HitSlop: core.All(24), OnPress: s.press("press"), OnLongPress: s.press("long")}}
		})
		s.touch(actionDown, pointer{0, 156, 120})
		s.touch(actionMove, pointer{0, 157, 120})
		s.wait(900 * time.Millisecond)
		s.touch(actionUp, pointer{0, 157, 120})
		s.wait(150 * time.Millisecond)
		s.want("long")
	})
	for name, x := range map[string]driver.Points{"second finger inside": 220, "second finger in the slop": 250} {
		t.Run(name, func(t *testing.T) {
			s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
				return []core.Node{core.View{Style: boxAt(100, 100, 40, 40), OnPress: s.press("a")},
					core.View{Style: boxAt(200, 100, 40, 40), HitSlop: core.All(20), OnPress: s.press("b")}}
			})
			first := pointer{0, 120, 120}
			s.touch(actionDown, first)
			s.touch(actionPointerDown, first, pointer{1, x, 120})
			s.touch(actionPointerUp, first, pointer{1, x, 120})
			s.touch(actionUp, first)
			s.wait(150 * time.Millisecond)
			s.want("b", "a")
		})
	}
}

// Fingers in slops and in bounds are followed apart, in whatever order they land and lift.
func TestTouchRoutingFingers(t *testing.T) {
	s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
		button := func(name string, x core.Points) core.Node {
			return core.View{Style: boxAt(x, 100, 40, 40), HitSlop: core.All(24), OnPress: s.press(name), OnPressDown: s.press(name + " down"), OnPressUp: s.press(name + " up")}
		}
		return []core.Node{button("a", 50), button("b", 150), button("c", 250)}
	})
	a, b, c := pointer{0, 105, 120}, pointer{1, 205, 120}, pointer{2, 270, 120}
	s.touch(actionDown, a)
	s.touch(actionPointerDown, a, b)
	s.touch(actionPointerDown, a, b, c)
	s.touch(actionMove, a, b, c)
	s.touch(actionPointerUp, a, b, c)
	s.touch(actionPointerUp, a, b)
	s.touch(actionUp, a)
	s.wait(150 * time.Millisecond)
	s.want("a down", "b down", "c down", "c up", "c", "b up", "b", "a up", "a")
	a.X, c.X = 105, 70 // both on the first button, one in its slop and one in its bounds
	s.touch(actionDown, a)
	s.touch(actionPointerDown, a, c)
	s.touch(actionPointerUp, a, c)
	s.touch(actionUp, a)
	s.wait(150 * time.Millisecond)
	s.want("a down", "a up", "a")
}

func TestTouchRoutingPans(t *testing.T) {
	pan := func(s *touchStage) func(core.PanEvent) {
		return func(e core.PanEvent) { s.say(fmt.Sprint("pan ", e.Phase)) }
	}
	t.Run("overflowing twice", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.Scroll{Style: boxAt(0, 0, 360, 640), OnScroll: func(core.ScrollEvent) { s.say("scroll") }, Children: []core.Node{
				core.View{Style: core.Style{Height: core.Pt(3000)}, Children: []core.Node{
					core.View{Style: boxAt(20, 300, 50, 20), Children: []core.Node{core.View{Style: boxAt(100, 0, 100, 100), OnPan: pan(s)}}}}}}}}
		})
		for range 2 {
			s.drag(170, 350, 0, -80)
			if got := slices.Compact(s.take()); !slices.Equal(got, []string{"pan 1", "pan 2", "pan 3"}) {
				t.Errorf("heard %q", got)
			}
		}
	})
	t.Run("from a child's slop", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.View{Style: boxAt(0, 100, 300, 300), OnPan: pan(s), Children: []core.Node{
				core.View{Style: boxAt(100, 100, 40, 40), HitSlop: core.All(24), OnPress: s.press("press"), OnPressUp: s.press("up")}}}}
		})
		s.drag(155, 220, -80, 0)
		if got := slices.Compact(s.take()); !slices.Equal(got, []string{"up", "pan 1", "pan 2", "pan 3"}) && !slices.Equal(got, []string{"pan 1", "up", "pan 2", "pan 3"}) {
			t.Errorf("heard %q", got)
		}
		s.tap(155, 220)
		s.want("up", "press")
	})
	t.Run("box-none", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			return []core.Node{core.View{Style: boxAt(0, 100, 300, 300), OnPress: s.press("behind")},
				core.View{Style: boxAt(0, 100, 300, 300), PointerEvents: core.PointerEventsBoxNone, OnPan: pan(s),
					Children: []core.Node{core.View{Style: boxAt(0, 200, 300, 100)}}}}
		})
		s.drag(100, 200, 40, 0)
		if got := s.take(); slices.ContainsFunc(got, func(what string) bool { return strings.HasPrefix(what, "pan") }) {
			t.Errorf("its empty area told %q", got)
		}
		s.drag(100, 350, 60, 0)
		if got := slices.Compact(s.take()); !slices.Equal(got, []string{"pan 1", "pan 2", "pan 3"}) {
			t.Errorf("its child told %q", got)
		}
	})
}

func TestTouchRoutingPressOutside(t *testing.T) {
	for name, c := range map[string]struct {
		st   core.Transform
		x, y driver.Points
		want []string
	}{
		"in the doubled box":      {st: core.Transform{Scale: 2}, x: 190, y: 290},
		"beside the halved box":   {st: core.Transform{Scale: 0.5}, x: 190, y: 290, want: []string{"outside"}},
		"in the turned box":       {st: core.Transform{Rotate: 45}, x: 150, y: 315},
		"beside the turned box":   {st: core.Transform{Rotate: 45}, x: 192, y: 292, want: []string{"outside"}},
		"beside the squeezed box": {st: core.Transform{ScaleX: 0.5}, x: 190, y: 250, want: []string{"outside"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
				st := boxAt(100, 200, 100, 100)
				st.Transform = c.st
				return []core.Node{core.Overlay{Style: st, OnPressOutside: func(core.Point) { s.say("outside") }}}
			})
			s.tap(c.x, c.y)
			s.want(c.want...)
		})
	}
}

func TestTouchRoutingMouse(t *testing.T) {
	const primary, secondary, middle = 1, 2, 4
	for name, c := range map[string]struct {
		button int
		want   []string
	}{"primary": {primary, []string{"down", "up", "press"}}, "secondary": {secondary, nil}, "middle": {middle, nil}} {
		t.Run(name, func(t *testing.T) {
			s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
				return []core.Node{core.View{Style: boxAt(0, 100, 300, 300), OnPress: s.press("press"), OnPressDown: s.press("down"), OnPressUp: s.press("up")}}
			})
			s.motion(map[string]any{"action": actionDown, "buttons": c.button, "mouse": true}, pointer{0, 100, 200})
			s.wait(50 * time.Millisecond)
			s.motion(map[string]any{"action": actionUp, "mouse": true}, pointer{0, 100, 200})
			s.wait(150 * time.Millisecond)
			s.want(c.want...)
		})
	}
	t.Run("hover past a clip path", func(t *testing.T) {
		s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
			st := boxAt(0, 100, 200, 200)
			st.ClipPath = &core.ClipInset{Left: core.Pt(100)}
			return []core.Node{core.View{Style: boxAt(0, 100, 200, 200), OnMouseEnter: func(core.MouseEvent) { s.say("behind") }},
				core.View{Style: st, OnMouseEnter: func(core.MouseEvent) { s.say("clipped") }}}
		})
		s.motion(map[string]any{"action": actionHoverEnter, "mouse": true}, pointer{0, 50, 150})
		s.motion(map[string]any{"action": actionHoverMove, "mouse": true}, pointer{0, 51, 150})
		s.wait(100 * time.Millisecond)
		s.want("behind")
	})
}

// A scroll view hands the presses it takes to the view around it, which hears them as one with no scroll view does.
func TestTouchRoutingScrollPresses(t *testing.T) {
	const primary, secondary, middle = 1, 2, 4
	hears := func(s *touchStage, st core.Style, off func() bool, kids ...core.Node) core.View {
		return core.View{Style: st, Disabled: off, OnPressDown: s.press("down"), OnPressUp: s.press("up"), OnLongPress: s.press("long"),
			OnPress: func(e core.PressEvent) { s.say(fmt.Sprint("press ", e.Clicks)) }, Children: kids}
	}
	layouts := map[string]func(s *touchStage, off func() bool) core.Node{
		"view": func(s *touchStage, off func() bool) core.Node { return hears(s, boxAt(0, 100, 300, 300), off) },
		"scroll in a view": func(s *touchStage, off func() bool) core.Node {
			return hears(s, boxAt(0, 100, 300, 300), off, core.Scroll{Style: core.Style{Height: core.Pt(300)}})
		},
	}
	at := pointer{0, 100, 250}
	for name, layout := range layouts {
		t.Run(name, func(t *testing.T) {
			s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node { return []core.Node{layout(s, nil)} })
			click := func(button int, after, hold time.Duration) {
				t.Helper()
				down := map[string]any{"action": actionDown, "buttons": button, "mouse": true}
				if after > 0 {
					down["after"] = after.Milliseconds()
				}
				s.motion(down, at)
				if hold > 0 {
					s.wait(hold)
				}
				up := map[string]any{"action": actionUp, "mouse": true}
				if hold == 0 {
					up["after"] = 20
				}
				s.motion(up, at)
			}
			for _, c := range []struct {
				button      int
				click, hold []string
			}{
				{primary, []string{"down", "up", "press 1"}, []string{"down", "long", "up"}},
				{secondary, nil, nil}, {middle, nil, nil},
			} {
				click(c.button, 0, 0)
				s.wait(500 * time.Millisecond)
				s.want(c.click...)
				click(c.button, 0, 900*time.Millisecond)
				s.wait(500 * time.Millisecond)
				s.want(c.hold...)
			}
			click(primary, 0, 0)
			click(middle, 50*time.Millisecond, 0)
			click(primary, 50*time.Millisecond, 0)
			s.wait(150 * time.Millisecond)
			s.want("down", "up", "press 1", "down", "up", "press 2")
		})
		t.Run(name+", disabled", func(t *testing.T) {
			s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
				around := core.View{Style: boxAt(0, 0, 360, 600), OnPress: s.press("around"), Children: []core.Node{layout(s, func() bool { return true })}}
				return []core.Node{around}
			})
			s.tap(100, 250)
			s.want()
		})
		t.Run(name+", disabled mid-press", func(t *testing.T) {
			var disable func()
			s := openTouchStage(t, func(cx *core.Scope, s *touchStage) []core.Node {
				off := core.NewSignal(cx, false)
				disable = func() { cx.Post(func() { off.Set(true) }) }
				return []core.Node{layout(s, off.Get)}
			})
			s.touch(actionDown, at)
			s.wait(200 * time.Millisecond)
			disable()
			s.wait(900 * time.Millisecond)
			s.touch(actionUp, at)
			s.wait(150 * time.Millisecond)
			s.want("down", "up")
		})
	}
}

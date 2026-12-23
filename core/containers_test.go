package core

import (
	"slices"
	"testing"
	"time"
)

// inContainer is twEnv inside containers of these content widths, by
// name ("" the nearest).
func inContainer(widths map[string]Points) classEnv {
	e := twEnv()
	e.container = func(name string) (Points, bool) {
		w, ok := widths[name]
		return w, ok
	}
	return e
}

func TestContainerQueryClasses(t *testing.T) {
	l := defaultTailwindTheme().parse("@container @container/side p-1")
	if !slices.Equal(l.containers, []string{"", "side"}) || l.container || len(l.unknown) > 0 {
		t.Fatalf("containers %q, reads %v, unknown %q", l.containers, l.container, l.unknown)
	}
	if l := defaultTailwindTheme().parse("@md:p-4"); !l.container {
		t.Error("@md: reads no container")
	}
	pad := func(classes string, env classEnv) Points { return styled(t, classes, env).Padding.Left }
	at := func(w Points) classEnv { return inContainer(map[string]Points{"": w}) }
	// @md is 28rem: 448 points.
	want(t, "@md: wide", pad("p-1 @md:p-4", at(448)), 16)
	want(t, "@md: narrow", pad("p-1 @md:p-4", at(447)), 4)
	want(t, "@min-md:", pad("p-1 @min-md:p-4", at(500)), 16)
	want(t, "@max-md: narrow", pad("p-1 @max-md:p-2", at(447)), 8)
	want(t, "@max-md: wide", pad("p-1 @max-md:p-2", at(448)), 4)
	want(t, "@[480px]:", pad("p-1 @[480px]:p-4", at(480)), 16)
	want(t, "@[480px]: narrow", pad("p-1 @[480px]:p-4", at(479)), 4)
	want(t, "@[30rem]:", pad("p-1 @[30rem]:p-4", at(480)), 16)
	want(t, "@max-[480px]:", pad("p-1 @max-[480px]:p-2", at(300)), 8)
	want(t, "@sm:@max-lg:", pad("p-1 @sm:@max-lg:p-2", at(400)), 8)
	want(t, "@sm:@max-lg: past", pad("p-1 @sm:@max-lg:p-2", at(600)), 4)
	// Without a container, as in CSS, no query holds, @max-* neither.
	want(t, "no container", pad("p-1 @max-md:p-2 @[0px]:p-3", twEnv()), 4)
	want(t, "none around", pad("p-1 @max-md:p-2", inContainer(nil)), 4)
	// A named query reads that container, whatever is nearer.
	side := inContainer(map[string]Points{"": 1000, "side": 200})
	want(t, "named", pad("p-1 @md/side:p-4 @max-md/side:p-2", side), 8)
	want(t, "arbitrary named", pad("p-1 @[100px]/side:p-4", side), 16)
	want(t, "unnamed", pad("p-1 @md:p-4", side), 16)
	// Never the window: a phone's window in a wide container.
	want(t, "not the window", pad("p-1 @2xl:p-4 md:p-2", at(800)), 16)
	if u := unknownOf(defaultTailwindTheme(), "@huge:p-1 @md/:p-1 @md/a:@max-lg/b:p-1 @:p-1 @max-:p-1 @[wide]:p-1 @container:p-1"); len(u) != 7 {
		t.Errorf("unknown %q", u)
	}
}

func TestContainerQueriesSortAfterBreakpoints(t *testing.T) {
	env := inContainer(map[string]Points{"": 500})
	env.window = Size{Width: 1024, Height: 800}
	pad := func(classes string) Points { return styled(t, classes, env).Padding.Left }
	want(t, "@md: md:", pad("@md:p-4 md:p-2"), 16)
	want(t, "@max-lg: lg:", pad("@max-lg:p-4 lg:p-2"), 16)
	want(t, "@sm: @md:", pad("@md:p-4 @sm:p-2"), 16)
	want(t, "@max-lg: @max-xl:", pad("@max-lg:p-4 @max-xl:p-2"), 16)
	want(t, "@max-*: @*:", pad("@sm:p-4 @max-xl:p-2"), 16)
	want(t, "dark: after @md:", styled(t, "dark:p-2 @md:p-4", func() classEnv { e := env; e.dark = true; return e }()).Padding.Left, 8)
}

// A view styles itself by the width its container gives it, in the same
// commit as its container's layout and again when that width changes.
func TestContainerQueriesFollowTheContainersWidth(t *testing.T) {
	var split *Signal[bool]
	h := newHost(t, Size{Width: 600, Height: 400}, func(cx *Scope) Node {
		split = NewSignal(cx, false)
		return View{Class: "flex-row", Children: []Node{
			View{TestID: "main", Class: "@container flex-1 px-4", Children: []Node{
				View{TestID: "card", Class: "h-4 p-1 @md:p-4 @max-sm:p-2"},
				View{TestID: "aside", Class: "@container/side", Children: []Node{
					View{TestID: "nested", Class: "h-4 p-1 @md:p-3 @md/side:p-5"},
				}},
			}},
			Show{When: split.Get, Then: func(*Scope) Node { return View{Class: "w-[300px]"} }},
		}}
	})
	check := func(what string, card, nested Points) {
		t.Helper()
		if got := h.find("card").style.Padding.Left; got != card {
			t.Errorf("%s: card padding %v, want %v", what, got, card)
		}
		if got := h.find("nested").style.Padding.Left; got != nested {
			t.Errorf("%s: nested padding %v, want %v", what, got, nested)
		}
	}
	h.commit()
	// main's content: 600 - 32 = 568, past @md (448); aside's as wide.
	check("wide", 16, 20)
	if b := h.commit(); len(b.Items) != 0 {
		t.Errorf("a settled container commits %d items", len(b.Items))
	}
	split.Set(true)
	h.commit()
	// 300 - 32 = 268: under @md and @sm (384).
	check("split", 8, 4)
	split.Set(false)
	h.commit()
	check("joined", 16, 20)
	h.tree.Resize(Size{Width: 460, Height: 400}, Geometry{})
	h.commit()
	// 428: under @md, past @sm.
	check("narrow window", 4, 4)
}

// A view inserted into a container after it was laid out resolves for
// its width at once.
func TestContainerQueriesOfInsertedViews(t *testing.T) {
	var more *Signal[bool]
	h := newHost(t, Size{Width: 600, Height: 400}, func(cx *Scope) Node {
		more = NewSignal(cx, false)
		return View{Class: "@container", Children: []Node{
			Show{When: more.Get, Then: func(*Scope) Node {
				return View{Children: []Node{View{TestID: "late", Class: "h-4 p-1 @md:p-4"}}}
			}},
		}}
	})
	h.commit()
	more.Set(true)
	h.commit()
	if got := h.find("late").style.Padding.Left; got != 16 {
		t.Errorf("inserted view's padding %v, want 16", got)
	}
}

// A container as wide as its content, which its own queries resize,
// keeps its last resolve rather than looping.
func TestContainerQueriesStopACycle(t *testing.T) {
	h := newHost(t, Size{Width: 800, Height: 400}, func(cx *Scope) Node {
		return View{Class: "items-start", Children: []Node{
			View{TestID: "fit", Class: "@container", Children: []Node{
				View{TestID: "inner", Class: "h-4 w-[500px] @md:w-[100px]"},
			}},
		}}
	})
	h.commit()
	w := h.find("inner").frame.Size.Width
	if w != 500 && w != 100 {
		t.Fatalf("inner width %v", w)
	}
	if b := h.commit(); len(b.Items) != 0 {
		t.Errorf("a stuck container commits %d items", len(b.Items))
	}
	if c := h.tree.containers[h.find("fit")]; c == nil || !c.isStuck {
		t.Errorf("the container is not stuck: %+v", c)
	}
}

// Resizing a container within the same breakpoint must not restyle its
// container-query readers, run extra layout passes, or re-arm OnTransitionEnd
// into a commit loop.
func TestContainerQueryResizeWithinBreakpointDoesNotRearmTransitionEnd(t *testing.T) {
	var width *Signal[Points]
	ended := 0
	h := newHost(t, Size{Width: 600, Height: 400}, func(cx *Scope) Node {
		width = NewSignal(cx, Points(520))
		return View{Class: "items-start", Children: []Node{
			View{
				TestID: "box",
				Class:  "@container",
				StyleFunc: func() Style {
					return Style{Width: Pt(width.Get())}
				},
				Children: []Node{
					View{
						TestID: "reader",
						Class:  "h-4 p-1 @md:p-4",
						OnTransitionEnd: func() {
							ended++
							// Simulate a transition-end handler that updates sibling/container
							// width within the same @md breakpoint. Without the no-op restyle
							// guard in restyleContainerReader, this re-arms OnTransitionEnd
							// on every commit and spins indefinitely.
							if ended < 20 {
								width.Set(520 - Points(ended))
							}
						},
					},
				},
			},
		}}
	})
	h.commit()
	if got := h.find("reader").style.Padding.Left; got != 16 {
		t.Fatalf("initial reader padding = %v, want 16", got)
	}
	h.clock.Advance(time.Second)
	h.drain()
	if ended != 0 {
		t.Fatalf("OnTransitionEnd fired %d times on initial settled mount, want 0", ended)
	}
	// Resize container within the same @md (>= 448pt) breakpoint.
	// Disable checkCommits momentarily to count only real layout runs.
	h.tree.rt.checkCommits = false
	width.Set(500)
	h.commit()
	if h.tree.layoutRuns != 1 {
		t.Errorf("layoutRuns = %d for in-breakpoint resize, want 1", h.tree.layoutRuns)
	}
	h.tree.rt.checkCommits = true
	h.clock.Advance(time.Second)
	h.drain()
	if ended != 0 {
		t.Fatalf("OnTransitionEnd fired %d times after in-breakpoint resize, want 0", ended)
	}
	// Crossing below @md (448pt) must still restyle and fire OnTransitionEnd once.
	width.Set(400)
	h.commit()
	if got := h.find("reader").style.Padding.Left; got != 4 {
		t.Fatalf("narrow reader padding = %v, want 4", got)
	}
	h.clock.Advance(time.Second)
	h.drain()
	if ended != 1 {
		t.Fatalf("OnTransitionEnd fired %d times after crossing breakpoint, want 1", ended)
	}
}

// Rapid open/close cycling of overlays and DisplayNone tabs inside a container
// with container-query readers and spacing classes converges cleanly without
// leaving stale reader entries or un-settled commits.
func TestContainerQueryOverlayAndTabCyclingConverges(t *testing.T) {
	var tab *Signal[int]
	var open *Signal[bool]
	h := newHost(t, Size{Width: 600, Height: 400}, func(cx *Scope) Node {
		tab = NewSignal(cx, 0)
		open = NewSignal(cx, false)
		return View{Class: "@container flex-1", Children: []Node{
			View{
				Class: "space-y-2 @md:space-y-4",
				StyleFunc: func() Style {
					if tab.Get() != 0 {
						return Style{Display: DisplayNone}
					}
					return Style{}
				},
				Children: []Node{
					View{TestID: "tab0", Class: "h-4 p-1 @md:p-4"},
					View{Class: "h-4"},
				},
			},
			View{
				Class: "@container/panel",
				StyleFunc: func() Style {
					if tab.Get() != 1 {
						return Style{Display: DisplayNone}
					}
					return Style{}
				},
				Children: []Node{
					View{TestID: "tab1", Class: "h-4 p-1 @md/panel:p-3"},
				},
			},
			Show{When: open.Get, Then: func(*Scope) Node {
				return Overlay{
					Class: "@container/ov",
					Children: []Node{
						View{TestID: "ov-body", Class: "h-4 p-1 @md:p-4 @sm/ov:p-2"},
					},
				}
			}},
		}}
	})
	h.commit()
	for i := range 20 {
		tab.Set(i % 2)
		open.Set(i%2 == 0)
		h.commit()
		if len(h.tree.containerReaders) != 0 {
			t.Fatalf("cycle %d: %d containerReaders left queued after commit", i, len(h.tree.containerReaders))
		}
		if b := h.commit(); len(b.Items) != 0 {
			t.Fatalf("cycle %d: settled tree emitted %d items on second commit", i, len(b.Items))
		}
	}
}

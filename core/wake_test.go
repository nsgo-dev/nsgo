package core

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSystemWakesReactiveAndIndependentOfLifecycle(t *testing.T) {
	var root *Scope
	var showObserver *Signal[bool]
	var rootCounts, childCounts []int
	var lifecycles []Lifecycle

	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		root = cx
		showObserver = NewSignal(cx, true)
		cx.Effect(func() {
			rootCounts = append(rootCounts, cx.Env().SystemWakes())
		})
		cx.Effect(func() {
			lifecycles = append(lifecycles, cx.Env().Lifecycle())
		})
		return Show{
			When: showObserver.Get,
			Then: func(cx *Scope) Node {
				cx.Effect(func() {
					childCounts = append(childCounts, cx.Env().SystemWakes())
				})
				return View{}
			},
		}
	})
	h.commit()

	if !slices.Equal(rootCounts, []int{0}) || !slices.Equal(childCounts, []int{0}) {
		t.Fatalf("initial counts: root=%v child=%v, want [0] and [0]", rootCounts, childCounts)
	}
	if !slices.Equal(lifecycles, []Lifecycle{LifecycleActive}) {
		t.Fatalf("initial lifecycles = %v, want [active]", lifecycles)
	}

	// Non-wake lifecycle and window state transitions do not advance SystemWakes.
	h.tree.SetEnvironment(Environment{Lifecycle: LifecycleInactive})
	h.tree.SetEnvironment(Environment{Lifecycle: LifecycleBackground, Minimized: true})
	h.tree.SetEnvironment(Environment{Lifecycle: LifecycleActive, Minimized: false})
	h.commit()
	if !slices.Equal(rootCounts, []int{0}) || !slices.Equal(childCounts, []int{0}) {
		t.Fatalf("lifecycle changes altered wakes: root=%v child=%v", rootCounts, childCounts)
	}
	wantLC := []Lifecycle{LifecycleActive, LifecycleInactive, LifecycleBackground, LifecycleActive}
	if !slices.Equal(lifecycles, wantLC) {
		t.Fatalf("lifecycles = %v, want %v", lifecycles, wantLC)
	}

	// Two wake events while staying active advance the count to 2 without changing lifecycle.
	h.tree.Dispatch(driver.Event{Kind: driver.EventSystemWake})
	h.tree.Dispatch(driver.Event{Kind: driver.EventSystemWake})
	h.commit()
	if !slices.Equal(rootCounts, []int{0, 1, 2}) || !slices.Equal(childCounts, []int{0, 1, 2}) {
		t.Fatalf("after two wakes: root=%v child=%v, want [0 1 2]", rootCounts, childCounts)
	}
	if !slices.Equal(lifecycles, wantLC) {
		t.Fatalf("wakes altered lifecycles: %v, want %v", lifecycles, wantLC)
	}

	// Disposing the child scope stops further wake notifications to it while the root keeps observing.
	root.rt.run(root, func() { showObserver.Set(false) })
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventSystemWake})
	h.commit()
	if !slices.Equal(rootCounts, []int{0, 1, 2, 3}) {
		t.Fatalf("root counts after child disposal = %v, want [0 1 2 3]", rootCounts)
	}
	if !slices.Equal(childCounts, []int{0, 1, 2}) {
		t.Fatalf("disposed child received wake update: %v, want [0 1 2]", childCounts)
	}
}

func TestSystemWakesSharedAcrossWindows(t *testing.T) {
	var appWakes, winWakes []int
	h := newWindows(t, func(cx *Scope) {
		cx.Effect(func() {
			appWakes = append(appWakes, cx.Env().SystemWakes())
		})
		cx.OpenWindow(WindowOptions{Title: "Secondary"}, func(cx *Scope) Node {
			cx.Effect(func() {
				winWakes = append(winWakes, cx.Env().SystemWakes())
			})
			return View{}
		})
	})

	h.app.Dispatch(driver.Event{Kind: driver.EventSystemWake})
	h.commit()

	if !slices.Equal(appWakes, []int{0, 1}) || !slices.Equal(winWakes, []int{0, 1}) {
		t.Fatalf("shared wakes: app=%v win=%v, want [0 1] and [0 1]", appWakes, winWakes)
	}
}

package core

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func motionStack(t *testing.T, env Environment, animation ScreenAnimation) (*host, *Signal[bool], *[]string) {
	var pushed *Signal[bool]
	var events []string
	record := func(phase string) func(ScreenTransitionEvent) {
		return func(e ScreenTransitionEvent) {
			event := phase
			if e.Closing {
				event = "pop " + phase
			}
			events = append(events, event)
		}
	}
	hero := func(id string, x, width Points) View {
		return View{TestID: id, MatchID: "card", Style: Style{Position: Absolute, Left: Pt(x), Top: Pt(10), Width: Pt(width), Height: Pt(40)}}
	}
	h := newPhone(t, env, func(cx *Scope) Node {
		pushed = NewSignal(cx, false)
		return Stack{Style: Style{FlexGrow: 1}, Children: []Node{
			Screen{TestID: "main", Children: []Node{hero("source", 10, 80)}},
			Show{When: pushed.Get, Then: func(*Scope) Node {
				return Screen{TestID: "detail", Animation: animation, OnTransitionStart: record("start"), OnTransitionEnd: record("end"), OnGestureCancel: record("cancel"), Children: []Node{hero("destination", 50, 160)}}
			}},
		}}
	})
	h.commit()
	if len(events) != 0 {
		t.Fatalf("initial mount sent %v", events)
	}
	return h, pushed, &events
}

func finishPage(t *testing.T, h *host, b *driver.MountBatch) {
	t.Helper()
	for _, it := range b.Items {
		for _, op := range it.Animation() {
			if op.Kind == driver.AnimStart {
				h.tree.Dispatch(driver.Event{Kind: driver.EventAnimation, Count: op.ID, Finished: true})
				h.commit()
				return
			}
		}
	}
	t.Fatal("no page animation")
}

func TestScreenSharedMatchesMountedPagesBothWays(t *testing.T) {
	h, pushed, events := motionStack(t, Environment{OS: OSWindows}, ScreenShared)
	pushed.Set(true)
	b := h.commit()
	page, hero := h.find("detail"), h.find("destination")
	if page.anim == nil || page.anim.page == nil || page.anim.page.Opacity == nil || hero.anim == nil || hero.anim.page == nil || hero.anim.page.ScaleX == nil || hero.anim.page.TranslateX == nil {
		t.Fatal("missing page fade or matched view motion")
	}
	if !slices.Equal(*events, []string{"start"}) {
		t.Fatal(*events)
	}
	// Inspect what reaches the platform before the first frame advances.
	clock := driver.NewAnimator(func(driver.Event) {})
	for _, item := range b.Items {
		clock.Apply(item.Animation())
	}
	clock.Step(0)
	var first driver.AnimatedValues
	clock.Changed(func(id NodeID, values driver.AnimatedValues) {
		if id == hero.id {
			first = values
		}
	})
	if first.TranslateX != -80 || first.ScaleX != 0.5 || first.ScaleY != 1 {
		t.Fatalf("first frame does not match the source card: %+v", first)
	}
	finishPage(t, h, b)
	if page.anim.page != nil || hero.anim.page != nil || len(h.tree.pageMotions) != 0 {
		t.Fatal("animation bindings survived completion")
	}
	pushed.Set(false)
	b = h.commit()
	source := h.find("source")
	if source.anim == nil || source.anim.page == nil {
		t.Fatal("pop did not match the retained view")
	}
	finishPage(t, h, b)
	if !slices.Equal(*events, []string{"start", "end", "pop start", "pop end"}) {
		t.Fatal(*events)
	}
}

func TestScreenSharedInterruptedByPop(t *testing.T) {
	h, pushed, events := motionStack(t, Environment{OS: OSAndroid}, ScreenShared)
	pushed.Set(true)
	push := h.commit()
	pushed.Set(false)
	pop := h.commit()
	finishPage(t, h, push)
	if !slices.Equal(*events, []string{"start", "end", "pop start"}) || len(h.tree.pageMotions) != 1 {
		t.Fatalf("stale completion disturbed the pop: %v", *events)
	}
	finishPage(t, h, pop)
	if !slices.Equal(*events, []string{"start", "end", "pop start", "pop end"}) || len(h.tree.pageMotions) != 0 {
		t.Fatalf("pop ended incorrectly: %v", *events)
	}
}

func TestScreenTransitionWithoutMotion(t *testing.T) {
	for _, env := range []Environment{{OS: OSWindows, ReduceMotion: true}, phone} {
		animation := ScreenShared
		if !env.ReduceMotion {
			animation = ScreenNone
		}
		h, pushed, events := motionStack(t, env, animation)
		pushed.Set(true)
		h.commit()
		if !slices.Equal(*events, []string{"start", "end"}) || len(h.tree.pageMotions) != 0 {
			t.Fatalf("events %v", *events)
		}
	}
}

func TestScreenTransitionNativeEndAndGestureCancellation(t *testing.T) {
	h, pushed, events := motionStack(t, phone, ScreenShared)
	pushed.Set(true)
	b := h.commit()
	var request uint32
	for _, it := range b.Items {
		if it.Kind == driver.ItemScreen && it.Count != 0 {
			request = it.Count
		}
	}
	if request == 0 {
		t.Fatal("missing native completion request")
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventAnimation, Count: request, Finished: true})
	h.commit()
	for _, kind := range []driver.EventKind{driver.EventBackStarted, driver.EventBackCancelled, driver.EventBackStarted} {
		h.tree.Dispatch(driver.Event{Kind: kind})
		h.commit()
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack, ID: h.find("detail").id})
	h.commit()
	want := []string{"start", "end", "pop start", "pop cancel", "pop start", "pop end"}
	if !slices.Equal(*events, want) || len(h.tree.pageMotions) != 0 {
		t.Fatalf("events %v, want %v", *events, want)
	}
}

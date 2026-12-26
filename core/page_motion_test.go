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

func heroPage(pushed *Signal[bool], source Node) Node {
	return Stack{Style: Style{FlexGrow: 1}, Children: []Node{
		Screen{TestID: "main", Children: []Node{source}},
		Show{When: pushed.Get, Then: func(*Scope) Node {
			return Screen{TestID: "detail", Animation: ScreenShared, Children: []Node{
				View{TestID: "destination", MatchID: "card", Style: Style{Position: Absolute, Left: Pt(50), Top: Pt(10), Width: Pt(160), Height: Pt(40)}},
			}}
		}},
	}}
}

func TestScreenSharedSkipsASourceScrolledOutOfView(t *testing.T) {
	var pushed *Signal[bool]
	h := newPhone(t, Environment{OS: OSWindows}, func(cx *Scope) Node {
		pushed = NewSignal(cx, false)
		return heroPage(pushed, Scroll{TestID: "scroll", Style: Style{Width: Pt(300), Height: Pt(200)}, Children: []Node{
			View{Style: Style{Height: Pt(400), FlexShrink: NoShrink}},
			View{TestID: "source", MatchID: "card", Style: Style{Width: Pt(80), Height: Pt(40), FlexShrink: NoShrink}},
		}})
	})
	h.commit()
	if b := h.tree.surfaceBounds(h.find("source")); b.Origin.Y < 200 {
		t.Fatalf("source shows at y %v, want it scrolled out of view", b.Origin.Y)
	}
	pushed.Set(true)
	h.commit()
	hero := h.find("destination")
	if hero.anim != nil && hero.anim.page != nil {
		t.Fatalf("a hero whose source is scrolled out of view flew: %+v", hero.anim.page)
	}
}

func TestScreenSharedSkipsAHeroScrolledOutOfThePoppedPage(t *testing.T) {
	var pushed *Signal[bool]
	h := newPhone(t, Environment{OS: OSWindows}, func(cx *Scope) Node {
		pushed = NewSignal(cx, false)
		return Stack{Style: Style{FlexGrow: 1}, Children: []Node{
			Screen{TestID: "main", Children: []Node{
				View{TestID: "source", MatchID: "card", Style: Style{Position: Absolute, Left: Pt(10), Top: Pt(10), Width: Pt(80), Height: Pt(40)}},
			}},
			Show{When: pushed.Get, Then: func(*Scope) Node {
				return Screen{TestID: "detail", Animation: ScreenShared, Children: []Node{
					Scroll{TestID: "scroll", Style: Style{Width: Pt(300), Height: Pt(200)}, Children: []Node{
						View{Style: Style{Height: Pt(400), FlexShrink: NoShrink}},
						View{TestID: "destination", MatchID: "card", Style: Style{Width: Pt(160), Height: Pt(40), FlexShrink: NoShrink}},
					}},
				}}
			}},
		}}
	})
	h.commit()
	pushed.Set(true)
	finishPage(t, h, h.commit())
	if b := h.tree.surfaceBounds(h.find("destination")); b.Origin.Y < 200 {
		t.Fatalf("destination shows at y %v, want it scrolled out of view", b.Origin.Y)
	}
	pushed.Set(false)
	h.commit()
	if source := h.find("source"); source.anim != nil && source.anim.page != nil {
		t.Fatalf("the source flew back into a hero scrolled out of view: %+v", source.anim.page)
	}
}

func TestScreenFadeFadesThePageWithoutSharedMotion(t *testing.T) {
	h, pushed, events := motionStack(t, Environment{OS: OSWindows}, ScreenFade)
	pushed.Set(true)
	b := h.commit()
	page, hero := h.find("detail"), h.find("destination")
	if page.anim == nil || page.anim.page == nil || page.anim.page.Opacity == nil {
		t.Fatal("a ScreenFade page did not fade")
	}
	if hero.anim != nil && hero.anim.page != nil {
		t.Fatal("a ScreenFade page moved matched views")
	}
	finishPage(t, h, b)
	if !slices.Equal(*events, []string{"start", "end"}) {
		t.Fatal(*events)
	}
	pushed.Set(false)
	b = h.commit()
	main := h.find("main")
	if main.anim == nil || main.anim.page == nil || main.anim.page.Opacity == nil {
		t.Fatal("a ScreenFade pop did not fade the page below")
	}
	finishPage(t, h, b)
	if !slices.Equal(*events, []string{"start", "end", "pop start", "pop end"}) {
		t.Fatal(*events)
	}
}

func TestScreenSharedSkipsASourceOutOfAnOuterOrHorizontalScroll(t *testing.T) {
	cases := map[string]Node{
		// The source shows in its own horizontal scroll, which the outer scroll hides.
		"outer": Scroll{TestID: "scroll", Style: Style{Width: Pt(300), Height: Pt(200)}, Children: []Node{
			View{Style: Style{Height: Pt(400), FlexShrink: NoShrink}},
			Scroll{Horizontal: true, Style: Style{Width: Pt(300), Height: Pt(40), FlexShrink: NoShrink}, Children: []Node{
				View{TestID: "source", MatchID: "card", Style: Style{Width: Pt(80), Height: Pt(40), FlexShrink: NoShrink}},
			}},
		}},
		"horizontal": Scroll{TestID: "scroll", Horizontal: true, Style: Style{Width: Pt(300), Height: Pt(40)}, Children: []Node{
			View{Style: Style{Width: Pt(400), FlexShrink: NoShrink}},
			View{TestID: "source", MatchID: "card", Style: Style{Width: Pt(80), Height: Pt(40), FlexShrink: NoShrink}},
		}},
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			var pushed *Signal[bool]
			h := newPhone(t, Environment{OS: OSWindows}, func(cx *Scope) Node {
				pushed = NewSignal(cx, false)
				return heroPage(pushed, source)
			})
			h.commit()
			pushed.Set(true)
			h.commit()
			if hero := h.find("destination"); hero.anim != nil && hero.anim.page != nil {
				t.Fatalf("a hero whose source is scrolled out of view flew: %+v", hero.anim.page)
			}
		})
	}
}

func TestScreenFadeLeavesANativeIOSPageToUIKit(t *testing.T) {
	h, pushed, _ := motionStack(t, phone, ScreenFade)
	pushed.Set(true)
	h.commit()
	if page := h.find("detail"); page.anim != nil && page.anim.page != nil && page.anim.page.Opacity != nil {
		t.Fatal("the core faded a page that UIKit already fades")
	}
}

// firstFrame reports the values each view bound in b shows before the first frame advances.
func firstFrame(b *driver.MountBatch) map[NodeID]driver.AnimatedValues {
	clock := driver.NewAnimator(func(driver.Event) {})
	for _, item := range b.Items {
		clock.Apply(item.Animation())
	}
	clock.Step(0)
	out := map[NodeID]driver.AnimatedValues{}
	clock.Changed(func(id NodeID, values driver.AnimatedValues) { out[id] = values })
	return out
}

func TestScreenDefaultSlidesAPushedPageOverTheOneUnder(t *testing.T) {
	for _, animation := range []ScreenAnimation{ScreenDefault, ScreenSlide} {
		h, pushed, events := motionStack(t, Environment{OS: OSWindows}, animation)
		pushed.Set(true)
		b := h.commit()
		page, main := h.find("detail"), h.find("main")
		if page.anim == nil || page.anim.page == nil || page.anim.page.TranslateX == nil || page.anim.page.Opacity != nil {
			t.Fatalf("%v: the pushed page did not slide", animation)
		}
		if main.screen.hidden {
			t.Fatalf("%v: the page underneath hid before the slide ended", animation)
		}
		first := firstFrame(b)
		if got := first[page.id].TranslateX; got != 300 {
			t.Fatalf("%v: the pushed page starts at %v, want the stack's width, 300", animation, got)
		}
		if got := first[main.id].TranslateX; got != 0 {
			t.Fatalf("%v: the page underneath starts at %v, want 0", animation, got)
		}
		finishPage(t, h, b)
		if !main.screen.hidden || page.anim.page != nil || main.anim.page != nil || len(h.tree.pageMotions) != 0 {
			t.Fatalf("%v: the slide did not let go of the pages when it ended", animation)
		}
		if !slices.Equal(*events, []string{"start", "end"}) {
			t.Fatalf("%v: %v", animation, *events)
		}
		// Pop symmetrically glides the uncovered page back into place from -slideUnder*width -> 0.
		pushed.Set(false)
		popBatch := h.commit()
		if main.anim == nil || main.anim.page == nil || main.anim.page.TranslateX == nil {
			t.Fatalf("%v: pop did not slide uncovered page back", animation)
		}
		if got := firstFrame(popBatch)[main.id].TranslateX; got != -75 {
			t.Fatalf("%v: pop uncovered page starts at %v, want -75", animation, got)
		}
		finishPage(t, h, popBatch)
		if !slices.Equal(*events, []string{"start", "end", "pop start", "pop end"}) || len(h.tree.pageMotions) != 0 {
			t.Fatalf("%v: pop %v", animation, *events)
		}
	}
}

func TestScreenSlideComesFromTheLeftInRightToLeft(t *testing.T) {
	var pushed *Signal[bool]
	h := newPhone(t, Environment{OS: OSAndroid}, func(cx *Scope) Node {
		pushed = NewSignal(cx, false)
		return Stack{Style: Style{FlexGrow: 1, LayoutDirection: DirectionRTL}, Children: []Node{
			Screen{TestID: "main"},
			Show{When: pushed.Get, Then: func(*Scope) Node { return Screen{TestID: "detail"} }},
		}}
	})
	h.commit()
	pushed.Set(true)
	first := firstFrame(h.commit())
	if got := first[h.find("detail").id].TranslateX; got != -300 {
		t.Fatalf("the pushed page starts at %v, want -300", got)
	}
	if got := first[h.find("main").id].TranslateX; got != 0 {
		t.Fatalf("the page underneath starts at %v, want 0", got)
	}
}

func TestScreenSlideLeavesIOSToUIKitAndReducedMotion(t *testing.T) {
	for _, env := range []Environment{phone, {OS: OSIOS}, {OS: OSWindows, ReduceMotion: true}} {
		h, pushed, events := motionStack(t, env, ScreenDefault)
		pushed.Set(true)
		h.commit()
		if page := h.find("detail"); page.anim != nil && page.anim.page != nil {
			t.Fatalf("%v: the core slid a page", env.OS)
		}
		if !h.find("main").screen.hidden {
			t.Fatalf("%v: the page underneath stayed", env.OS)
		}
		// UIKit reports the end of its own slide.
		if env.OS != OSIOS && !slices.Equal(*events, []string{"start", "end"}) {
			t.Fatalf("%v: the push did not end at once: %v", env.OS, *events)
		}
	}
}

func TestAPushedFadeCrossFadesOverThePageUnder(t *testing.T) {
	for _, animation := range []ScreenAnimation{ScreenFade, ScreenShared} {
		h, pushed, _ := motionStack(t, Environment{OS: OSLinux}, animation)
		pushed.Set(true)
		b := h.commit()
		main, source := h.find("main"), h.find("source")
		if main.screen.hidden {
			t.Fatalf("%v: the page underneath hid before the fade ended", animation)
		}
		if main.anim != nil && main.anim.page != nil {
			t.Fatalf("%v: the page underneath moved", animation)
		}
		hidden := source.anim != nil && source.anim.page != nil && source.anim.page.Opacity != nil
		if hidden != (animation == ScreenShared) {
			t.Fatalf("%v: the source under the page hid: %v", animation, hidden)
		}
		finishPage(t, h, b)
		if !main.screen.hidden || (source.anim != nil && source.anim.page != nil) {
			t.Fatalf("%v: the fade did not let go of the page underneath", animation)
		}
	}
}

func TestThePageUnderAPushTakesNoInput(t *testing.T) {
	h, pushed, _ := motionStack(t, Environment{OS: OSWindows}, ScreenDefault)
	pushed.Set(true)
	b := h.commit()
	main := h.find("main")
	if main.screen.hidden || main.style.PointerEvents != PointerEventsNone {
		t.Fatalf("the page underneath shows %v with pointer events %v, want shown without them", !main.screen.hidden, main.style.PointerEvents)
	}
	finishPage(t, h, b)
	if main.style.PointerEvents == PointerEventsNone {
		t.Fatal("the page underneath kept its pointer events off after the slide")
	}
}

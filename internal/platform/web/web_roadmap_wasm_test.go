//go:build js && wasm

package web

import (
	"math"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func requireBrowserDoc(t *testing.T) js.Value {
	t.Helper()
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	return doc
}

func mountTestSurface(t *testing.T, root func(*core.Scope) core.Node) (*surface, js.Value) {
	t.Helper()
	doc := requireBrowserDoc(t)
	mount := doc.Call("createElement", "div")
	id := "nsgo-web-roadmap-test"
	mount.Set("id", id)
	setStyle(mount, map[string]string{"width": "320px", "height": "240px", "position": "relative"})
	doc.Get("body").Call("appendChild", mount)
	s := open(root, Options{Mount: "#" + id}, nil)
	deadline := time.Now().Add(5 * time.Second)
	for !s.drawn {
		if time.Now().After(deadline) {
			t.Fatal("surface did not draw initial frame")
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Cleanup(func() {
		s.windowCommand(&driver.WindowCommand{Action: driver.WindowDestroy})
		<-s.done
		mount.Call("remove")
	})
	return s, mount
}

func TestWebContainedMeasureRoot(t *testing.T) {
	s, _ := mountTestSurface(t, func(*core.Scope) core.Node {
		return core.Text{Content: "Contained"}
	})
	if !s.measureRoot.Truthy() || !s.measure.Truthy() {
		t.Fatal("measureRoot or measure is missing")
	}
	if got := s.measureRoot.Call("getAttribute", "aria-hidden").String(); got != "true" {
		t.Errorf("measureRoot aria-hidden = %q, want true", got)
	}
	if got := s.measureRoot.Get("style").Get("contain").String(); got != "strict" {
		t.Errorf("measureRoot contain = %q, want strict", got)
	}
	if !s.measure.Get("parentNode").Equal(s.measureRoot) {
		t.Fatal("measure is not a direct child of measureRoot")
	}
}

func TestWebLiveRegionClearsAfterDelay(t *testing.T) {
	prev := announceClearDelay
	announceClearDelay = 40
	t.Cleanup(func() { announceClearDelay = prev })

	s, _ := mountTestSurface(t, func(*core.Scope) core.Node { return core.View{} })
	s.announce("Saved")
	if got := s.live.Get("textContent").String(); got != "Saved" {
		t.Fatalf("live text immediately = %q, want Saved", got)
	}
	// Repeating before expiry resets the timer and replaces the message.
	time.Sleep(20 * time.Millisecond)
	s.announce("Updated")
	if got := s.live.Get("textContent").String(); got != "Updated" {
		t.Fatalf("live text after repeat = %q, want Updated", got)
	}
	time.Sleep(80 * time.Millisecond)
	if got := s.live.Get("textContent").String(); got != "" {
		t.Fatalf("live text after delay = %q, want empty", got)
	}
}

func TestWebLineAscenderIncludesHalfLeading(t *testing.T) {
	s, _ := mountTestSurface(t, func(*core.Scope) core.Node { return core.View{} })

	style := driver.TextStyle{
		Font:       driver.Font{Size: 16, Weight: 400},
		LineHeight: 30,
	}
	prepared := s.Prepare(&driver.AttributedText{
		Text:  "First line\nSecond line",
		Style: style,
	})
	defer prepared.Release()
	layout := prepared.Layout(driver.Size{Width: 300, Height: 200}).(*textLayout)
	defer layout.Release()

	fb, ok := layout.FirstBaseline()
	if !ok {
		t.Fatal("FirstBaseline returned false")
	}
	lines := layout.TextLines()
	if len(lines) != 2 {
		t.Fatalf("len(TextLines) = %d, want 2", len(lines))
	}
	l0, l1 := lines[0], lines[1]
	if math.Abs(float64(l0.Bounds.Size.Height)-30) > 0.5 {
		t.Errorf("line 0 height = %v, want ~30", l0.Bounds.Size.Height)
	}
	if math.Abs(float64(l0.Ascender+l0.Descender)-float64(l0.Bounds.Size.Height)) > 0.5 {
		t.Errorf("line 0 ascender(%v) + descender(%v) != height(%v)", l0.Ascender, l0.Descender, l0.Bounds.Size.Height)
	}
	if math.Abs(float64(l0.Bounds.Origin.Y+l0.Ascender)-float64(fb)) > 1.5 {
		t.Errorf("line 0 baseline (Y %v + Ascender %v = %v) != FirstBaseline (%v)", l0.Bounds.Origin.Y, l0.Ascender, l0.Bounds.Origin.Y+l0.Ascender, fb)
	}
	if math.Abs(float64(l1.Bounds.Origin.Y+l1.Ascender)-float64(l0.Bounds.Size.Height+fb)) > 1.5 {
		t.Errorf("line 1 baseline (%v) != line0.Height + FirstBaseline (%v)", l1.Bounds.Origin.Y+l1.Ascender, l0.Bounds.Size.Height+fb)
	}
}

func TestWebHiddenTextSinkUsesHiddenOverflow(t *testing.T) {
	s, _ := mountTestSurface(t, func(*core.Scope) core.Node {
		clear := core.RGBA(0xffffff, 0)
		return core.View{Children: []core.Node{
			core.Input{
				TestID:    "sink",
				Multiline: true,
				HideCaret: true,
				Style:     core.Style{Width: core.Pt(1), Height: core.Pt(20), Color: clear},
			},
			core.Input{
				TestID:    "visible",
				Multiline: true,
				Style:     core.Style{Width: core.Pt(120), Height: core.Pt(60), Color: core.RGB(0x111111)},
			},
		}}
	})
	find := func(id string) js.Value {
		if el := s.host.Call("querySelector", `textarea[data-testid="`+id+`"]`); el.Truthy() {
			return el
		}
		return s.host.Call("querySelector", `[data-testid="`+id+`"] textarea`)
	}
	sink := find("sink")
	vis := find("visible")
	if !sink.Truthy() || !vis.Truthy() {
		t.Fatal("missing sink or visible textarea")
	}
	sinkCS := js.Global().Call("getComputedStyle", sink)
	if got := sinkCS.Get("overflowY").String(); got != "hidden" {
		t.Errorf("sink overflow-y = %q, want hidden", got)
	}
	if got := sinkCS.Get("opacity").String(); got != "0" {
		t.Errorf("sink opacity = %q, want 0", got)
	}
	visCS := js.Global().Call("getComputedStyle", vis)
	if got := visCS.Get("overflowY").String(); got == "hidden" {
		t.Errorf("visible multiline textarea overflow-y = %q, must remain scrollable", got)
	}
}

func TestWebFadedScrollThumbHoldsNoScrollRange(t *testing.T) {
	doc := requireBrowserDoc(t)
	s, _ := mountTestSurface(t, func(*core.Scope) core.Node { return core.View{} })

	v := s.create(10, driver.KindScroll)
	v.frame = driver.Bounds{Size: driver.Size{Width: 120, Height: 100}}
	v.size = v.frame.Size
	v.scroll = driver.Size{Width: 120, Height: 600}
	v.place(v.frame)
	s.host.Call("appendChild", v.el)
	s.configureScroll(v, &driver.ScrollConfig{})
	// Scroll near the bottom so the thumb sits near y ~ 80..98 inside the 100px viewport.
	v.el.Set("scrollTop", 480)
	s.showBar(v)
	if v.bar == nil || v.bar.thumb.Get("style").Get("display").String() == "none" {
		t.Fatal("expected visible bar thumb")
	}
	// Collapse the faded bar (as the post-fade timer does) and shrink the scroll view below the old thumb position.
	v.bar.on = false
	s.collapseBar(v.bar)
	if v.bar.thumb.Get("style").Get("display").String() != "none" || v.bar.grab.Get("style").Get("display").String() != "none" {
		t.Fatal("collapsed bar did not set display: none on thumb and grab")
	}
	v.frame = driver.Bounds{Size: driver.Size{Width: 120, Height: 40}}
	v.size = v.frame.Size
	v.scroll = driver.Size{Width: 120, Height: 40}
	v.place(v.frame)
	v.placeContent()
	if got := v.el.Get("scrollHeight").Float(); got > 41 {
		t.Errorf("scrollHeight after shrinking with collapsed thumb = %v, want <= 41", got)
	}
	_ = doc
}

func TestWebKeyModifiersReportAltGraph(t *testing.T) {
	requireBrowserDoc(t)
	ev := js.Global().Get("Object").New()
	ev.Set("ctrlKey", true)
	ev.Set("altKey", true)
	ev.Set("shiftKey", false)
	ev.Set("metaKey", false)
	getMod := js.FuncOf(func(_ js.Value, args []js.Value) any {
		return len(args) > 0 && args[0].String() == "AltGraph"
	})
	defer getMod.Release()
	ev.Set("getModifierState", getMod)

	mods := keyModifiers(ev)
	if !mods.AltGraph || !mods.Control || !mods.Alt {
		t.Fatalf("keyModifiers = %+v, want AltGraph=true Control=true Alt=true", mods)
	}
	if mods.HoldsShortcut(false) {
		t.Fatalf("AltGraph modifiers should not be treated as a shortcut")
	}
}

func TestWebSelectionTextsInRangeNarrowsSingleText(t *testing.T) {
	doc := requireBrowserDoc(t)
	s, _ := mountTestSurface(t, func(*core.Scope) core.Node {
		return core.View{
			TestID:     "area",
			Selectable: true,
			Children: []core.Node{
				core.Text{TestID: "t1", Content: "Alpha paragraph"},
				core.Text{TestID: "t2", Content: "Beta paragraph"},
				core.Text{TestID: "t3", Content: "Gamma paragraph"},
			},
		}
	})
	areaEl := s.host.Call("querySelector", `[data-testid="area"]`)
	t2 := s.host.Call("querySelector", `[data-testid="t2"] .nsgo-text`)
	r := doc.Call("createRange")
	r.Call("setStart", t2.Get("firstChild"), 0)
	r.Call("setEnd", t2.Get("firstChild"), 4)
	got := textsInRange(areaEl, r)
	if len(got) != 1 || !got[0].Equal(t2) {
		t.Fatalf("textsInRange single-text returned %d nodes, want [t2]", len(got))
	}
}

func TestWebHistoryPopStateForwardsHasUAVisualTransition(t *testing.T) {
	win, ls := addressFrame(t)
	var changes []driver.PageAddressChange
	h := new(history)
	h.start(win, ls, func(c driver.PageAddressChange) { changes = append(changes, c); h.set(c.Depth, nil) })
	origin := win.Get("location").Get("origin").String()
	h.set(1, &driver.PageAddress{URL: origin + "/detail", Set: true, Push: true})
	// Simulate popstate with hasUAVisualTransition = true returning to entry 0.
	state0 := js.Global().Get("Object").New()
	state0.Set("nsgo", 0)
	state0.Set("session", h.session)
	state0.Set("index", 0)
	h.popState(state0, true)
	if len(changes) != 1 || changes[0].Reason != "back" || !changes[0].VisualTransition {
		t.Fatalf("changes = %+v, want Reason=back VisualTransition=true", changes)
	}
}

func TestWebPlaceChildFallbackPreservesIframeAndFocus(t *testing.T) {
	doc := requireBrowserDoc(t)
	s, _ := mountTestSurface(t, func(*core.Scope) core.Node { return core.View{} })

	// Force the !canMove() fallback path to test sibling-move preservation.
	canMove()
	prevCanMove := canMoveVal
	canMoveVal = false
	t.Cleanup(func() { canMoveVal = prevCanMove })

	parent := doc.Call("createElement", "div")
	a := doc.Call("createElement", "div")
	b := doc.Call("createElement", "div")
	c := doc.Call("createElement", "div")
	btn := doc.Call("createElement", "button")
	b.Call("appendChild", btn)
	parent.Call("appendChild", a)
	parent.Call("appendChild", b)
	parent.Call("appendChild", c)
	s.host.Call("appendChild", parent)
	defer parent.Call("remove")

	btn.Call("focus")
	if !doc.Get("activeElement").Equal(btn) {
		t.Skip("browser did not focus button")
	}
	// Restack b to the end: sibling c moves before b so b stays connected and focused.
	s.placeChild(parent, b, js.Null())
	if !doc.Get("activeElement").Equal(btn) {
		t.Fatal("fallback restack dropped focus from moved child")
	}
	if !parent.Get("lastChild").Equal(b) {
		t.Fatal("child b was not moved to end of parent")
	}

	// Blur btn so moved siblings hold neither focus nor an iframe, allowing
	// fallback restack to move siblings around iframeWrap instead of reloading iframe.
	btn.Call("blur")
	iframeWrap := doc.Call("createElement", "div")
	iframe := doc.Call("createElement", "iframe")
	iframeWrap.Call("appendChild", iframe)
	parent.Call("appendChild", iframeWrap)
	// Wait for the initial about:blank load before counting restack reloads.
	time.Sleep(20 * time.Millisecond)
	reloads := 0
	onLoad := js.FuncOf(func(js.Value, []js.Value) any {
		reloads++
		return nil
	})
	defer onLoad.Release()
	iframe.Call("addEventListener", "load", onLoad)
	s.placeChild(parent, iframeWrap, a)
	time.Sleep(20 * time.Millisecond)
	if !parent.Get("firstChild").Equal(iframeWrap) {
		t.Fatal("iframe wrapper was not moved before a")
	}
	if reloads != 0 {
		t.Fatalf("iframe reloaded %d times during fallback restack", reloads)
	}
}

func TestWebTouchPanYieldsToInnerScrollView(t *testing.T) {
	requireBrowserDoc(t)
	s, _ := mountTestSurface(t, func(*core.Scope) core.Node { return core.View{} })

	// Outer panning view containing an inner horizontal scroll view scrolled to x=40.
	outer := s.create(20, driver.KindView)
	outer.events = driver.EventMask(1) << driver.EventPan
	outer.frame = driver.Bounds{Size: driver.Size{Width: 200, Height: 200}}
	outer.size = outer.frame.Size
	outer.place(outer.frame)

	inner := s.create(21, driver.KindScroll)
	inner.frame = driver.Bounds{Size: driver.Size{Width: 200, Height: 200}}
	inner.size = inner.frame.Size
	inner.scroll = driver.Size{Width: 600, Height: 200}
	inner.place(inner.frame)
	outer.content.Call("appendChild", inner.el)
	s.host.Call("appendChild", outer.el)
	s.configureScroll(inner, &driver.ScrollConfig{Horizontal: true})
	inner.el.Set("scrollLeft", 40)

	scrolls := s.innerScrolls(inner.content, outer)
	if len(scrolls) != 1 || scrolls[0] != inner {
		t.Fatalf("innerScrolls = %v, want [inner]", scrolls)
	}
	if !s.scrollTakes(scrolls, 20, 2) {
		t.Fatal("expected inner horizontal scroll view at scrollLeft=40 to take right swipe")
	}
	// At left edge, right swipe yields back to ancestor pan.
	inner.el.Set("scrollLeft", 0)
	if s.scrollTakes(scrolls, 20, 2) {
		t.Fatal("expected inner horizontal scroll view at scrollLeft=0 to yield right swipe")
	}
	// String sanity check on alert dark palette contrast.
	if !strings.HasPrefix(alertPalette(true).muted, "#") {
		t.Fatal("invalid dark alert palette")
	}
}

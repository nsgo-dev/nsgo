//go:build android && nsgotest

package android

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// selectionStage shows views and holds a finger on them where asked, in the surface's points.
type selectionStage struct {
	t      *testing.T
	s      *testSurface
	mu     sync.Mutex
	events []string
}

func openSelectionStage(t *testing.T, app func(s *selectionStage) []core.Node) *selectionStage {
	t.Helper()
	s := &selectionStage{t: t}
	surface, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: app(s)}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s.s = surface.(*testSurface)
	time.Sleep(500 * time.Millisecond)
	s.s.Sync()
	return s
}

func (s *selectionStage) say(what string) {
	s.mu.Lock()
	s.events = append(s.events, what)
	s.mu.Unlock()
}

// press holds a finger at x, y and checks what the views heard.
func (s *selectionStage) press(x, y driver.Points, hold time.Duration, want ...string) {
	s.t.Helper()
	if err := s.s.Press(driver.Point{X: x, Y: y}, hold, driver.Modifiers{}); err != nil {
		s.t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	s.s.Sync()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.Equal(s.events, want) {
		s.t.Errorf("heard %q, want %q", s.events, want)
	}
	s.events = nil
}

func (s *selectionStage) area(st core.Style) core.Node {
	return core.View{Style: st, Selectable: true, OnTextSelection: func(e core.TextSelection) { s.say("selected " + e.Text) },
		Children: []core.Node{core.Text{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Content: "One two three four five"}}}
}

func at(x, y, w, h core.Points) core.Style {
	return core.Style{Position: core.Absolute, Left: core.Pt(x), Top: core.Pt(y), Width: core.Pt(w), Height: core.Pt(h)}
}

// A long press that selects takes the touch from the responder around the text, which hears it, so the next touch is free to go to another.
func TestLongPressSelectionEndsTheTouchResponder(t *testing.T) {
	s := openSelectionStage(t, func(s *selectionStage) []core.Node {
		responder := func(name string, st core.Style, kids ...core.Node) core.Node {
			return core.View{Style: st, Children: kids, Responder: &core.Responder{Claims: []core.TouchClaim{{}},
				OnGrant:     func(core.ResponderEvent) { s.say(name + " grant") },
				OnRelease:   func(core.ResponderEvent) { s.say(name + " release") },
				OnTerminate: func(core.ResponderEvent) { s.say(name + " terminate") }}}
		}
		return []core.Node{responder("text", at(0, 100, 300, 100), s.area(core.Style{Height: core.Pt(100)})), responder("other", at(0, 400, 300, 100))}
	})
	s.press(10, 110, 900*time.Millisecond, "text grant", "selected One", "text terminate")
	s.press(100, 450, 0, "selected ") // the tap that clears a selection does nothing else
	s.press(100, 450, 0, "other grant", "other release")
}

// A long press selects the word it shows under the finger, through what takes no touches and in the transforms around the text.
func TestLongPressSelectsWhatIsUnderIt(t *testing.T) {
	doubled := at(0, 300, 300, 50) // shows from 0 to 600 and 275 to 375
	doubled.Transform = core.Transform{Scale: 2, TranslateX: 150}
	turned := at(230, 550, 120, 20) // shows from 280 to 300 and 500 to 620
	turned.Transform = core.Transform{Rotate: 90}
	s := openSelectionStage(t, func(s *selectionStage) []core.Node {
		return []core.Node{s.area(at(0, 100, 300, 50)), s.area(at(0, 200, 300, 50)),
			core.View{Style: at(0, 180, 360, 80), PointerEvents: core.PointerEventsNone}, s.area(doubled), s.area(turned)}
	})
	for _, c := range []struct {
		x, y driver.Points
		word string
	}{
		{10, 110, "One"},
		{10, 210, "One"},                   // under the view that takes no touches
		{20, 295, "One"}, {85, 295, "two"}, // doubled
		{290, 510, "One"}, // turned
	} {
		s.press(c.x, c.y, 900*time.Millisecond, "selected "+c.word)
		s.press(10, 660, 0, "selected ")
	}
	// Held on another word, the touch that clears a selection selects there.
	s.press(10, 110, 900*time.Millisecond, "selected One")
	s.press(20, 295, 900*time.Millisecond, "selected ", "selected One")
}

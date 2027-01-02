package nsgotest

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func TestPresenceReenterPreservesStateAndLeavingIsInert(t *testing.T) {
	var open *core.Signal[bool]
	builds, disposed, cardPresses := 0, 0, 0
	var fieldText *core.Signal[string]

	app := Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, true)
		return core.View{
			Style: core.Style{Width: core.Pt(300), Height: core.Pt(300)},
			Children: []core.Node{
				core.View{
					TestID:  "toggle",
					Style:   core.Style{Height: core.Pt(50)},
					OnPress: func(core.PressEvent) { open.Set(!open.GetUntracked()) },
					Children: []core.Node{
						core.Text{Content: "Toggle"},
					},
				},
				core.Presence{
					When: open.Get,
					Then: func(cx *core.Scope) core.Node {
						builds++
						fieldText = core.NewSignal(cx, "")
						cx.Cleanup(func() { disposed++ })
						m := core.NewMotion(cx, nil)
						m.Exit(core.FadeOut.Spec()) // 250ms
						return core.View{
							TestID:  "card",
							Style:   core.Style{Height: core.Pt(50), Animated: m.Style()},
							OnPress: func(core.PressEvent) { cardPresses++ },
							Children: []core.Node{
								core.Input{
									TestID:   "field",
									Value:    fieldText.Get,
									OnChange: fieldText.Set,
									Style:    core.Style{Height: core.Pt(30)},
								},
							},
						}
					},
				},
				core.View{
					TestID:  "after",
					Style:   core.Style{Height: core.Pt(50)},
					OnPress: func(core.PressEvent) {},
				},
			},
		}
	}, ManualFrames(), Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	// Type into the field so it holds state and keyboard focus.
	app.Type("id:field", "keep me")
	if !app.Find("id:field").Focused {
		t.Fatal("field did not take focus before closing")
	}
	cardBefore := app.Find("id:card")
	if cardBefore.Frame.Origin.Y != 50 {
		t.Fatalf("card initial y = %v, want 50", cardBefore.Frame.Origin.Y)
	}

	// Start closing and advance partway into FadeOut (250ms).
	app.Press("id:toggle")
	app.Advance(100 * time.Millisecond)

	cards := app.Query("id:card")
	if len(cards) != 1 {
		t.Fatalf("cards while leaving = %d, want 1", len(cards))
	}
	if op := app.Animated("id:card").Opacity; op <= 0.05 || op >= 0.99 {
		t.Fatalf("mid-exit opacity = %v, want partway between 0 and 1", op)
	}

	// Leaving branch gave up focus, is hidden from assistive tech, and ignores presses and Tab.
	if app.Find("id:field").Focused {
		t.Fatal("field kept focus while its Presence branch was leaving")
	}
	if !cards[0].Props.ElementsHidden || !cards[0].Props.NoFocus || cards[0].Props.PointerEvents != core.PointerEventsNone {
		t.Fatalf("leaving card props = %+v, want ElementsHidden, NoFocus, PointerEventsNone", cards[0].Props)
	}
	if f := app.Find("id:field"); !f.Props.ElementsHidden || !f.Props.NoFocus {
		t.Fatalf("leaving field props = %+v, want ElementsHidden and NoFocus", f.Props)
	}
	app.Press("id:card")
	if cardPresses != 0 {
		t.Fatalf("leaving card handled %d presses, want 0", cardPresses)
	}
	// Tab must skip the leaving card and field, landing on toggle / after only.
	app.Focus("id:toggle")
	app.Key("Tab")
	if !app.Find("id:after").Focused {
		t.Fatalf("Tab did not skip leaving branch; focused after=%v card=%v field=%v",
			app.Find("id:after").Focused, app.Find("id:card").Focused, app.Find("id:field").Focused)
	}

	// Reopen before exit completes: same single branch at y=50 with state preserved.
	app.Press("id:toggle")
	app.Advance(400 * time.Millisecond)

	cards = app.Query("id:card")
	if len(cards) != 1 || builds != 1 || disposed != 0 {
		t.Fatalf("after reopen: cards=%d builds=%d disposed=%d, want 1/1/0", len(cards), builds, disposed)
	}
	if cards[0].Frame.Origin.Y != 50 {
		t.Fatalf("returned card y = %v, want 50", cards[0].Frame.Origin.Y)
	}
	if got := fieldText.GetUntracked(); got != "keep me" {
		t.Fatalf("field text after reopen = %q, want %q", got, "keep me")
	}
	if op := app.Animated("id:card").Opacity; op < 0.99 {
		t.Fatalf("returned card opacity = %v, want 1", op)
	}

	// Returned branch is interactive, focusable, and accessible again.
	if cards[0].Props.ElementsHidden || cards[0].Props.NoFocus || cards[0].Props.PointerEvents != core.PointerEventsAuto {
		t.Fatalf("returned card props = %+v, want active", cards[0].Props)
	}
	app.Press("id:card")
	if cardPresses != 1 {
		t.Fatalf("returned card presses = %d, want 1", cardPresses)
	}
	app.Focus("id:field")
	if !app.Find("id:field").Focused {
		t.Fatal("returned field could not be focused again")
	}

	// Second close finishes normally and disposes the branch.
	app.Press("id:toggle")
	app.Advance(400 * time.Millisecond)
	if len(app.Query("id:card")) != 0 || disposed != 1 {
		t.Fatalf("after second close: cards=%d disposed=%d, want 0/1", len(app.Query("id:card")), disposed)
	}
}

package editor

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestEditorHandleDragShowsAndHidesTextLoupe(t *testing.T) {
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return Editor{
			Ref:          &ref,
			DefaultValue: "alpha beta gamma\nsecond line here\n",
			Style:        core.Style{Width: core.Pt(320), Height: core.Pt(180), FontSize: 14},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}))

	// Trigger a touch word selection on "line" on row 1 so both start and end
	// handles sit inside the editor's unclipped bounds.
	e := ref.e
	app.Post(func() {
		e.longPress(core.Point{X: core.Points(8.5 * e.charW), Y: core.Points(1.5 * e.lh)})
	})
	app.Settle()

	handle := app.Find("id:selection-handle-end")
	if app.TextLoupe != nil {
		t.Fatalf("loupe visible before handle drag: %+v", app.TextLoupe)
	}

	// Touch down on the end handle opens the loupe at the handle's caret.
	down := core.Point{
		X: handle.Frame.Size.Width / 2,
		Y: handle.Frame.Size.Height - 4,
	}
	f := app.Touch("id:selection-handle-end", down)
	if app.TextLoupe == nil {
		t.Fatal("touch down on end handle did not show TextLoupe")
	}
	if app.TextLoupe.Caret.Size.Height <= 0 {
		t.Fatalf("initial loupe caret has zero height: %+v", app.TextLoupe.Caret)
	}
	startX := app.TextLoupe.Caret.Origin.X

	// Dragging right updates the selection and moves the loupe caret forward.
	f.Move(core.Point{X: down.X + core.Points(5*e.charW), Y: down.Y})
	if app.TextLoupe == nil {
		t.Fatal("loupe disappeared during handle drag")
	}
	if app.TextLoupe.Caret.Origin.X <= startX {
		t.Fatalf("loupe caret X did not advance: before=%v after=%v", startX, app.TextLoupe.Caret.Origin.X)
	}

	// Lifting the finger dismisses the loupe.
	f.Lift()
	if app.TextLoupe != nil {
		t.Fatalf("loupe stayed open after releasing handle: %+v", app.TextLoupe)
	}

	// Blurring while dragging also dismisses the loupe cleanly.
	handle = app.Find("id:selection-handle-start")
	f = app.Touch("id:selection-handle-start", core.Point{
		X: handle.Frame.Size.Width / 2,
		Y: 4,
	})
	if app.TextLoupe == nil {
		t.Fatal("touch down on start handle did not show TextLoupe")
	}
	app.Post(func() { ref.Blur() })
	app.Settle()
	if app.TextLoupe != nil {
		t.Fatalf("blurring editor during handle drag did not hide TextLoupe: %+v", app.TextLoupe)
	}
	f.Lift()
}

func TestEditorLongPressAndSweepShowsTextLoupe(t *testing.T) {
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return Editor{
			Ref:          &ref,
			DefaultValue: "alpha beta gamma delta\nsecond line here\n",
			Style:        core.Style{Width: core.Pt(320), Height: core.Pt(180), FontSize: 14},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}))

	e := ref.e
	// Long-press on "beta" without lifting: loupe must appear immediately at
	// the right (end) edge of the selected word.
	at := core.Point{X: core.Points(7.5 * e.charW), Y: core.Points(0.5 * e.lh)}
	f := app.Touch("id:editor-text", at)
	f.Hold(600 * time.Millisecond)
	if app.TextLoupe == nil {
		t.Fatal("long-press without lifting did not immediately show TextLoupe")
	}
	if app.TextLoupe.Caret.Size.Height <= 0 {
		t.Fatalf("long-press loupe caret has zero height: %+v", app.TextLoupe.Caret)
	}
	initialX := app.TextLoupe.Caret.Origin.X

	// Sweeping forward across "gamma" moves the loupe rightward.
	f.Move(core.Point{X: core.Points(13.5 * e.charW), Y: at.Y})
	if app.TextLoupe == nil {
		t.Fatal("loupe disappeared while sweeping forward")
	}
	forwardX := app.TextLoupe.Caret.Origin.X
	if forwardX <= initialX {
		t.Fatalf("forward sweep did not advance loupe caret X: initial=%v forward=%v", initialX, forwardX)
	}

	// Sweeping backward past "beta" into "alpha" tracks the start edge leftward.
	f.Move(core.Point{X: core.Points(2.5 * e.charW), Y: at.Y})
	if app.TextLoupe == nil {
		t.Fatal("loupe disappeared while sweeping backward")
	}
	backwardX := app.TextLoupe.Caret.Origin.X
	if backwardX >= initialX {
		t.Fatalf("backward sweep did not move loupe caret X leftward: initial=%v backward=%v", initialX, backwardX)
	}

	// Lifting ends the sweep and dismisses the loupe.
	f.Lift()
	if app.TextLoupe != nil {
		t.Fatalf("loupe stayed open after releasing long-press sweep: %+v", app.TextLoupe)
	}

	// A stationary long-press (no sweep) also shows the loupe while held and hides it on lift.
	f = app.Touch("id:editor-text", at)
	f.Hold(600 * time.Millisecond)
	if app.TextLoupe == nil {
		t.Fatal("stationary long-press did not show TextLoupe while held")
	}
	f.Lift()
	if app.TextLoupe != nil {
		t.Fatalf("stationary long-press did not hide TextLoupe on lift: %+v", app.TextLoupe)
	}
}

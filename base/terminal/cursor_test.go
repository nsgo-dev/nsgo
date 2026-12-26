package terminal

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestTerminalCursorPainter checks that a CursorPainter draws the cursor in
// place of the view, with the cursor's cell, shape, colors and character, and
// that the view draws again as soon as the painter asks while it animates.
func TestTerminalCursorPainter(t *testing.T) {
	term := protocolTerminal(t, Options{Conn: newRecordingConn(), Cursor: CursorBlock, CursorBlink: true})
	term.Feed([]byte("ab中\x1b[1;3H"))
	th := DarkTheme()
	var calls atomic.Int32
	var animate atomic.Bool
	var atRest atomic.Bool
	animate.Store(true)
	var last CursorPaint
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{
			Terminal: term, TestID: "term", Label: "Terminal", AutoFocus: true, Theme: th, DarkTheme: th,
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
			CursorPainter: func(d *core.Drawing, c CursorPaint) time.Duration {
				calls.Add(1)
				last = c
				c.Blink(d)
				d.SetFillColor(core.RGB(0x123456)).FillRect(float32(c.Cell.Origin.X), float32(c.Cell.Origin.Y), float32(c.Cell.Size.Width), float32(c.Cell.Size.Height))
				c.DrawText(d, float32(c.Cell.Origin.X), float32(c.Cell.Origin.Y))
				if animate.Load() {
					return 16 * time.Millisecond
				}
				atRest.Store(true)
				return 0
			},
		}
	}, nsgotest.Size(320, 160))
	app.WaitUntil(time.Second, func() bool { return calls.Load() > 0 })

	var c CursorPaint
	app.Post(func() { c = last })
	app.Settle()
	if c.Style != CursorBlock || c.Hollow || !c.Focused || !c.Blinking {
		t.Fatalf("cursor paint = %+v, want a focused blinking block", c)
	}
	if c.Text != "中" {
		t.Fatalf("cursor text = %q, want the wide character under it", c.Text)
	}
	if w := float32(c.Cell.Size.Width); w < 2*c.CellWidth-0.01 {
		t.Fatalf("cursor cell width %g, want both cells of the wide character (%g each)", w, c.CellWidth)
	}

	ink := terminalCanvas(t, app)
	painted, text := false, false
	for i := range ink.Drawing.Ops {
		op := &ink.Drawing.Ops[i]
		painted = painted || (op.Kind == driver.DrawFillColor && op.Color == core.RGB(0x123456))
		text = text || (op.Kind == driver.DrawFillText && ink.Drawing.OpText(op) == "中")
	}
	if !painted || !text {
		t.Fatalf("painter's cursor missing from the frame: fill=%t text=%t", painted, text)
	}
	if len(ink.Drawing.Slots) == 0 {
		t.Fatal("Blink bound no animated alpha")
	}

	// While the painter animates, the view keeps drawing; at rest it stops.
	before := calls.Load()
	app.Advance(100 * time.Millisecond)
	app.WaitUntil(time.Second, func() bool { return calls.Load() > before+2 })
	if nsgotest.Target() == "" {
		// Minimizing cancels the cursor animation timer until the window returns.
		app.SetEnvironment(core.Environment{Minimized: true})
		app.Settle()
		if _, due := app.Clock.NextDue(); due {
			t.Fatal("minimized view kept a cursor animation timer pending")
		}
		minimized := calls.Load()
		app.Advance(100 * time.Millisecond)
		if got := calls.Load(); got != minimized {
			t.Fatalf("minimized view drew %d more times", got-minimized)
		}
		app.SetEnvironment(core.Environment{Minimized: false})
		app.Settle()
		if _, due := app.Clock.NextDue(); !due {
			t.Fatal("restored view did not resume cursor animation timer")
		}
	}
	animate.Store(false)
	app.Advance(50 * time.Millisecond)
	app.WaitUntil(time.Second, atRest.Load)
	app.Settle()
	rest := calls.Load()
	app.Advance(200 * time.Millisecond)
	app.Settle()
	if got := calls.Load(); got != rest {
		t.Fatalf("view drew %d more times with the cursor at rest", got-rest)
	}

	// A hidden cursor is not painted.
	term.Feed([]byte("\x1b[?25l"))
	app.Settle()
	hidden := calls.Load()
	term.Feed([]byte("x"))
	app.Settle()
	if got := calls.Load(); got != hidden {
		t.Fatal("painter called for a hidden cursor")
	}
}

// TestTerminalSmoothBlink checks that SmoothBlink fades the cursor rather than stepping it.
func TestTerminalSmoothBlink(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("reads the model's animation clock")
	}
	term := protocolTerminal(t, Options{Conn: newRecordingConn(), CursorBlink: true})
	th := DarkTheme()
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Terminal: term, TestID: "term", Label: "Terminal", AutoFocus: true, SmoothBlink: true, Theme: th, DarkTheme: th, Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	}, nsgotest.Size(320, 160))
	alpha := func() float32 {
		t.Helper()
		ink := terminalCanvas(t, app)
		for _, slot := range ink.Drawing.Slots {
			if slot.Arg == driver.ArgA {
				return ink.Ops[slot.Op].A()
			}
		}
		t.Fatal("cursor has no native animated alpha")
		return 0
	}
	app.Advance(250 * time.Millisecond)
	if got := alpha(); got <= 0.05 || got >= 0.95 {
		t.Fatalf("alpha a quarter of the way through a smooth blink = %g, want between on and off", got)
	}
}

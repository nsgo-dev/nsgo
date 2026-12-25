package terminal

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/terminal/internal/vt"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A read-only view sends the program nothing the user does, yet selects
// and copies, even while the program asks for the mouse.
func TestReadOnlyKeepsSelectionAndCopy(t *testing.T) {
	conn := newRecordingConn()
	term, err := New(Options{Conn: conn})
	if err != nil {
		if !vt.Supported {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	t.Cleanup(func() { term.Close() })
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{Terminal: term, Ref: ref, TestID: "terminal", Label: "Terminal", ReadOnly: true,
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	}, nsgotest.Size(640, 320), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.WaitUntil(5*time.Second, func() bool { return len(app.Query("id:terminal-screen")) == 1 && ref.v.cols > 0 })
	// Mouse tracking, SGR reports, focus reports and alternate scrolling.
	term.Feed([]byte("hello world\x1b[?1000h\x1b[?1006h\x1b[?1004h"))
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(term.Text(), "hello world") })
	app.Settle()
	if wheelCaptured(app.Find("id:terminal-screen")) {
		t.Fatal("a read-only view captured the wheel for the program")
	}

	app.Post(ref.Focus)
	app.Settle()
	app.Type("label:Terminal", "ls")
	app.Key("enter")
	app.Key("ctrl+c")
	app.Key("up")
	app.Post(func() { ref.v.paste() })
	app.Wheel("id:terminal-screen", core.Point{Y: 40}, core.Modifiers{})
	point := mouseAt(app, ref, 1, 0)
	app.PressAt("id:terminal-screen", point)
	app.PressAt("id:terminal-screen", point)
	mouseInput(t, app, term, conn, "")

	var selected bool
	app.Post(func() { selected = ref.Selected() })
	app.Settle()
	if !selected {
		t.Fatal("a double click selected nothing in a read-only view")
	}
	app.Key("meta+c")
	app.Settle()
	if got := app.Clipboard; got != "hello" {
		t.Fatalf("copied %q, want hello", got)
	}
	app.Post(ref.SelectAll)
	app.Post(ref.Copy)
	app.Settle()
	if got := app.Clipboard; !strings.Contains(got, "hello world") {
		t.Fatalf("copied %q after Select All", got)
	}
	mouseInput(t, app, term, conn, "")
}

// A box with no room for one cell keeps the grid the terminal has, rather
// than shrinking the program's screen to a cell.
func TestBoxWithoutRoomForACellKeepsTheGrid(t *testing.T) {
	conn := &resizingConn{recordingConn: newRecordingConn()}
	term := protocolTerminal(t, Options{Conn: conn})
	ref := &Ref{}
	var width *core.Signal[core.Points]
	var mu sync.Mutex
	var reported [][2]int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		width = core.NewSignal(cx, core.Points(320))
		return core.View{StyleFunc: func() core.Style {
			return core.Style{Width: core.Pt(width.Get()), Height: core.Pt(200), FlexShrink: core.Shrink(0)}
		}, Children: []core.Node{View{Terminal: term, Ref: ref, TestID: "terminal",
			OnSizeChange: func(cols, rows int) {
				mu.Lock()
				reported = append(reported, [2]int{cols, rows})
				mu.Unlock()
			},
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
		}}}
	}, nsgotest.Size(400, 300))
	var cols, rows int
	app.WaitUntil(5*time.Second, func() bool {
		cols, rows = term.Size()
		last, ok := conn.lastSize()
		return cols > 1 && rows > 1 && ok && last == [2]int{cols, rows}
	})
	for _, w := range []core.Points{0, 3} {
		app.Post(func() { width.Set(w) })
		app.Settle()
		if c, r := term.Size(); c != cols || r != rows {
			t.Fatalf("at %v points wide the grid became %d×%d, want %d×%d", w, c, r, cols, rows)
		}
	}
	app.Post(func() { width.Set(320) })
	app.Settle()
	mu.Lock()
	defer mu.Unlock()
	for _, size := range reported {
		if size != [2]int{cols, rows} {
			t.Fatalf("OnSizeChange reported %v, want only %v", size, [2]int{cols, rows})
		}
	}
	if last, _ := conn.lastSize(); last != [2]int{cols, rows} {
		t.Fatalf("the program was resized to %v", last)
	}
}

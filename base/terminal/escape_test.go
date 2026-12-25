package terminal

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestEscapeClosesTheDialogOnceTheProgramEnded sends Escape to the program while it runs, and leaves it to the dialog around the terminal once it ended (#6196).
func TestEscapeClosesTheDialogOnceTheProgramEnded(t *testing.T) {
	conn := newRecordingConn()
	term := protocolTerminal(t, Options{Conn: conn})
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open := core.NewSignal(cx, true)
		return base.Dialog{Open: open.Get, OnOpenChange: func(o bool, _ base.Reason) { open.Set(o) },
			Children: []core.Node{core.Text{Content: "title"},
				View{Terminal: term, Label: "Shell", Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)}}}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}), nsgotest.Size(600, 400))
	app.Focus("label:Shell")
	app.Settle()
	app.Key("escape")
	app.Settle()
	sent := ""
	app.WaitUntil(5*time.Second, func() bool { sent += conn.take(); return sent != "" })
	if sent != "\x1b" || !app.Exists("text:title") {
		t.Fatalf("Escape sent %q, dialog open %v; want it sent and the dialog kept", sent, app.Exists("text:title"))
	}
	conn.Close()
	<-term.Done()
	app.WaitUntil(5*time.Second, func() bool {
		app.Key("escape")
		app.Settle()
		return !app.Exists("text:title")
	})
}

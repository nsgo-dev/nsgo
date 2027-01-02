package nsgotest

import (
	"bytes"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestHeadlessWebSnapshot(t *testing.T) {
	if Target() != "" {
		t.Skip("headless model test")
	}
	var page core.Ref
	app := Start(t, func(cx *core.Scope) core.Node {
		return core.WebView{Ref: &page, TestID: "page", Source: core.WebHTML("<p>hi</p>", ""),
			Style: core.Style{Width: core.Pt(100), Height: core.Pt(100)}}
	})
	var gotErr error
	app.Post(func() { page.Snapshot(core.WebSnapshot{}, func(_ []byte, err error) { gotErr = err }) })
	app.Settle()
	if core.ErrorCode(gotErr) != core.CodeUnavailable {
		t.Fatalf("default headless snapshot err = %v, want CodeUnavailable", gotErr)
	}

	var seen []string
	var seenWidth core.Points
	app.SnapshotWeb = func(v *View, opts core.WebSnapshot) ([]byte, error) {
		seenWidth = opts.Width
		if opts.FullPage {
			seen = append(seen, v.Props.TestID+" full")
		} else {
			seen = append(seen, v.Props.TestID)
		}
		return []byte("png"), nil
	}
	var got []byte
	app.Post(func() {
		page.Snapshot(core.WebSnapshot{FullPage: true, Width: 248}, func(data []byte, err error) { got, gotErr = data, err })
	})
	app.Settle()
	if gotErr != nil || !bytes.Equal(got, []byte("png")) || len(seen) != 1 || seen[0] != "page full" || seenWidth != 248 {
		t.Fatalf("snapshot = %q, %v; SnapshotWeb saw %q width %v", got, gotErr, seen, seenWidth)
	}
	commands := app.Find("id:page").WebCommands
	if n := len(commands); n == 0 || commands[n-1].Command != WebSnapshot {
		t.Errorf("WebCommands = %+v, want a WebSnapshot last", commands)
	}
}

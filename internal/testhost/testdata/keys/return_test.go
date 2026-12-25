package keys_test

import (
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestReturnInMultilineField checks that Return breaks the line of a multiline field, submits it when SubmitBehavior says so, and breaks the line there with Shift, whether App.Key, App.Submit or App.Type presses it.
func TestReturnInMultilineField(t *testing.T) {
	target := nsgotest.Target()
	if target != "" && target != "linux" {
		t.Skip("the test host and Linux")
	}
	const shifted = "Shift with Key breaks the line still"
	for name, c := range map[string]struct {
		behavior    core.SubmitBehavior
		press       func(app *nsgotest.App)
		wantText    string
		wantSubmits int32
	}{
		"Key breaks the line":    {core.SubmitBehaviorNewline, func(app *nsgotest.App) { app.Key("enter") }, "ab\n", 0},
		"Submit breaks the line": {core.SubmitBehaviorNewline, func(app *nsgotest.App) { app.Submit("id:field") }, "ab\n", 0},
		"Type breaks the line":   {core.SubmitBehaviorNewline, func(app *nsgotest.App) { app.Type("id:field", "\nc") }, "ab\nc", 0},
		"Key submits":            {core.SubmitBehaviorSubmit, func(app *nsgotest.App) { app.Key("enter") }, "ab", 1},
		"Submit submits":         {core.SubmitBehaviorSubmit, func(app *nsgotest.App) { app.Submit("id:field") }, "ab", 1},
		shifted:                  {core.SubmitBehaviorSubmit, func(app *nsgotest.App) { app.Key("shift+enter") }, "ab\n", 0},
	} {
		t.Run(name, func(t *testing.T) {
			if target == "" && name == shifted {
				t.Skip("the test host edits no text for a chord")
			}
			var submits atomic.Int32
			var text atomic.Value
			text.Store("")
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				value := core.NewSignal(cx, "")
				return core.Input{TestID: "field", AutoFocus: true, Multiline: true, SubmitBehavior: c.behavior, Value: value.Get,
					Style:    core.Style{Width: core.Pt(240), Height: core.Pt(80)},
					OnChange: func(v string) { text.Store(v); value.Set(v) },
					OnSubmit: func(string) { submits.Add(1) }}
			}, nsgotest.Size(300, 160), nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop}))
			app.Type("id:field", "ab")
			c.press(app)
			if text.Load() != c.wantText || submits.Load() != c.wantSubmits {
				t.Errorf("text %q and %d submits, want %q and %d", text.Load(), submits.Load(), c.wantText, c.wantSubmits)
			}
		})
	}
}

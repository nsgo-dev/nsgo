//go:build js && wasm && nsgotest

package web

import (
	"fmt"
	"strings"
	"sync"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// fieldTest mounts one input, driven with the browser's trusted input, and records what the app hears.
type fieldTest struct {
	t   *testing.T
	s   *surface
	el  js.Value
	mu  sync.Mutex
	log []string
}

func openField(t *testing.T, build func(cx *core.Scope, f *fieldTest, in *core.Input)) *fieldTest {
	t.Helper()
	g := js.Global()
	doc := g.Get("document")
	if !doc.Truthy() || g.Get("nsgoTest").Type() != js.TypeFunction {
		t.Skip("requires the browser test host: run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-field-test")
	setStyle(mount, map[string]string{"width": "320px", "height": "240px"})
	doc.Get("body").Call("prepend", mount)
	f := &fieldTest{t: t}
	f.s = open(func(cx *core.Scope) core.Node {
		in := core.Input{TestID: "field", Style: core.Style{Width: core.Pt(300), Height: core.Pt(30), FontSize: 16}}
		build(cx, f, &in)
		return core.View{Style: core.Style{Width: core.Pt(320), Height: core.Pt(240)}, Children: []core.Node{in}}
	}, Options{Mount: "#nsgo-field-test"}, nil)
	t.Cleanup(func() { f.s.engine.Close(); mount.Call("remove") })
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if f.el = mount.Call("querySelector", `[data-testid="field"]`); f.el.Truthy() {
			break
		}
	}
	if !f.el.Truthy() {
		t.Fatal("the input did not mount")
	}
	f.el.Call("focus")
	f.heard()
	return f
}

func (f *fieldTest) add(format string, args ...any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.log = append(f.log, fmt.Sprintf(format, args...))
}

// heard is what the app heard since the last call, once the browser's events have come.
func (f *fieldTest) heard() []string {
	for range 2 {
		time.Sleep(60 * time.Millisecond)
		f.s.engine.Sync()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	log := f.log
	f.log = nil
	return log
}

func (f *fieldTest) do(op map[string]any) {
	f.t.Helper()
	if err := new(testSurface).do(op); err != nil {
		f.t.Fatalf("%v: %v", op["op"], err)
	}
	f.s.engine.Sync()
}

func (f *fieldTest) value() string { return f.el.Get("value").String() }

func (f *fieldTest) selection() [2]int {
	return [2]int{f.el.Get("selectionStart").Int(), f.el.Get("selectionEnd").Int()}
}

// An app that rewrites or rejects what the user types keeps the caret at the edit.
func TestFieldRewrittenValueKeepsTheCaret(t *testing.T) {
	f := openField(t, func(cx *core.Scope, f *fieldTest, in *core.Input) {
		v := core.NewSignal(cx, "ABCD")
		in.Value = v.Get
		in.OnChange = func(s string) { v.Set(strings.ReplaceAll(strings.ToUpper(s), "-", "")) }
	})
	f.el.Call("setSelectionRange", 1, 1)
	for _, step := range []struct {
		typed, value string
		caret        int
	}{{"x", "AXBCD", 2}, {"y", "AXYBCD", 3}, {"-", "AXYBCD", 3}} {
		f.do(map[string]any{"op": "type", "text": step.typed})
		f.heard()
		if got := f.selection(); f.value() != step.value || got != [2]int{step.caret, step.caret} {
			t.Errorf("typing %q left %q with the caret at %v, want %q at %d", step.typed, f.value(), got, step.value, step.caret)
		}
	}
}

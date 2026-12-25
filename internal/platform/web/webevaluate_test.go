//go:build js && wasm

package web

import (
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// An HTML source's own Content Security Policy may refuse eval: the page then runs the app's code as inline scripts, and one that refuses those too answers an Evaluate with an error at once (#5694).
func TestEvaluateUnderAPagesPolicy(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	for _, c := range []struct {
		name, policy, script string
		restricted           bool
		json, err            string
	}{
		{name: "inline", policy: "script-src 'unsafe-inline'", script: "Promise.resolve(1 + 1)", json: "2"},
		{name: "inline syntax", policy: "script-src 'unsafe-inline'", script: "1 +", err: "SyntaxError"},
		{name: "eval syntax", policy: "script-src 'unsafe-inline' 'unsafe-eval'", script: "1 +", err: "SyntaxError"},
		{name: "none", policy: "script-src 'none'", script: "1", err: "Content Security Policy"},
		{name: "restricted inline", policy: "script-src 'unsafe-inline'", script: "1 + 1", restricted: true, json: "2"},
		{name: "restricted none", policy: "script-src 'none'", script: "1", restricted: true, err: "Content Security Policy"},
	} {
		t.Run(c.name, func(t *testing.T) {
			mount := doc.Call("createElement", "div")
			mount.Set("id", "nsgo-webevaluate-test")
			doc.Get("body").Call("appendChild", mount)
			defer mount.Call("remove")
			type answer struct {
				json string
				err  error
			}
			answers := make(chan answer, 2)
			var ref core.Ref
			s := open(func(cx *core.Scope) core.Node {
				view := core.WebView{
					Ref:    &ref,
					Source: core.WebHTML(`<meta http-equiv="Content-Security-Policy" content="`+c.policy+`"><p>page</p>`, ""),
					Style:  core.Style{Width: core.Pt(100), Height: core.Pt(100)},
					OnLoad: func(core.WebNavigation) {
						ref.Evaluate(c.script, func(json string, err error) { answers <- answer{json, err} })
					},
				}
				if c.restricted {
					view.AllowNavigation = []string{"ok.example"}
				}
				return view
			}, Options{Mount: "#nsgo-webevaluate-test"}, nil)
			defer s.engine.Close()
			select {
			case got := <-answers:
				if c.err == "" && (got.err != nil || got.json != c.json) || c.err != "" && (got.err == nil || !strings.Contains(got.err.Error(), c.err)) {
					t.Errorf("%s under %s answered %q, %v; want %q or an error with %q", c.script, c.policy, got.json, got.err, c.json, c.err)
				}
			case <-time.After(5 * time.Second):
				t.Errorf("%s under %s got no answer", c.script, c.policy)
			}
		})
	}
}

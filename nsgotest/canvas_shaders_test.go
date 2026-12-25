//go:build !nsgo_noshader

package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestNoCanvasShaders checks that headless apps report shaded canvas ops as running unless NoCanvasShaders is given, and that SetEnvironment changes the answer reactively, so an app's own drawing of an effect can be tested.
func TestNoCanvasShaders(t *testing.T) {
	if onTarget() {
		t.Skip("a target reports its own device")
	}
	root := func(cx *core.Scope) core.Node {
		return core.Text{TestID: "path", ContentFunc: func() string {
			if cx.Env().SupportsCanvasShaders() {
				return "shader"
			}
			return "cpu"
		}}
	}
	if got := Start(t, root).Find("id:path").Text; got != "shader" {
		t.Fatalf("default headless path = %q, want shader", got)
	}
	app := Start(t, root, NoCanvasShaders())
	if got := app.Find("id:path").Text; got != "cpu" {
		t.Fatalf("path under NoCanvasShaders = %q, want cpu", got)
	}
	app.SetEnvironment(core.Environment{CanvasShaders: true})
	if got := app.Find("id:path").Text; got != "shader" {
		t.Fatalf("path after SetEnvironment with CanvasShaders = %q, want shader", got)
	}
}

//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// spill is a page with a control past its right and bottom edges, where one that slides in still is as it takes the focus.
func spill(*core.Scope) core.Node {
	return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
		core.View{
			TestID:    "outside",
			Focusable: func() bool { return true },
			Style:     core.Style{Position: core.Absolute, Left: core.Pt(5000), Top: core.Pt(5000), Width: core.Pt(80), Height: core.Pt(40)},
		},
	}}
}

// focusOutside focuses spill's control under host and reports what that scrolled.
func focusOutside(t *testing.T, host js.Value) {
	t.Helper()
	doc := js.Global().Get("document")
	el := host.Call("querySelector", "[data-testid=outside]")
	if !el.Truthy() {
		t.Fatal("the control was not drawn")
	}
	el.Call("focus")
	if !doc.Get("activeElement").Equal(el) {
		t.Fatal("the control did not take the focus")
	}
	for name, e := range map[string]js.Value{"mount element": host, "body": doc.Get("body"), "root element": doc.Get("documentElement")} {
		if x, y := e.Get("scrollLeft").Float(), e.Get("scrollTop").Float(); x != 0 || y != 0 {
			t.Errorf("focus scrolled the %s to %v, %v", name, x, y)
		}
	}
}

func TestFocusDoesNotScrollTheMountElement(t *testing.T) {
	_, mount := mountTestSurface(t, spill)
	focusOutside(t, mount)
}

func TestFocusDoesNotScrollThePage(t *testing.T) {
	doc := requireBrowserDoc(t)
	root, body := doc.Get("documentElement"), doc.Get("body")
	for _, el := range []js.Value{root, body} {
		was := el.Get("style").Get("cssText")
		t.Cleanup(func() {
			el.Get("style").Set("cssText", was)
			el.Set("scrollLeft", 0)
			el.Set("scrollTop", 0)
		})
	}
	s := open(spill, Options{}, nil)
	t.Cleanup(func() {
		s.windowCommand(&driver.WindowCommand{Action: driver.WindowDestroy})
		<-s.done
	})
	for deadline := time.Now().Add(5 * time.Second); !s.drawn; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("surface did not draw initial frame")
		}
	}
	focusOutside(t, body)
}

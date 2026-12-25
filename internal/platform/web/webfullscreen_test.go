//go:build js && wasm && nsgotest

package web

import (
	"slices"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWebViewElementFullScreen presses the page of a web view, whose frame the browser would refuse full screen without its allow attribute.
func TestWebViewElementFullScreen(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() || !doc.Get("fullscreenEnabled").Truthy() {
		t.Skip("requires browser full screen")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-web-fullscreen-test")
	mount.Get("style").Set("height", "240px")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	changes, messages := make(chan bool, 8), make(chan string, 8)
	s := open(func(*core.Scope) core.Node {
		return core.WebView{Style: core.Style{Width: core.Pt(160), Height: core.Pt(80)},
			Source: core.WebHTML(`<body style="margin:0;height:80px"><script>
document.onclick = () => document.fullscreenElement ? document.exitFullscreen() : document.body.requestFullscreen().catch(e => window.nsgo.postMessage(String(e)));
addEventListener("pointermove", () => window.nsgo.postMessage("hovered"), { once: true });
window.nsgo.postMessage("ready");
</script>`, ""),
			OnMessage:          func(m string) { messages <- m },
			OnFullScreenChange: func(full bool) { changes <- full }}
	}, Options{Mount: "#nsgo-web-fullscreen-test"}, nil)
	defer s.engine.Close()
	defer s.setBrowserFullscreen(false)
	select {
	case <-messages:
	case <-time.After(5 * time.Second):
		t.Fatal("the page did not load")
	}
	point := func(op string) {
		t.Helper()
		rect := mount.Call("querySelector", "iframe").Call("getBoundingClientRect")
		if err := (&testSurface{s: s}).do(map[string]any{"op": op, "x": rect.Get("left").Float() + 12, "y": rect.Get("top").Float() + 12, "hold": 0}); err != nil {
			t.Fatal(err)
		}
	}
	// The sandboxed frame runs in a process of its own, and the browser gives the pointer to the app's page over it until the frame's first paint is on screen, which the page's script runs before: hover until the page hears the pointer, as a press before that is lost.
	for hovered, deadline := false, time.Now().Add(5*time.Second); !hovered; {
		point("hover")
		select {
		case <-messages:
			hovered = true
		case <-time.After(10 * time.Millisecond):
			if time.Now().After(deadline) {
				t.Fatal("the pointer did not reach the page")
			}
		}
	}
	var got []bool
	for _, want := range []bool{true, false} {
		point("press")
		select {
		case full := <-changes:
			got = append(got, full)
		case m := <-messages:
			t.Fatalf("the page could not enter full screen: %s", m)
		case <-time.After(5 * time.Second):
			t.Fatalf("no change to %v after a press; heard %v", want, got)
		}
	}
	if !slices.Equal(got, []bool{true, false}) {
		t.Errorf("full screen changes = %v, want true then false", got)
	}
}

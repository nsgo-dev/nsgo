package websource_test

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// pointerLockPage locks the pointer on a click and says what came of it.
const pointerLockPage = `<!doctype html>
<style>body { margin: 0; } #own { width: 240px; height: 160px; }</style>
<div id="own"></div>
<script>
const post = m => window.nsgo.postMessage(m);
own.onclick = () => own.requestPointerLock();
document.addEventListener('pointerlockchange', () => post('locked:' + Boolean(document.pointerLockElement)));
document.addEventListener('pointerlockerror', () => post('refused'));
post('ready');
</script>`

// TestWebPointerLock locks the pointer to a page's element by a click and releases it with Escape.
func TestWebPointerLock(t *testing.T) {
	switch nsgotest.Target() {
	case "macos", "linux", "windows":
	default:
		t.Skip("checks the desktop web views' pointer lock")
	}
	var mu sync.Mutex
	var heard []string
	var loadErr error
	var ref core.Ref
	var scope *core.Scope
	a := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{OnPress: func(core.PressEvent) {}, Children: []core.Node{core.WebView{
			Ref: &ref, Source: core.WebHTML(pointerLockPage, ""), TestID: "page",
			Style: core.Style{Width: core.Pt(240), Height: core.Pt(160)},
			OnMessage: func(message string) {
				mu.Lock()
				defer mu.Unlock()
				heard = append(heard, message)
			},
			OnError: func(err error) {
				mu.Lock()
				defer mu.Unlock()
				loadErr = err
			},
		}}}
	}, nsgotest.Size(240, 160))
	wait := func(want string) {
		t.Helper()
		deadline := time.Now().Add(20 * time.Second)
		a.WaitUntil(25*time.Second, func() bool {
			mu.Lock()
			defer mu.Unlock()
			return slices.Contains(heard, want) || slices.Contains(heard, "refused") || loadErr != nil || time.Now().After(deadline)
		})
		mu.Lock()
		defer mu.Unlock()
		if loadErr != nil {
			t.Fatalf("the page did not load: %v", loadErr)
		}
		if !slices.Contains(heard, want) {
			t.Fatalf("no %q; heard %v", want, heard)
		}
	}
	wait("ready")
	var supported bool
	a.Post(func() { supported = scope.Env().CanSendInput() })
	a.Settle()
	if !supported {
		t.Skip("this session cannot send trusted input")
	}
	answered := make(chan string, 1)
	a.Post(func() {
		ref.Evaluate("document.visibilityState", func(json string, _ error) { answered <- strings.Trim(json, `"`) })
	})
	a.WaitUntil(20*time.Second, func() bool { return len(answered) > 0 })
	if <-answered == "hidden" {
		t.Skip("another app's window covers the test's, where WebKit refuses the pointer lock")
	}
	a.Post(func() { ref.SendInput(core.WebClick(120, 80)) })
	wait("locked:true")
	a.Post(func() { ref.SendInput(core.WebKey("Escape")) })
	wait("locked:false")
}

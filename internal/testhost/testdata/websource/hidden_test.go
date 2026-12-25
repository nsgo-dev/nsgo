package websource_test

import (
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestWebViewLoadsWhileHidden makes a web view under DisplayNone, as the test host does without a Ref.Reload, and checks that the platform loads its page there and runs its scripts, then lays it out as it shows.
func TestWebViewLoadsWhileHidden(t *testing.T) {
	switch nsgotest.Target() {
	case "macos", "ios_simulator", "ios", "windows", "android":
	default:
		// WebKitGTK can leave a page loaded before it is mapped blank, so Linux's waits.
		t.Skip("checks the web views that load while hidden")
	}
	var mu sync.Mutex
	var heard []string
	var loadErr error
	var hidden *core.Signal[bool]
	a := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		hidden = core.NewSignal(cx, true)
		return core.View{
			StyleFunc: func() core.Style {
				if hidden.Get() {
					return core.Style{Display: core.DisplayNone}
				}
				return core.Style{}
			},
			Children: []core.Node{core.WebView{
				Source: core.WebHTML(`<script>
addEventListener('resize', () => innerWidth === 240 && window.nsgo.postMessage('shown'));
window.nsgo.postMessage('loaded');
</script>`, ""),
				Style: core.Style{Width: core.Pt(240), Height: core.Pt(140)},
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
			}},
		}
	}, nsgotest.Size(260, 160))
	wait := func(n int, want string) {
		t.Helper()
		a.WaitUntil(30*time.Second, func() bool {
			mu.Lock()
			defer mu.Unlock()
			return len(heard) >= n || loadErr != nil
		})
		mu.Lock()
		defer mu.Unlock()
		if loadErr != nil {
			t.Fatalf("the page did not load: %v", loadErr)
		}
		if len(heard) != n || heard[n-1] != want {
			t.Fatalf("heard %v, want %q last", heard, want)
		}
	}
	wait(1, "loaded")
	a.Post(func() { hidden.Set(false) })
	wait(2, "shown")
}

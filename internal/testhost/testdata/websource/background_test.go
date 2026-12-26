package websource_test

import (
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestWebViewRunsInBackground gives a view that has not shown yet a page with a one-second timer, which WebKit suspends within about 15 seconds of its load, and checks that the page keeps posting when the view asks to run in the background. A view that has shown takes WebKit minutes to suspend.
func TestWebViewRunsInBackground(t *testing.T) {
	if nsgotest.Target() != "macos" {
		t.Skip("checks how macOS schedules a page that does not show")
	}
	var mu sync.Mutex
	var first, last time.Time
	var loadErr error
	a := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{
			Style: core.Style{Display: core.DisplayNone},
			Children: []core.Node{core.WebView{
				Source:          core.WebHTML(`<script>setInterval(() => window.nsgo.postMessage('tick'), 1000);</script>`, ""),
				Style:           core.Style{Width: core.Pt(240), Height: core.Pt(140)},
				RunInBackground: true,
				OnMessage: func(string) {
					mu.Lock()
					defer mu.Unlock()
					last = time.Now()
					if first.IsZero() {
						first = last
					}
				},
				OnError: func(err error) {
					mu.Lock()
					defer mu.Unlock()
					loadErr = err
				},
			}},
		}
	}, nsgotest.Size(260, 160))
	ran := func() time.Duration {
		mu.Lock()
		defer mu.Unlock()
		if loadErr != nil {
			t.Fatalf("the page did not load: %v", loadErr)
		}
		return last.Sub(first)
	}
	a.WaitUntil(30*time.Second, func() bool {
		ran()
		mu.Lock()
		defer mu.Unlock()
		return !first.IsZero()
	})
	for deadline := time.Now().Add(45 * time.Second); ran() < 25*time.Second; time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the page's timer ran for %v of the 45 seconds since its first message", ran().Round(time.Second))
		}
	}
}

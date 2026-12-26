//go:build darwin && !ios

package apple

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// WebKit suspends a page out of view unless the view's preferences ask it not to.
func TestWebRunsInBackground(t *testing.T) {
	onMain(func() {
		loadWebKit()
		if !objc.Send[bool](objc.ID(Class("WKPreferences")), sel("instancesRespondToSelector:"), sel("inactiveSchedulingPolicy")) {
			t.Log("this macOS has no WKPreferences.inactiveSchedulingPolicy")
			return
		}
		const suspend, none = 0, 2 // WKInactiveSchedulingPolicy
		for run, want := range map[bool]int{false: suspend, true: none} {
			holder := objc.ID(Class("NSView")).Send(sel("alloc")).Send(sel("initWithFrame:"), Rect(0, 0, 100, 100))
			web := NewWeb(holder)
			web.Dispatch = func(driver.Event) {}
			web.Configure(&driver.WebConfig{RunInBackground: run})
			if got := objc.Send[int](web.web.Send(sel("configuration")).Send(sel("preferences")), sel("inactiveSchedulingPolicy")); got != want {
				t.Errorf("RunInBackground %v: inactiveSchedulingPolicy = %d, want %d", run, got, want)
			}
			web.Close()
			holder.Send(sel("release"))
		}
	})
}

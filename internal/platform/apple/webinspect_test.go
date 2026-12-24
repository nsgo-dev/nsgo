//go:build darwin && !ios

package apple

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Safari's Web Inspector lists a web view only while its configuration asks for it.
func TestWebInspectable(t *testing.T) {
	onMain(func() {
		loadWebKit()
		if !objc.Send[bool](objc.ID(Class("WKWebView")), sel("instancesRespondToSelector:"), sel("isInspectable")) {
			t.Log("this macOS has no WKWebView.inspectable")
			return
		}
		holder := objc.ID(Class("NSView")).Send(sel("alloc")).Send(sel("initWithFrame:"), Rect(0, 0, 100, 100))
		defer holder.Send(sel("release"))
		web := NewWeb(holder)
		web.Dispatch = func(driver.Event) {}
		defer web.Close()
		for _, want := range []bool{true, false} {
			web.Configure(&driver.WebConfig{Inspectable: want})
			if got := objc.Send[bool](web.web, sel("isInspectable")); got != want {
				t.Errorf("isInspectable = %v, want %v", got, want)
			}
		}
	})
}

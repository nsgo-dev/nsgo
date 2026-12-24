package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A release build's web views are inspectable only when the app asks, and every other build's always are.
func TestWebViewInspectable(t *testing.T) {
	if inspectWebViews != driver.DevToolsAvailable {
		t.Fatalf("inspectWebViews = %v, want the build's DevToolsAvailable", inspectWebViews)
	}
	defer func(was bool) { inspectWebViews = was }(inspectWebViews)
	for _, tc := range []struct{ development, asked, want bool }{
		{false, false, false},
		{false, true, true},
		{true, false, true},
		{true, true, true},
	} {
		inspectWebViews = tc.development
		h := newHost(t, Size{Width: 320, Height: 480}, func(*Scope) Node {
			return WebView{TestID: "web", Inspectable: tc.asked}
		})
		h.commit()
		if got := h.find("web").web.config.Inspectable; got != tc.want {
			t.Errorf("development build %v, Inspectable %v: the platform gets %v, want %v", tc.development, tc.asked, got, tc.want)
		}
		h.root.Dispose()
	}
}

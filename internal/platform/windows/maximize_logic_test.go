//go:build windows

package windows

import "testing"

// A window opened maximized shows with SW_SHOWMAXIMIZED the first time it shows and as asked after, unless it may not maximize or is in full screen (#2816).
func TestFirstShowMaximizesOnce(t *testing.T) {
	w := &window{maximizeFirst: true}
	if got := w.firstShowCommand(swShowNA); got != swMaximize {
		t.Fatalf("first show = %d, want SW_SHOWMAXIMIZED", got)
	}
	if got := w.firstShowCommand(swShowNA); got != swShowNA || w.maximizeFirst {
		t.Fatalf("second show = %d, still pending %v; want SW_SHOWNA", got, w.maximizeFirst)
	}
	fixed := &window{maximizeFirst: true}
	fixed.chrome.constraints.NoMaximize = true
	if got := fixed.firstShowCommand(swShow); got != swShow {
		t.Fatalf("a window that may not maximize shows with %d, want SW_SHOW", got)
	}
	full := &window{maximizeFirst: true}
	full.chrome.fullScreen = true
	if got := full.firstShowCommand(swShow); got != swShow || full.maximizeFirst {
		t.Fatalf("a full-screen window shows with %d, still pending %v; want SW_SHOW", got, full.maximizeFirst)
	}
	if got := (&window{}).firstShowCommand(swShow); got != swShow {
		t.Fatalf("a window not opened maximized shows with %d, want SW_SHOW", got)
	}
}

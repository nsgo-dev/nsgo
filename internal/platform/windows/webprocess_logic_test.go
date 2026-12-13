package windows

import "testing"

func TestWebProcessFailure(t *testing.T) {
	for _, c := range []struct {
		kind, reason, exit int32
		description        string
		action             webProcessAction
		text               string
	}{
		{webProcessFailedRenderExited, 3, -1073741819, "", webProcessReload, "it crashed, exit code 0xc0000005"},
		{webProcessFailedRenderExited, 2, 1, "", webProcessReload, "it was terminated, exit code 0x1"},
		{webProcessFailedBrowserExited, 0, 0, "", webProcessRemake, "it exited unexpectedly"},
		{webProcessFailedBrowserExited, -1, 0, "", webProcessRemake, ""},
		{webProcessFailedRenderExited, 5, 0, "renderer", webProcessReload, "it ran out of memory, renderer"},
		// An unresponsive renderer, a frame's renderer and the processes WebView2 restarts itself leave the page.
		{2, 1, 0, "", webProcessKeep, ""},
		{3, 3, 0, "", webProcessKeep, ""},
		{6, 3, 0, "GPU", webProcessKeep, ""},
		{4, 3, 0, "Network Service", webProcessKeep, ""},
	} {
		action, text := webProcessFailure(c.kind, c.reason, c.exit, c.description)
		if action != c.action || text != c.text {
			t.Errorf("kind %d reason %d: %d %q, want %d %q", c.kind, c.reason, action, text, c.action, c.text)
		}
	}
}

package websource_test

import (
	"errors"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWebViewReloadsAfterItsContentProcessEnds ends the engine's process showing a page, as the system does to reclaim memory: the app hears OnError wrapping ErrWebProcessGone, a pending Evaluate ends, and the view loads the page again (#4405).
func TestWebViewReloadsAfterItsContentProcessEnds(t *testing.T) {
	app, page := startPage(t, core.WebHTML(`<!doctype html><title>Process</title><body>page</body>`, ""))
	page.loaded(t, app, `"page"`, false)
	evaluated := make(chan error, 1)
	page.scope.Post(func() {
		page.ref.Evaluate("new Promise(() => {})", func(_ string, err error) { evaluated <- err })
	})
	app.Settle()
	app.EndWebProcess("id:page")
	app.WaitUntil(15*time.Second, func() bool {
		page.mu.Lock()
		defer page.mu.Unlock()
		return page.lastErr != nil
	})
	page.mu.Lock()
	heard, err := page.errors, page.lastErr
	page.errors, page.lastErr = nil, nil
	page.mu.Unlock()
	var webErr *core.WebError
	if len(heard) != 1 || !errors.As(err, &webErr) || !errors.Is(err, core.ErrWebProcessGone) {
		t.Fatalf("OnError heard %q, want one *WebError wrapping ErrWebProcessGone", heard)
	}
	select {
	case err := <-evaluated:
		if !errors.Is(err, core.ErrWebProcessGone) && !errors.Is(err, core.ErrWebPageLeft) {
			t.Errorf("the pending Evaluate ended with %v, want ErrWebProcessGone", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("the pending Evaluate did not end")
	}
	page.loaded(t, app, `"page"`, false)
}

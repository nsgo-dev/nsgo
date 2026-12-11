//go:build darwin && !ios

package apple

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSpotlightIndexAndActivityResolution(t *testing.T) {
	StartSearchIndex()
	host := driver.CurrentSearchIndexHost()
	if host == nil {
		t.Skip("CoreSpotlight indexing is unavailable in this environment")
	}

	item := driver.SearchItem{
		ID:       "nsgo-test-server-prod",
		Title:    "Production Server",
		Subtitle: "us-east-1 cluster",
		Keywords: []string{"prod", "ssh"},
		Link:     "myapp://servers/prod",
	}
	t.Cleanup(func() {
		_ = host.Remove([]string{item.ID})
	})

	if err := host.Index([]driver.SearchItem{item}); err != nil {
		t.Fatalf("host.Index: %v", err)
	}

	// Simulate a cold launch by clearing the in-memory cache so
	// SpotlightActivityLink must rehydrate from NSUserDefaults.
	spotlight.mu.Lock()
	spotlight.loaded = false
	spotlight.links = nil
	spotlight.mu.Unlock()

	var gotLink string
	WithPool(func() {
		act := objc.ID(Class("NSUserActivity")).Send(sel("alloc")).Send(sel("initWithActivityType:"), NSString(spotlightActionType))
		defer act.Send(sel("release"))
		info := objc.ID(Class("NSDictionary")).Send(
			sel("dictionaryWithObject:forKey:"),
			NSString(item.ID),
			NSString(spotlightActivityIdentifierKey),
		)
		act.Send(sel("setUserInfo:"), info)
		gotLink = SpotlightActivityLink(act)
	})
	if gotLink != item.Link {
		t.Fatalf("SpotlightActivityLink = %q, want %q", gotLink, item.Link)
	}

	// Non-Spotlight activities are ignored.
	var otherLink string
	WithPool(func() {
		act := objc.ID(Class("NSUserActivity")).Send(sel("alloc")).Send(sel("initWithActivityType:"), NSString("NSUserActivityTypeBrowsingWeb"))
		defer act.Send(sel("release"))
		otherLink = SpotlightActivityLink(act)
	})
	if otherLink != "" {
		t.Fatalf("non-Spotlight activity link = %q, want empty", otherLink)
	}

	if err := host.Remove([]string{item.ID}); err != nil {
		t.Fatalf("host.Remove: %v", err)
	}
	if link := lookupSpotlightLink(item.ID); link != "" {
		t.Fatalf("after Remove lookupSpotlightLink = %q, want empty", link)
	}
}

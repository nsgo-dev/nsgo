//go:build darwin && !ios

package apple

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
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
		act := ffi.GetIDOfID(ffi.GetID(objc.ID(Class("NSUserActivity")), sel("alloc")), sel("initWithActivityType:"), NSString(spotlightActionType))
		defer ffi.Send(act, sel("release"))
		info := ffi.GetIDOfIDID(objc.ID(Class("NSDictionary")), sel("dictionaryWithObject:forKey:"), NSString(item.ID), NSString(spotlightActivityIdentifierKey))
		ffi.SendID(act, sel("setUserInfo:"), info)
		gotLink = SpotlightActivityLink(act)
	})
	if gotLink != item.Link {
		t.Fatalf("SpotlightActivityLink = %q, want %q", gotLink, item.Link)
	}

	// Non-Spotlight activities are ignored.
	var otherLink string
	WithPool(func() {
		act := ffi.GetIDOfID(ffi.GetID(objc.ID(Class("NSUserActivity")), sel("alloc")), sel("initWithActivityType:"), NSString("NSUserActivityTypeBrowsingWeb"))
		defer ffi.Send(act, sel("release"))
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

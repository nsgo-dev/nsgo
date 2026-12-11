package driver

import (
	"errors"
	"sync"
	"sync/atomic"
)

// ErrSearchIndexUnavailable is what the search indexing API reports where no
// host indexes searchable items: a platform without Core Spotlight (such as
// tvOS, Android, Windows, Linux, the web, watchOS, HarmonyOS, mini programs or
// the terminal), or a call before the backend started.
var ErrSearchIndexUnavailable = errors.New("search indexing is unavailable")

// SearchItem is one object indexed with the system's search.
type SearchItem struct {
	ID       string
	Title    string
	Subtitle string
	Keywords []string
	Link     string
}

// SearchIndexHost is how core's search indexing reaches the platform outside
// any surface: Core Spotlight on macOS and iOS, or nsgotest's model.
type SearchIndexHost struct {
	// Index inserts or replaces items in the system search index.
	Index func(items []SearchItem) error
	// Remove deletes items by their IDs from the system search index.
	Remove func(ids []string) error
	// RemoveAll deletes every item this app indexed from the system search index.
	RemoveAll func() error
}

var searchIndex struct {
	sync.Mutex
	host *SearchIndexHost
}

// searchIndexTest is nsgotest's host, which takes the platform's place while a
// test owns it.
var searchIndexTest atomic.Pointer[SearchIndexHost]

// ConnectSearchIndex installs the platform's search index host, nil to
// disconnect it.
func ConnectSearchIndex(h *SearchIndexHost) {
	searchIndex.Lock()
	searchIndex.host = h
	searchIndex.Unlock()
}

// ConnectSearchIndexTest installs a test's search index host until the returned
// function disconnects it. The second result is false while another test owns
// it.
func ConnectSearchIndexTest(h *SearchIndexHost) (func(), bool) {
	if !searchIndexTest.CompareAndSwap(nil, h) {
		return nil, false
	}
	return func() { searchIndexTest.CompareAndSwap(h, nil) }, true
}

// CurrentSearchIndexHost is the test's host while a test owns it, else the
// platform's, nil where no host indexes searchable items.
func CurrentSearchIndexHost() *SearchIndexHost {
	if h := searchIndexTest.Load(); h != nil {
		return h
	}
	searchIndex.Lock()
	defer searchIndex.Unlock()
	return searchIndex.host
}

package windows

import (
	"container/list"
	"strings"
	"sync"
)

const (
	// frontmostNameCacheLimit bounds per-executable and per-AUMID display name
	// caches so long-running desktop sessions never grow memory unboundedly.
	frontmostNameCacheLimit = 256
	// frontmostAsyncConcurrency bounds concurrent off-UI-thread executable
	// version and shell display-name lookups during rapid app switching.
	frontmostAsyncConcurrency = 2
)

type stringCacheEntry struct {
	key   string
	value string
}

// boundedStringCache is a concurrency-safe LRU cache with a fixed entry limit.
type boundedStringCache struct {
	mu    sync.Mutex
	limit int
	order *list.List
	items map[string]*list.Element
}

func newBoundedStringCache(limit int) *boundedStringCache {
	if limit <= 0 {
		limit = frontmostNameCacheLimit
	}
	return &boundedStringCache{
		limit: limit,
		order: list.New(),
		items: make(map[string]*list.Element),
	}
}

func (c *boundedStringCache) get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, ok := c.items[key]; ok {
		c.order.MoveToFront(elem)
		return elem.Value.(stringCacheEntry).value, true
	}
	return "", false
}

func (c *boundedStringCache) put(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, ok := c.items[key]; ok {
		elem.Value = stringCacheEntry{key: key, value: value}
		c.order.MoveToFront(elem)
		return
	}
	elem := c.order.PushFront(stringCacheEntry{key: key, value: value})
	c.items[key] = elem
	for c.order.Len() > c.limit {
		oldest := c.order.Back()
		if oldest == nil {
			break
		}
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(stringCacheEntry).key)
	}
}

func (c *boundedStringCache) len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

func (c *boundedStringCache) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.order.Init()
	clear(c.items)
}

// exeFallbackName derives a display name from an executable path without file
// I/O, stripping its directory prefix and file extension on both Windows and
// POSIX path separators.
func exeFallbackName(path string) string {
	if path == "" {
		return ""
	}
	base := path
	if idx := strings.LastIndexAny(base, `\/`); idx >= 0 {
		base = base[idx+1:]
	}
	if dot := strings.LastIndexByte(base, '.'); dot > 0 {
		base = base[:dot]
	}
	return base
}

type frontmostLookupKey struct {
	packagedID string
	path       string
}

// frontmostNameLookup caches packaged and executable display names in bounded
// LRU caches and deduplicates asynchronous off-UI-thread lookups.
type frontmostNameLookup struct {
	apps     *boundedStringCache
	packaged *boundedStringCache

	mu       sync.Mutex
	inFlight map[frontmostLookupKey]struct{}
	sem      chan struct{}
}

func newFrontmostNameLookup(limit int) *frontmostNameLookup {
	return &frontmostNameLookup{
		apps:     newBoundedStringCache(limit),
		packaged: newBoundedStringCache(limit),
		inFlight: make(map[frontmostLookupKey]struct{}),
		sem:      make(chan struct{}, frontmostAsyncConcurrency),
	}
}

// cached checks whether packagedID/path already has a resolved name in memory
// without performing file or COM shell I/O.
func (l *frontmostNameLookup) cached(packagedID, path string) (string, bool) {
	if packagedID != "" {
		name, ok := l.packaged.get(packagedID)
		if !ok {
			return "", false
		}
		if name != "" {
			return name, true
		}
		if path == "" {
			return "", true
		}
	}
	if path == "" {
		return "", true
	}
	return l.apps.get(path)
}

// resolveSync returns the display name for packagedID/path, populating the
// bounded caches on a miss.
func (l *frontmostNameLookup) resolveSync(packagedID, path string, readPackaged, readFileDesc func(string) string) string {
	if packagedID != "" {
		name, ok := l.packaged.get(packagedID)
		if !ok {
			if readPackaged != nil {
				name = readPackaged(packagedID)
			}
			l.packaged.put(packagedID, name)
		}
		if name != "" {
			return name
		}
	}
	if path != "" {
		name, ok := l.apps.get(path)
		if !ok {
			if readFileDesc != nil {
				name = readFileDesc(path)
			}
			if name == "" {
				name = exeFallbackName(path)
			}
			l.apps.put(path, name)
		}
		if name != "" {
			return name
		}
	}
	return packagedID
}

// startAsync schedules an off-thread lookup for (packagedID, path) if one is
// not already in flight, invoking onDone with gen and the resolved name once
// complete. It reports whether a new asynchronous lookup was started.
func (l *frontmostNameLookup) startAsync(
	gen uint64,
	packagedID, path string,
	readPackaged, readFileDesc func(string) string,
	onDone func(gen uint64, name string),
) bool {
	if packagedID == "" && path == "" {
		return false
	}
	key := frontmostLookupKey{packagedID: packagedID, path: path}
	l.mu.Lock()
	if _, busy := l.inFlight[key]; busy {
		l.mu.Unlock()
		return false
	}
	l.inFlight[key] = struct{}{}
	l.mu.Unlock()

	go func() {
		l.sem <- struct{}{}
		defer func() {
			<-l.sem
			l.mu.Lock()
			delete(l.inFlight, key)
			l.mu.Unlock()
		}()
		name := l.resolveSync(packagedID, path, readPackaged, readFileDesc)
		if onDone != nil {
			onDone(gen, name)
		}
	}()
	return true
}

func (l *frontmostNameLookup) reset() {
	l.apps.clear()
	l.packaged.clear()
	l.mu.Lock()
	clear(l.inFlight)
	l.mu.Unlock()
}

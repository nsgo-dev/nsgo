//go:build darwin

package apple

import (
	"errors"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

const (
	coreSpotlightPath              = "/System/Library/Frameworks/CoreSpotlight.framework/CoreSpotlight"
	uniformTypeIdentifiersPath     = "/System/Library/Frameworks/UniformTypeIdentifiers.framework/UniformTypeIdentifiers"
	spotlightActionType            = "com.apple.corespotlightitem"
	spotlightActivityIdentifierKey = "kCSSearchableItemActivityIdentifier"
	spotlightDomainIdentifier      = "dev.oneo.nsgo.search"
	spotlightLinksDefaultsKey      = "NSGoSearchItemLinks"
	spotlightTimeout               = 15 * time.Second
)

var spotlight struct {
	once sync.Once
	mu   sync.Mutex
	// loaded is whether links has been hydrated from NSUserDefaults.
	loaded bool
	links  map[string]string
}

// StartSearchIndex loads CoreSpotlight and connects core's search indexing host
// when CSSearchableIndex reports indexing is available. Call it at app launch
// on macOS and iOS (not tvOS or watchOS); elsewhere Env.CanIndexItems stays
// false.
func StartSearchIndex() {
	spotlight.once.Do(func() {
		if _, err := loadOptional(coreSpotlightPath); err != nil {
			return
		}
		_, _ = loadOptional(uniformTypeIdentifiersPath)
		indexClass := Class("CSSearchableIndex")
		if indexClass == 0 || Class("CSSearchableItem") == 0 || Class("CSSearchableItemAttributeSet") == 0 {
			return
		}
		var available bool
		WithPool(func() {
			available = ffi.GetBool(objc.ID(indexClass), sel("isIndexingAvailable"))
		})
		if !available {
			return
		}
		driver.ConnectSearchIndex(&driver.SearchIndexHost{
			Index:     indexSpotlightItems,
			Remove:    removeSpotlightItems,
			RemoveAll: removeAllSpotlightItems,
		})
	})
}

// SpotlightActivityLink returns the app link for a Core Spotlight
// NSUserActivity (CSSearchableItemActionType), or "" when activity is not a
// Spotlight item or its ID is unknown.
func SpotlightActivityLink(activity objc.ID) string {
	if activity == 0 {
		return ""
	}
	if GoString(ffi.GetID(activity, sel("activityType"))) != spotlightActionType {
		return ""
	}
	userInfo := ffi.GetID(activity, sel("userInfo"))
	if userInfo == 0 {
		return ""
	}
	idObj := ffi.GetIDOfID(userInfo, sel("objectForKey:"), NSString(spotlightActivityIdentifierKey))
	if idObj == 0 {
		return ""
	}
	id := GoString(idObj)
	if id == "" {
		return ""
	}
	return lookupSpotlightLink(id)
}

func indexSpotlightItems(items []driver.SearchItem) error {
	var err error
	WithPool(func() {
		index := ffi.GetID(objc.ID(Class("CSSearchableIndex")), sel("defaultSearchableIndex"))
		if index == 0 {
			err = driver.ErrSearchIndexUnavailable
			return
		}
		arr := ffi.GetIDOfUint(objc.ID(Class("NSMutableArray")), sel("arrayWithCapacity:"), uint(len(items)))
		for _, it := range items {
			attrs := newSpotlightAttributeSet(it)
			if attrs == 0 {
				continue
			}
			csItem := ffi.GetIDOfIDIDID(ffi.GetID(objc.ID(Class("CSSearchableItem")), sel("alloc")), sel("initWithUniqueIdentifier:domainIdentifier:attributeSet:"), NSString(it.ID), NSString(spotlightDomainIdentifier), attrs)
			ffi.Send(attrs, sel("release"))
			if csItem != 0 {
				ffi.SendID(arr, sel("addObject:"), csItem)
				ffi.Send(csItem, sel("release"))
			}
		}
		err = awaitSpotlightCompletion(func(done objc.Block) {
			ffi.SendIDBlock(index, sel("indexSearchableItems:completionHandler:"), arr, done)
		})
	})
	if err == nil {
		recordSpotlightLinks(items)
	}
	return err
}

func removeSpotlightItems(ids []string) error {
	var err error
	WithPool(func() {
		index := ffi.GetID(objc.ID(Class("CSSearchableIndex")), sel("defaultSearchableIndex"))
		if index == 0 {
			err = driver.ErrSearchIndexUnavailable
			return
		}
		arr := ffi.GetIDOfUint(objc.ID(Class("NSMutableArray")), sel("arrayWithCapacity:"), uint(len(ids)))
		for _, id := range ids {
			ffi.SendID(arr, sel("addObject:"), NSString(id))
		}
		err = awaitSpotlightCompletion(func(done objc.Block) {
			ffi.SendIDBlock(index, sel("deleteSearchableItemsWithIdentifiers:completionHandler:"), arr, done)
		})
	})
	if err == nil {
		deleteSpotlightLinks(ids)
	}
	return err
}

func removeAllSpotlightItems() error {
	var err error
	WithPool(func() {
		index := ffi.GetID(objc.ID(Class("CSSearchableIndex")), sel("defaultSearchableIndex"))
		if index == 0 {
			err = driver.ErrSearchIndexUnavailable
			return
		}
		err = awaitSpotlightCompletion(func(done objc.Block) {
			ffi.SendBlock(index, sel("deleteAllSearchableItemsWithCompletionHandler:"), done)
		})
	})
	if err == nil {
		clearSpotlightLinks()
	}
	return err
}

func newSpotlightAttributeSet(it driver.SearchItem) objc.ID {
	attrClass := objc.ID(Class("CSSearchableItemAttributeSet"))
	var attrs objc.ID
	if utClass := Class("UTType"); utClass != 0 {
		if contentType := ffi.GetIDOfID(objc.ID(utClass), sel("typeWithIdentifier:"), NSString("public.content")); contentType != 0 {
			attrs = ffi.GetIDOfID(ffi.GetID(attrClass, sel("alloc")), sel("initWithContentType:"), contentType)
		}
	}
	if attrs == 0 {
		attrs = ffi.GetIDOfID(ffi.GetID(attrClass, sel("alloc")), sel("initWithItemContentType:"), NSString("public.content"))
	}
	if attrs == 0 {
		return 0
	}
	ffi.SendID(attrs, sel("setTitle:"), NSString(it.Title))
	if it.Subtitle != "" {
		ffi.SendID(attrs, sel("setContentDescription:"), NSString(it.Subtitle))
	}
	if len(it.Keywords) > 0 {
		kws := ffi.GetIDOfUint(objc.ID(Class("NSMutableArray")), sel("arrayWithCapacity:"), uint(len(it.Keywords)))
		for _, kw := range it.Keywords {
			ffi.SendID(kws, sel("addObject:"), NSString(kw))
		}
		ffi.SendID(attrs, sel("setKeywords:"), kws)
	}
	if u := ffi.GetIDOfID(objc.ID(Class("NSURL")), sel("URLWithString:"), NSString(it.Link)); u != 0 {
		ffi.SendID(attrs, sel("setContentURL:"), u)
	}
	return attrs
}

func awaitSpotlightCompletion(call func(done objc.Block)) error {
	ch := make(chan error, 1)
	block := objcblock.New(func(_ objc.Block, nsErr objc.ID) {
		if nsErr == 0 {
			ch <- nil
			return
		}
		msg := GoString(ffi.GetID(nsErr, sel("localizedDescription")))
		if msg == "" {
			msg = "Core Spotlight operation failed"
		}
		ch <- errors.New("apple: spotlight: " + msg)
	})
	call(block)
	ffi.BlockRelease(block)
	select {
	case err := <-ch:
		return err
	case <-time.After(spotlightTimeout):
		return errors.New("apple: spotlight: timed out waiting for Core Spotlight")
	}
}

func spotlightDefaults() objc.ID {
	return ffi.GetID(objc.ID(Class("NSUserDefaults")), sel("standardUserDefaults"))
}

// loadSpotlightLinksLocked hydrates spotlight.links from NSUserDefaults on
// first access so cold launches from a Spotlight result can resolve ID -> Link.
func loadSpotlightLinksLocked() {
	if spotlight.loaded {
		return
	}
	spotlight.loaded = true
	spotlight.links = map[string]string{}
	WithPool(func() {
		dict := ffi.GetIDOfID(spotlightDefaults(), sel("dictionaryForKey:"), NSString(spotlightLinksDefaultsKey))
		if dict == 0 {
			return
		}
		keys := ffi.GetID(dict, sel("allKeys"))
		ForEach(keys, func(k objc.ID) {
			id := GoString(k)
			if id == "" {
				return
			}
			if val := ffi.GetIDOfID(dict, sel("objectForKey:"), k); val != 0 && ffi.GetBoolOfID(val, sel("isKindOfClass:"), objc.ID(Class("NSString"))) {
				if link := GoString(val); link != "" {
					spotlight.links[id] = link
				}
			}
		})
	})
}

func saveSpotlightLinksLocked() {
	WithPool(func() {
		defs := spotlightDefaults()
		key := NSString(spotlightLinksDefaultsKey)
		if len(spotlight.links) == 0 {
			ffi.SendID(defs, sel("removeObjectForKey:"), key)
			return
		}
		dict := ffi.GetIDOfUint(objc.ID(Class("NSMutableDictionary")), sel("dictionaryWithCapacity:"), uint(len(spotlight.links)))
		for id, link := range spotlight.links {
			ffi.SendIDID(dict, sel("setObject:forKey:"), NSString(link), NSString(id))
		}
		ffi.SendIDID(defs, sel("setObject:forKey:"), dict, key)
	})
}

func recordSpotlightLinks(items []driver.SearchItem) {
	spotlight.mu.Lock()
	defer spotlight.mu.Unlock()
	loadSpotlightLinksLocked()
	for _, it := range items {
		spotlight.links[it.ID] = it.Link
	}
	saveSpotlightLinksLocked()
}

func deleteSpotlightLinks(ids []string) {
	spotlight.mu.Lock()
	defer spotlight.mu.Unlock()
	loadSpotlightLinksLocked()
	for _, id := range ids {
		delete(spotlight.links, id)
	}
	saveSpotlightLinksLocked()
}

func clearSpotlightLinks() {
	spotlight.mu.Lock()
	defer spotlight.mu.Unlock()
	spotlight.loaded = true
	spotlight.links = map[string]string{}
	saveSpotlightLinksLocked()
}

func lookupSpotlightLink(id string) string {
	spotlight.mu.Lock()
	defer spotlight.mu.Unlock()
	loadSpotlightLinksLocked()
	return spotlight.links[id]
}

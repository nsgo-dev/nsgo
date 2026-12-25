//go:build darwin

package apple

import (
	"errors"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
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
			available = objc.Send[bool](objc.ID(indexClass), sel("isIndexingAvailable"))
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
	if GoString(activity.Send(sel("activityType"))) != spotlightActionType {
		return ""
	}
	userInfo := activity.Send(sel("userInfo"))
	if userInfo == 0 {
		return ""
	}
	idObj := userInfo.Send(sel("objectForKey:"), NSString(spotlightActivityIdentifierKey))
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
		index := objc.ID(Class("CSSearchableIndex")).Send(sel("defaultSearchableIndex"))
		if index == 0 {
			err = driver.ErrSearchIndexUnavailable
			return
		}
		arr := objc.ID(Class("NSMutableArray")).Send(sel("arrayWithCapacity:"), uint(len(items)))
		for _, it := range items {
			attrs := newSpotlightAttributeSet(it)
			if attrs == 0 {
				continue
			}
			csItem := objc.ID(Class("CSSearchableItem")).Send(sel("alloc")).Send(
				sel("initWithUniqueIdentifier:domainIdentifier:attributeSet:"),
				NSString(it.ID),
				NSString(spotlightDomainIdentifier),
				attrs,
			)
			attrs.Send(sel("release"))
			if csItem != 0 {
				arr.Send(sel("addObject:"), csItem)
				csItem.Send(sel("release"))
			}
		}
		err = awaitSpotlightCompletion(func(done objc.Block) {
			index.Send(sel("indexSearchableItems:completionHandler:"), arr, done)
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
		index := objc.ID(Class("CSSearchableIndex")).Send(sel("defaultSearchableIndex"))
		if index == 0 {
			err = driver.ErrSearchIndexUnavailable
			return
		}
		arr := objc.ID(Class("NSMutableArray")).Send(sel("arrayWithCapacity:"), uint(len(ids)))
		for _, id := range ids {
			arr.Send(sel("addObject:"), NSString(id))
		}
		err = awaitSpotlightCompletion(func(done objc.Block) {
			index.Send(sel("deleteSearchableItemsWithIdentifiers:completionHandler:"), arr, done)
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
		index := objc.ID(Class("CSSearchableIndex")).Send(sel("defaultSearchableIndex"))
		if index == 0 {
			err = driver.ErrSearchIndexUnavailable
			return
		}
		err = awaitSpotlightCompletion(func(done objc.Block) {
			index.Send(sel("deleteAllSearchableItemsWithCompletionHandler:"), done)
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
		if contentType := objc.ID(utClass).Send(sel("typeWithIdentifier:"), NSString("public.content")); contentType != 0 {
			attrs = attrClass.Send(sel("alloc")).Send(sel("initWithContentType:"), contentType)
		}
	}
	if attrs == 0 {
		attrs = attrClass.Send(sel("alloc")).Send(sel("initWithItemContentType:"), NSString("public.content"))
	}
	if attrs == 0 {
		return 0
	}
	attrs.Send(sel("setTitle:"), NSString(it.Title))
	if it.Subtitle != "" {
		attrs.Send(sel("setContentDescription:"), NSString(it.Subtitle))
	}
	if len(it.Keywords) > 0 {
		kws := objc.ID(Class("NSMutableArray")).Send(sel("arrayWithCapacity:"), uint(len(it.Keywords)))
		for _, kw := range it.Keywords {
			kws.Send(sel("addObject:"), NSString(kw))
		}
		attrs.Send(sel("setKeywords:"), kws)
	}
	if u := objc.ID(Class("NSURL")).Send(sel("URLWithString:"), NSString(it.Link)); u != 0 {
		attrs.Send(sel("setContentURL:"), u)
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
		msg := GoString(nsErr.Send(sel("localizedDescription")))
		if msg == "" {
			msg = "Core Spotlight operation failed"
		}
		ch <- errors.New("apple: spotlight: " + msg)
	})
	call(block)
	block.Release()
	select {
	case err := <-ch:
		return err
	case <-time.After(spotlightTimeout):
		return errors.New("apple: spotlight: timed out waiting for Core Spotlight")
	}
}

func spotlightDefaults() objc.ID {
	return objc.ID(Class("NSUserDefaults")).Send(sel("standardUserDefaults"))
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
		dict := spotlightDefaults().Send(sel("dictionaryForKey:"), NSString(spotlightLinksDefaultsKey))
		if dict == 0 {
			return
		}
		keys := dict.Send(sel("allKeys"))
		ForEach(keys, func(k objc.ID) {
			id := GoString(k)
			if id == "" {
				return
			}
			if val := dict.Send(sel("objectForKey:"), k); val != 0 && objc.Send[bool](val, sel("isKindOfClass:"), objc.ID(Class("NSString"))) {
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
			defs.Send(sel("removeObjectForKey:"), key)
			return
		}
		dict := objc.ID(Class("NSMutableDictionary")).Send(sel("dictionaryWithCapacity:"), uint(len(spotlight.links)))
		for id, link := range spotlight.links {
			dict.Send(sel("setObject:forKey:"), NSString(link), NSString(id))
		}
		defs.Send(sel("setObject:forKey:"), dict, key)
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

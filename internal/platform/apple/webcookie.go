//go:build darwin

package apple

import (
	"fmt"
	"strings"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

const webKitPath = "/System/Library/Frameworks/WebKit.framework/WebKit"

// WebCookies carries out an ItemWebCookies in WKWebsiteDataStore's default store or a named persistent store (macOS 14+ / iOS 17+): it sets the cookies, lists them, removes every type of website data, or removes a named data store from disk, and answers once WebKit has. The store exists without a web view, and WebKit writes it to disk, so a cookie with an expiry outlives the app. A target without WebKit, tvOS, has no store.
func WebCookies(id uint32, r driver.WebCookiesRequest, dispatch func(driver.Event)) {
	if _, err := purego.Dlopen(webKitPath, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		dispatch(driver.NoWebCookies(&driver.MountItem{Count: id}))
		return
	}
	loadWebKit()
	if r.Op == driver.WebCookiesDelete {
		if r.DataStore == "" {
			dispatch(driver.Event{Kind: driver.EventWebCookies, Count: id, Text: "nsgo: cannot delete the default web view data store"})
			return
		}
		deleteWebDataStore(id, r.DataStore, dispatch)
		return
	}
	store, ok := webDataStoreForName(r.DataStore)
	if !ok {
		dispatch(driver.Event{Kind: driver.EventWebCookies, Count: id, Text: driver.NoWebDataStore})
		return
	}
	switch r.Op {
	case driver.WebCookiesList:
		// Named WKWebsiteDataStore instances are autoreleased; retain store and its cookie store until the async WebKit callbacks finish.
		ffi.Send(store, sel("retain"))
		cookies := ffi.GetID(ffi.GetID(store, sel("httpCookieStore")), sel("retain"))
		launchNetworkProcess(store, func() {
			defer ffi.Send(store, sel("release"))
			defer ffi.Send(cookies, sel("release"))
			listWebCookies(id, cookies, r.Filter, dispatch)
		})
	case driver.WebCookiesClear:
		clearWebsiteData(id, store, dispatch)
	default:
		setWebCookies(id, ffi.GetID(store, sel("httpCookieStore")), r.Cookies, dispatch)
	}
}

// hasLiveWebDataStore reports whether any mounted WKWebView currently uses dataStore.
func hasLiveWebDataStore(dataStore string) bool {
	for _, w := range webHandlers {
		if w != nil && w.web != 0 && !w.config.Incognito && w.config.DataStore == dataStore {
			return true
		}
	}
	return false
}

// deleteWebDataStore removes the named persistent WKWebsiteDataStore from disk via removeDataStoreForIdentifier:completionHandler: (macOS 14+ / iOS 17+).
// When no mounted view uses name anymore, WebKit may still report "in use" briefly while its network/web processes finish releasing the store, so it retries briefly in that case.
func deleteWebDataStore(id uint32, name string, dispatch func(driver.Event)) {
	cls := objc.ID(Class("WKWebsiteDataStore"))
	if !responds(cls, "removeDataStoreForIdentifier:completionHandler:") {
		dispatch(driver.Event{Kind: driver.EventWebCookies, Count: id, Text: driver.NoWebDataStore})
		return
	}
	uuidStr := driver.WebDataStoreUUID(name)
	var attempt func(retries int)
	attempt = func(retries int) {
		uuid := nsUUID(uuidStr)
		if uuid == 0 {
			dispatch(driver.Event{Kind: driver.EventWebCookies, Count: id, Text: driver.NoWebDataStore})
			return
		}
		defer ffi.Send(uuid, sel("release"))
		done := objcblock.New(func(_ objc.Block, nsErr objc.ID) {
			var text string
			var inUse bool
			if nsErr != 0 {
				text = GoString(ffi.GetID(nsErr, sel("localizedDescription")))
				if text == "" {
					text = "nsgo: WebKit could not delete the data store"
				}
				// WebKit reports WKWebSiteDataStore / "Data store is in use (by network process)" briefly while an unmounted WKWebView's network process finishes shutting down.
				domain := GoString(ffi.GetID(nsErr, sel("domain")))
				inUse = (domain == "WKWebSiteDataStore" || domain == "WKErrorDomain" || strings.Contains(strings.ToLower(text), "in use")) &&
					retries > 0
			}
			OnMain(func() {
				if inUse && !hasLiveWebDataStore(name) {
					time.AfterFunc(50*time.Millisecond, func() {
						OnMain(func() { attempt(retries - 1) })
					})
					return
				}
				dispatch(driver.Event{Kind: driver.EventWebCookies, Count: id, Text: text})
			})
		})
		ffi.SendIDBlock(cls, sel("removeDataStoreForIdentifier:completionHandler:"), uuid, done)
		ffi.BlockRelease(done)
	}
	// Run on the next main-thread turn so any WKWebView closed earlier in the same mount batch has drained from the current autorelease pool.
	OnMain(func() { attempt(60) })
}

// prepareHTTPCookies builds every NSHTTPCookie before any is written to WebKit, failing the whole batch if Foundation refuses any cookie.
func prepareHTTPCookies(cookies []driver.WebCookie, build func(driver.WebCookie) objc.ID) ([]objc.ID, string) {
	built := make([]objc.ID, len(cookies))
	for i, c := range cookies {
		cookie := build(c)
		if cookie == 0 {
			return nil, fmt.Sprintf("nsgo: Foundation refused the cookie %q of %s", c.Name, c.Domain)
		}
		built[i] = cookie
	}
	return built, ""
}

// setWebCookies sets each of cookies in store and answers once WebKit has taken them all, building every cookie before writing any.
func setWebCookies(id uint32, store objc.ID, cookies []driver.WebCookie, dispatch func(driver.Event)) {
	built, failure := prepareHTTPCookies(cookies, httpCookie)
	if failure != "" {
		dispatch(driver.Event{Kind: driver.EventWebCookies, Count: id, Text: failure})
		return
	}
	if len(built) == 0 {
		dispatch(driver.Event{Kind: driver.EventWebCookies, Count: id})
		return
	}
	pending := len(built)
	ffi.Send(store, sel("retain"))
	finish := func() {
		if pending--; pending == 0 {
			ffi.Send(store, sel("release"))
			dispatch(driver.Event{Kind: driver.EventWebCookies, Count: id})
		}
	}
	for _, cookie := range built {
		// WebKit calls the handler on the main thread; OnMain keeps the count there whatever it does.
		set := objcblock.New(func(objc.Block) { OnMain(finish) })
		ffi.SendIDBlock(store, sel("setCookie:completionHandler:"), cookie, set)
		ffi.BlockRelease(set)
	}
}

// launchNetworkProcess calls next once store's network process, which holds the cookies WebKit kept on disk, runs. WebKit before 313745@main (https://webkit.org/b/315310), macOS 15's among it, answers getAllCookies: with no cookies while that process has not started, which it does with the app's first web view or a request that needs it, so a listing before any web view showed missed every cookie of an earlier run; fetching the store's cookie records starts it on a persistent store, and setCookie: and removeDataOfTypes: start it themselves.
func launchNetworkProcess(store objc.ID, next func()) {
	types := ffi.GetIDOfID(objc.ID(Class("NSSet")), sel("setWithObject:"), Global(webKitPath, "WKWebsiteDataTypeCookies"))
	fetched := objcblock.New(func(objc.Block, objc.ID) { next() })
	ffi.SendIDBlock(store, sel("fetchDataRecordsOfTypes:completionHandler:"), types, fetched)
	ffi.BlockRelease(fetched)
}

// listWebCookies answers with the cookies of store that f picks, which getAllCookies: lists whole for FilterWebCookies to filter.
func listWebCookies(id uint32, store objc.ID, f driver.WebCookieFilter, dispatch func(driver.Event)) {
	ffi.Send(store, sel("retain"))
	list := objcblock.New(func(_ objc.Block, all objc.ID) {
		// The array is WebKit's for the block's run alone, so its cookies are read here.
		n := ffi.GetUint(all, sel("count"))
		cookies := make([]driver.WebCookie, 0, n)
		for i := range n {
			cookies = append(cookies, webCookie(ffi.GetIDOfUint(all, sel("objectAtIndex:"), i)))
		}
		OnMain(func() {
			ffi.Send(store, sel("release"))
			dispatch(driver.Event{Kind: driver.EventWebCookies, Count: id, Data: driver.FilterWebCookies(cookies, f, time.Now())})
		})
	})
	ffi.SendBlock(store, sel("getAllCookies:"), list)
	ffi.BlockRelease(list)
}

// clearWebsiteData removes every type of website data store holds, over all time, and answers once WebKit has.
func clearWebsiteData(id uint32, store objc.ID, dispatch func(driver.Event)) {
	ffi.Send(store, sel("retain"))
	types := ffi.GetID(objc.ID(Class("WKWebsiteDataStore")), sel("allWebsiteDataTypes"))
	since := ffi.GetID(objc.ID(Class("NSDate")), sel("distantPast"))
	done := objcblock.New(func(objc.Block) {
		OnMain(func() {
			ffi.Send(store, sel("release"))
			dispatch(driver.Event{Kind: driver.EventWebCookies, Count: id})
		})
	})
	ffi.SendIDIDBlock(store, sel("removeDataOfTypes:modifiedSince:completionHandler:"), types, since, done)
	ffi.BlockRelease(done)
}

// webCookie reads an NSHTTPCookie. Foundation has a policy for SameSite Lax and Strict alone, so a cookie set with None, like one without the attribute, reads as WebSameSiteDefault.
func webCookie(cookie objc.ID) driver.WebCookie {
	str := func(name string) string { return GoString(ffi.GetID(cookie, sel(name))) }
	flag := func(name string) bool { return ffi.GetBool(cookie, sel(name)) }
	c := driver.WebCookie{Name: str("name"), Value: str("value"), Domain: str("domain"), Path: str("path"), Secure: flag("isSecure"), HTTPOnly: flag("isHTTPOnly")}
	if !flag("isSessionOnly") {
		if at := ffi.GetID(cookie, sel("expiresDate")); at != 0 {
			seconds := ffi.GetFloat(at, sel("timeIntervalSince1970"))
			whole := int64(seconds)
			c.Expires = time.Unix(whole, int64((seconds-float64(whole))*1e9)).UTC()
		}
	}
	switch str("sameSitePolicy") {
	case "lax":
		c.SameSite = driver.WebSameSiteLax
	case "strict":
		c.SameSite = driver.WebSameSiteStrict
	}
	return c
}

// httpCookie returns c as an autoreleased NSHTTPCookie, 0 when Foundation refuses it. A session cookie is one to discard, and SameSite None leaves the policy out, as Foundation has none for it and WebKit restricts no cookie without one.
func httpCookie(c driver.WebCookie) objc.ID {
	props := ffi.GetID(objc.ID(Class("NSMutableDictionary")), sel("dictionary"))
	set := func(key string, value objc.ID) {
		if k := Global(foundationPath, key); k != 0 && value != 0 {
			ffi.SendIDID(props, sel("setObject:forKey:"), value, k)
		}
	}
	yes := NSString("TRUE")
	set("NSHTTPCookieName", NSString(c.Name))
	set("NSHTTPCookieValue", NSString(c.Value))
	set("NSHTTPCookieDomain", NSString(c.Domain))
	set("NSHTTPCookiePath", NSString(c.CookiePath()))
	if c.Expires.IsZero() {
		set("NSHTTPCookieDiscard", yes)
	} else {
		// Cookie dates extend beyond UnixNano's 1678–2262 range.
		seconds := float64(c.Expires.Unix()) + float64(c.Expires.Nanosecond())/1e9
		set("NSHTTPCookieExpires", ffi.GetIDOfFloat(objc.ID(Class("NSDate")), sel("dateWithTimeIntervalSince1970:"), seconds))
	}
	if c.Secure {
		set("NSHTTPCookieSecure", yes)
	}
	if c.HTTPOnly {
		// Foundation exports no key for it; CFNetwork reads the attribute's name, as it parses Set-Cookie.
		ffi.SendIDID(props, sel("setObject:forKey:"), yes, NSString("HttpOnly"))
	}
	switch c.SameSite {
	case driver.WebSameSiteLax:
		set("NSHTTPCookieSameSitePolicy", Global(foundationPath, "NSHTTPCookieSameSiteLax"))
	case driver.WebSameSiteStrict:
		set("NSHTTPCookieSameSitePolicy", Global(foundationPath, "NSHTTPCookieSameSiteStrict"))
	}
	return ffi.GetIDOfID(objc.ID(Class("NSHTTPCookie")), sel("cookieWithProperties:"), props)
}

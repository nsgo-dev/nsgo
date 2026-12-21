//go:build linux && !android

package linux

import (
	"os"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The cookie store's calls, bound with the rest of WebKitGTK (bindWebCookies).

func bindWebCookies(webkit, soup uintptr) {
	if _, err := purego.Dlsym(webkit, "webkit_cookie_manager_get_all_cookies"); err == nil {
		bindSym(&ffi.Sym.WebkitCookieManagerGetAllCookies, webkit, "webkit_cookie_manager_get_all_cookies")
		bindSym(&ffi.Sym.WebkitCookieManagerGetAllCookiesFinish, webkit, "webkit_cookie_manager_get_all_cookies_finish")
	}
	bindSym(&ffi.Sym.WebkitNetworkSessionGetWebsiteDataManager, webkit, "webkit_network_session_get_website_data_manager")
	bindSym(&ffi.Sym.WebkitWebsiteDataManagerClear, webkit, "webkit_website_data_manager_clear")
	bindSym(&ffi.Sym.WebkitWebsiteDataManagerClearFinish, webkit, "webkit_website_data_manager_clear_finish")
	bindSym(&ffi.Sym.SoupCookieGetName, soup, "soup_cookie_get_name")
	bindSym(&ffi.Sym.SoupCookieGetValue, soup, "soup_cookie_get_value")
	bindSym(&ffi.Sym.SoupCookieGetDomain, soup, "soup_cookie_get_domain")
	bindSym(&ffi.Sym.SoupCookieGetPath, soup, "soup_cookie_get_path")
	bindSym(&ffi.Sym.SoupCookieGetExpires, soup, "soup_cookie_get_expires")
	bindSym(&ffi.Sym.SoupCookieGetSecure, soup, "soup_cookie_get_secure")
	bindSym(&ffi.Sym.SoupCookieGetHttpOnly, soup, "soup_cookie_get_http_only")
	bindSym(&ffi.Sym.SoupCookieGetSameSitePolicy, soup, "soup_cookie_get_same_site_policy")
	bindSym(&ffi.Sym.SoupCookieSetExpires, soup, "soup_cookie_set_expires")
	bindSym(&ffi.Sym.SoupTldDomainIsPublicSuffix, soup, "soup_tld_domain_is_public_suffix")
	bindSym(&ffi.Sym.GHostnameIsIpAddress, glibLib, "g_hostname_is_ip_address")
	bindSym(&ffi.Sym.GDateTimeToUnix, glibLib, "g_date_time_to_unix")
	bindSym(&ffi.Sym.GDateTimeNewFromUnixUtc, glibLib, "g_date_time_new_from_unix_utc")
	bindSym(&ffi.Sym.GDateTimeUnref, glibLib, "g_date_time_unref")
	bindSym(&ffi.Sym.WebkitCookieManagerAddCookie, webkit, "webkit_cookie_manager_add_cookie")
	bindSym(&ffi.Sym.WebkitCookieManagerAddCookieFinish, webkit, "webkit_cookie_manager_add_cookie_finish")
	bindSym(&ffi.Sym.SoupCookieNew, soup, "soup_cookie_new")
	bindSym(&ffi.Sym.SoupCookieSetSecure, soup, "soup_cookie_set_secure")
	bindSym(&ffi.Sym.SoupCookieSetHttpOnly, soup, "soup_cookie_set_http_only")
	bindSym(&ffi.Sym.SoupCookieSetSameSitePolicy, soup, "soup_cookie_set_same_site_policy")
	bindSym(&ffi.Sym.SoupCookieFree, soup, "soup_cookie_free")
}

// webCookies carries out an ItemWebCookies in the app's network session (or a named DataStore's), which keeps cookies in its SQLite file (webSessionFor), so it needs no web view: it sets cookies or lists them in its cookie manager, clears every type of data its website data manager keeps, or deletes a named store, and answers once WebKit has.
func (w *window) webCookies(id uint32, r driver.WebCookiesRequest) {
	answer := func(ev driver.Event) {
		if !w.closing.Load() {
			ev.Kind, ev.Count = driver.EventWebCookies, id
			w.engine.Dispatch(ev)
		}
	}
	if r.Op == driver.WebCookiesDelete {
		if r.DataStore == "" {
			answer(driver.Event{Text: "nsgo: cannot delete the default web view data store"})
			return
		}
		w.deleteWebsiteDataStore(r.DataStore, answer)
		return
	}
	if err := openWebKit(); err != nil {
		answer(driver.Event{Text: "nsgo: " + err.Error()})
		return
	}
	session := w.webSessionFor(r.DataStore)
	if r.Op == driver.WebCookiesClear {
		clearWebsiteData(session, answer)
		return
	}
	manager := ffi.WebkitNetworkSessionGetCookieManager(session)
	if manager == 0 {
		answer(driver.Event{Text: "nsgo: WebKitGTK's network session has no cookie manager"})
		return
	}
	if r.Op == driver.WebCookiesList {
		listWebCookies(manager, r.Filter, answer)
		return
	}
	setWebCookies(manager, r.Cookies, answer)
}

// deleteWebsiteDataStore clears any live session for dataStore, evicts it from webSessions and removes its data and cache folders from disk.
func (w *window) deleteWebsiteDataStore(dataStore string, answer func(driver.Event)) {
	key := webSessionKey{appID: w.appID, dataStore: dataStore}
	data, cache := webStoreFolders(w.appID, dataStore)
	removeDirs := func() error {
		err1 := os.RemoveAll(data)
		err2 := os.RemoveAll(cache)
		if err1 != nil {
			return err1
		}
		return err2
	}
	if session := webSessions[key]; session != 0 {
		delete(webSessions, key)
		clearWebsiteData(session, func(ev driver.Event) {
			gObjectUnref(session)
			if err := removeDirs(); err != nil && ev.Text == "" {
				ev.Text = "nsgo: " + err.Error()
			}
			answer(ev)
		})
		return
	}
	if err := removeDirs(); err != nil {
		answer(driver.Event{Text: "nsgo: " + err.Error()})
		return
	}
	answer(driver.Event{})
}

// setWebCookies adds cookies in manager and answers once WebKit has added them all, rejecting any cookie libsoup would refuse or silently drop before writing any.
func setWebCookies(manager uintptr, cookies []driver.WebCookie, answer func(driver.Event)) {
	isIP := func(d string) bool { return ffi.GHostnameIsIpAddress(cstr(d)) != 0 }
	isPublicSuffix := func(d string) bool { return ffi.SoupTldDomainIsPublicSuffix(cstr(d)) != 0 }
	built, failure := prepareSoupCookies(cookies, isIP, isPublicSuffix, soupCookie, ffi.SoupCookieFree)
	if failure != "" {
		answer(driver.Event{Text: failure})
		return
	}
	if len(built) == 0 {
		answer(driver.Event{})
		return
	}
	pending := len(built)
	finish := func(text string) {
		if failure == "" {
			failure = text
		}
		if pending--; pending == 0 {
			answer(driver.Event{Text: failure})
		}
	}
	for i, cookie := range built {
		name := cookies[i].Name
		ffi.WebkitCookieManagerAddCookie(manager, cookie, 0, cbAsync, async(func(source, result uintptr) {
			var gerr uintptr
			if ffi.WebkitCookieManagerAddCookieFinish(source, result, uintptr(unsafe.Pointer(&gerr))) != 0 {
				finish("")
				return
			}
			text := "nsgo: WebKitGTK did not add the cookie " + name
			if err := dialogError(gerr); err != nil {
				text = "nsgo: " + err.Error()
			}
			finish(text)
		}))
		// WebKit copies the cookie as it is added.
		ffi.SoupCookieFree(cookie)
	}
}

// listWebCookies answers with the cookies of manager that f picks, which webkit_cookie_manager_get_all_cookies lists whole for FilterWebCookies to filter.
func listWebCookies(manager uintptr, f driver.WebCookieFilter, answer func(driver.Event)) {
	if ffi.Sym.WebkitCookieManagerGetAllCookies == 0 {
		answer(driver.Event{Text: "nsgo: listing web view cookies needs WebKitGTK 2.42 or later"})
		return
	}
	ffi.WebkitCookieManagerGetAllCookies(manager, 0, cbAsync, async(func(source, result uintptr) {
		var gerr uintptr
		list := ffi.WebkitCookieManagerGetAllCookiesFinish(source, result, uintptr(unsafe.Pointer(&gerr)))
		if gerr != 0 {
			text := "nsgo: WebKitGTK did not list the cookies"
			if err := dialogError(gerr); err != nil {
				text = "nsgo: " + err.Error()
			}
			answer(driver.Event{Text: text})
			return
		}
		var cookies []driver.WebCookie
		// The list and its cookies are the caller's (transfer full).
		for node := list; node != 0; {
			n := (*gListNode)(cPointer(node))
			cookies = append(cookies, webCookie(n.data))
			ffi.SoupCookieFree(n.data)
			node = n.next
		}
		ffi.GListFree(list)
		answer(driver.Event{Data: driver.FilterWebCookies(cookies, f, time.Now())})
	}))
}

// gListNode is a GList's node.
type gListNode struct {
	data, next, prev uintptr
}

// webCookie reads a SoupCookie, whose domain has the leading dot of a cookie every host under it shares.
func webCookie(cookie uintptr) driver.WebCookie {
	c := driver.WebCookie{Name: goString(ffi.SoupCookieGetName(cookie)), Value: goString(ffi.SoupCookieGetValue(cookie)), Domain: goString(ffi.SoupCookieGetDomain(cookie)),
		Path: goString(ffi.SoupCookieGetPath(cookie)), Secure: ffi.SoupCookieGetSecure(cookie) != 0, HTTPOnly: ffi.SoupCookieGetHttpOnly(cookie) != 0}
	// libsoup 3's expiry is a GDateTime it keeps, NULL for a session cookie.
	if at := ffi.SoupCookieGetExpires(cookie); at != 0 {
		c.Expires = time.Unix(ffi.GDateTimeToUnix(at), 0).UTC()
	}
	switch ffi.SoupCookieGetSameSitePolicy(cookie) {
	case soupSameSiteLax:
		c.SameSite = driver.WebSameSiteLax
	case soupSameSiteStrict:
		c.SameSite = driver.WebSameSiteStrict
	case soupSameSiteNone:
		c.SameSite = driver.WebSameSiteNone
	}
	return c
}

// webkitWebsiteDataAll is WEBKIT_WEBSITE_DATA_ALL as WebKitGTK 2.56's 6.0 API has it, with file system storage; an older one ignores the types it has not.
const webkitWebsiteDataAll = 1<<13 - 1

// clearWebsiteData removes every type of website data session keeps, over all time (a timespan of 0), and answers once WebKit has.
func clearWebsiteData(session uintptr, answer func(driver.Event)) {
	manager := ffi.WebkitNetworkSessionGetWebsiteDataManager(session)
	if manager == 0 {
		answer(driver.Event{Text: "nsgo: WebKitGTK's network session has no website data manager"})
		return
	}
	ffi.WebkitWebsiteDataManagerClear(manager, webkitWebsiteDataAll, 0, 0, cbAsync, async(func(source, result uintptr) {
		var gerr uintptr
		if ffi.WebkitWebsiteDataManagerClearFinish(source, result, uintptr(unsafe.Pointer(&gerr))) != 0 {
			answer(driver.Event{})
			return
		}
		text := "nsgo: WebKitGTK did not clear the website data"
		if err := dialogError(gerr); err != nil {
			text = "nsgo: " + err.Error()
		}
		answer(driver.Event{Text: text})
	}))
}

// SoupSameSitePolicy
const (
	soupSameSiteNone   = 0
	soupSameSiteLax    = 1
	soupSameSiteStrict = 2
)

// soupCookie returns c as a SoupCookie the caller frees, 0 when libsoup refuses it. libsoup's domain takes the leading dot of a cookie every host under it shares, as c's does, and a max age of -1 makes a session cookie.
func soupCookie(c driver.WebCookie) uintptr {
	maxAge := soupCookieMaxAge(c.Expires, time.Now())
	cookie := ffi.SoupCookieNew(cstr(c.Name), cstr(c.Value), cstr(c.Domain), cstr(c.CookiePath()), maxAge)
	if cookie == 0 {
		return 0
	}
	if maxAge > 0 {
		// The max age counts from now, so it would end the cookie up to a second early; the expiry itself is the second asked for.
		if at := ffi.GDateTimeNewFromUnixUtc(c.Expires.Unix()); at != 0 {
			ffi.SoupCookieSetExpires(cookie, at)
			ffi.GDateTimeUnref(at)
		}
	}
	ffi.SoupCookieSetSecure(cookie, boolInt(c.Secure))
	ffi.SoupCookieSetHttpOnly(cookie, boolInt(c.HTTPOnly))
	switch c.SameSite {
	case driver.WebSameSiteLax:
		ffi.SoupCookieSetSameSitePolicy(cookie, soupSameSiteLax)
	case driver.WebSameSiteStrict:
		ffi.SoupCookieSetSameSitePolicy(cookie, soupSameSiteStrict)
	case driver.WebSameSiteNone:
		ffi.SoupCookieSetSameSitePolicy(cookie, soupSameSiteNone)
	}
	return cookie
}

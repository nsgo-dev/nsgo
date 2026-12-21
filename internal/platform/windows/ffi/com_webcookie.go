//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of webcookie.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type webcookieMethods interface {
	//c0:slot 8
	CookieGetExpires(self uintptr, expires *float64) uintptr
	//c0:slot 12
	CookieGetSameSite(self uintptr, sameSite *int32) uintptr
	//c0:slot 3
	CookieListGetCount(self uintptr, value *uint32) uintptr
	//c0:slot 4
	CookieListGetValueAtIndex(self uintptr, index uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	CookieManagerAddOrUpdateCookie(self uintptr, cookie uintptr) uintptr
	//c0:slot 3
	CookieManagerCreateCookie(self uintptr, name *uint16, value *uint16, domain *uint16, path *uint16, cookie unsafe.Pointer) uintptr
	//c0:slot 9
	CookieManagerDeleteByKey(self uintptr, name *uint16, domain *uint16, path *uint16) uintptr
	//c0:slot 5
	CookieManagerGetCookies(self uintptr, uri *uint16, handler uintptr) uintptr
	//c0:slot 9
	CookiePutExpires(self uintptr, expires float64) uintptr
	//c0:slot 11
	CookiePutIsHttpOnly(self uintptr, isHttpOnly uintptr) uintptr
	//c0:slot 15
	CookiePutIsSecure(self uintptr, isSecure uintptr) uintptr
	//c0:slot 13
	CookiePutSameSite(self uintptr, sameSite uintptr) uintptr
	//c0:slot 12
	ProfileClearBrowsingDataAll(self uintptr, handler uintptr) uintptr
	//c0:slot 105
	Web13GetProfile(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 66
	Web2GetCookieManager(self uintptr, cookieManager unsafe.Pointer) uintptr
}

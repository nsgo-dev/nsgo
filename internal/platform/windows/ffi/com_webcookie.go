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
	CookieGetSameSite(self uintptr, policy *int32) uintptr
	//c0:slot 3
	CookieListGetCount(self uintptr, count *uint32) uintptr
	//c0:slot 4
	CookieListGetValueAtIndex(self uintptr, i uintptr, c unsafe.Pointer) uintptr
	//c0:slot 6
	CookieManagerAddOrUpdateCookie(self uintptr, cookie uintptr) uintptr
	//c0:slot 3
	CookieManagerCreateCookie(self uintptr, a0 *uint16, a1 *uint16, a2 *uint16, a3 *uint16, cookie unsafe.Pointer) uintptr
	//c0:slot 9
	CookieManagerDeleteByKey(self uintptr, a0 *uint16, a1 *uint16, a2 *uint16) uintptr
	//c0:slot 5
	CookieManagerGetCookies(self uintptr, a0 *uint16, h uintptr) uintptr
	//c0:slot 9
	CookiePutExpires(self uintptr, a0 float64) uintptr
	//c0:slot 11
	CookiePutIsHttpOnly(self uintptr, a0 uintptr) uintptr
	//c0:slot 15
	CookiePutIsSecure(self uintptr, a0 uintptr) uintptr
	//c0:slot 13
	CookiePutSameSite(self uintptr, policy uintptr) uintptr
	//c0:slot 12
	ProfileClearBrowsingDataAll(self uintptr, h uintptr) uintptr
	//c0:slot 105
	Web13GetProfile(self uintptr, profile unsafe.Pointer) uintptr
	//c0:slot 66
	Web2GetCookieManager(self uintptr, manager unsafe.Pointer) uintptr
}

//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func CookieGetExpires(self uintptr, expires *float64) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(expires)))
}

func CookieGetSameSite(self uintptr, sameSite *int32) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(sameSite)))
}

func CookieListGetCount(self uintptr, value *uint32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(value)))
}

func CookieListGetValueAtIndex(self uintptr, index uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 4, index, uintptr(value))
}

func CookieManagerAddOrUpdateCookie(self uintptr, cookie uintptr) uintptr {
	return comCall(self, 6, cookie)
}

func CookieManagerCreateCookie(self uintptr, name *uint16, value *uint16, domain *uint16, path *uint16, cookie unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(value)), uintptr(unsafe.Pointer(domain)), uintptr(unsafe.Pointer(path)), uintptr(cookie))
}

func CookieManagerDeleteByKey(self uintptr, name *uint16, domain *uint16, path *uint16) uintptr {
	return comCall(self, 9, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(domain)), uintptr(unsafe.Pointer(path)))
}

func CookieManagerGetCookies(self uintptr, uri *uint16, handler uintptr) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(uri)), handler)
}

func CookiePutExpires(self uintptr, expires float64) uintptr {
	return comCall(self, 9, uintptr(uint32(math.Float64bits(expires))), uintptr(math.Float64bits(expires)>>32))
}

func CookiePutIsHttpOnly(self uintptr, isHttpOnly uintptr) uintptr {
	return comCall(self, 11, isHttpOnly)
}

func CookiePutIsSecure(self uintptr, isSecure uintptr) uintptr {
	return comCall(self, 15, isSecure)
}

func CookiePutSameSite(self uintptr, sameSite uintptr) uintptr {
	return comCall(self, 13, sameSite)
}

func ProfileClearBrowsingDataAll(self uintptr, handler uintptr) uintptr {
	return comCall(self, 12, handler)
}

func Web13GetProfile(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 105, uintptr(value))
}

func Web2GetCookieManager(self uintptr, cookieManager unsafe.Pointer) uintptr {
	return comCall(self, 66, uintptr(cookieManager))
}

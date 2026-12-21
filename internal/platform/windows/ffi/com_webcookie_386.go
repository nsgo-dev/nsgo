//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func CookieGetExpires(self uintptr, expires *float64) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(expires)))
}

func CookieGetSameSite(self uintptr, policy *int32) uintptr {
	return comCall(self, 12, uintptr(unsafe.Pointer(policy)))
}

func CookieListGetCount(self uintptr, count *uint32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(count)))
}

func CookieListGetValueAtIndex(self uintptr, i uintptr, c unsafe.Pointer) uintptr {
	return comCall(self, 4, i, uintptr(c))
}

func CookieManagerAddOrUpdateCookie(self uintptr, cookie uintptr) uintptr {
	return comCall(self, 6, cookie)
}

func CookieManagerCreateCookie(self uintptr, a0 *uint16, a1 *uint16, a2 *uint16, a3 *uint16, cookie unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(a0)), uintptr(unsafe.Pointer(a1)), uintptr(unsafe.Pointer(a2)), uintptr(unsafe.Pointer(a3)), uintptr(cookie))
}

func CookieManagerDeleteByKey(self uintptr, a0 *uint16, a1 *uint16, a2 *uint16) uintptr {
	return comCall(self, 9, uintptr(unsafe.Pointer(a0)), uintptr(unsafe.Pointer(a1)), uintptr(unsafe.Pointer(a2)))
}

func CookieManagerGetCookies(self uintptr, a0 *uint16, h uintptr) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(a0)), h)
}

func CookiePutExpires(self uintptr, a0 float64) uintptr {
	return comCall(self, 9, uintptr(uint32(math.Float64bits(a0))), uintptr(math.Float64bits(a0)>>32))
}

func CookiePutIsHttpOnly(self uintptr, a0 uintptr) uintptr {
	return comCall(self, 11, a0)
}

func CookiePutIsSecure(self uintptr, a0 uintptr) uintptr {
	return comCall(self, 15, a0)
}

func CookiePutSameSite(self uintptr, policy uintptr) uintptr {
	return comCall(self, 13, policy)
}

func ProfileClearBrowsingDataAll(self uintptr, h uintptr) uintptr {
	return comCall(self, 12, h)
}

func Web13GetProfile(self uintptr, profile unsafe.Pointer) uintptr {
	return comCall(self, 105, uintptr(profile))
}

func Web2GetCookieManager(self uintptr, manager unsafe.Pointer) uintptr {
	return comCall(self, 66, uintptr(manager))
}

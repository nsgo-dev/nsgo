//go:build (darwin && !ios) || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64))

package ffi

import c0rt "ekesti.dev/c0/rt"

// Call calls fn, an extension's function, with up to ten arguments and a
// result that are pointers or integers, through c0's trampolines. It
// reenters, as an extension may call the host back on the calling
// goroutine. A Go pointer passed as a uintptr must be kept alive by the
// caller, as with //go:uintptrescapes.
func Call(fn uintptr, args ...uintptr) uintptr {
	var a [10]uintptr
	if len(args) > len(a) {
		panic("ffi: too many arguments to Call")
	}
	copy(a[:], args)
	switch len(args) {
	case 0:
		return c0rt.ReenterGP0(fn)
	case 1:
		return c0rt.ReenterGP1(fn, a[0])
	case 2:
		return c0rt.ReenterGP2(fn, a[0], a[1])
	case 3:
		return c0rt.ReenterGP3(fn, a[0], a[1], a[2])
	case 4:
		return c0rt.ReenterGP4(fn, a[0], a[1], a[2], a[3])
	case 5:
		return c0rt.ReenterGP5(fn, a[0], a[1], a[2], a[3], a[4])
	case 6:
		return c0rt.ReenterGP6(fn, a[0], a[1], a[2], a[3], a[4], a[5])
	}
	return c0rt.ReenterGP10(fn, a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9])
}

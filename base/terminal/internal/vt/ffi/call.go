//go:build darwin || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64))

package ffi

import c0rt "ekesti.dev/c0/rt"

// Call calls fn, a function of libghostty-vt, with up to ten arguments and
// a result that are pointers or integers, through c0's trampolines: it
// reenters, as the terminal's functions run the callbacks package vt
// installs. A Go pointer passed as a uintptr must be kept alive by the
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

// CallLeaf is Call for a function that calls nothing back, whose frame
// stays on the stack: the render state's, which copy and read what the
// terminal holds, as the library calls Go only while it parses what
// ghostty_terminal_vt_write feeds it.
func CallLeaf(fn uintptr, args ...uintptr) uintptr {
	var a [10]uintptr
	if len(args) > len(a) {
		panic("ffi: too many arguments to CallLeaf")
	}
	copy(a[:], args)
	switch len(args) {
	case 0:
		return c0rt.GP0(fn)
	case 1:
		return c0rt.GP1(fn, a[0])
	case 2:
		return c0rt.GP2(fn, a[0], a[1])
	case 3:
		return c0rt.GP3(fn, a[0], a[1], a[2])
	case 4:
		return c0rt.GP4(fn, a[0], a[1], a[2], a[3])
	case 5:
		return c0rt.GP5(fn, a[0], a[1], a[2], a[3], a[4])
	case 6:
		return c0rt.GP6(fn, a[0], a[1], a[2], a[3], a[4], a[5])
	}
	return c0rt.GP10(fn, a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9])
}

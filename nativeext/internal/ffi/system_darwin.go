//go:build darwin && !ios

package ffi

import "github.com/ebitengine/purego"

var symPthreadSelf uintptr

func init() {
	if lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
		symPthreadSelf, _ = purego.Dlsym(lib, "pthread_self")
	}
}

// pthread_self reads the calling thread's own pointer and calls nothing.
//
//c0:c noreenter
type systemLeaves interface {
	//c0:fn symPthreadSelf
	pthreadSelf() uintptr
}

// PthreadSelf returns the calling thread's pthread_t, or 0 when libSystem
// does not have it.
func PthreadSelf() uintptr {
	if symPthreadSelf == 0 {
		return 0
	}
	return pthreadSelf()
}

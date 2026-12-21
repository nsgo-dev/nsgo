//go:build windows && (amd64 || arm64)

package ffi

// The functions of comctl32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type comctl32Calls interface {
	//c0:fn ProcDefSubclassProc.Addr()
	DefSubclassProc(hWnd uintptr, uMsg uintptr, wParam uintptr, lParam uintptr) uintptr
	//c0:fn ProcRemoveWindowSubclass.Addr()
	RemoveWindowSubclass(hWnd uintptr, pfnSubclass uintptr, uIdSubclass uintptr)
}

// The functions of comctl32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot. Their last error is returned after their result.
//
//c0:c errno
type comctl32CallsErrno interface {
	//c0:fn ProcSetWindowSubclass.Addr()
	SetWindowSubclass(hWnd uintptr, pfnSubclass uintptr, uIdSubclass uintptr, dwRefData uintptr) uintptr
}

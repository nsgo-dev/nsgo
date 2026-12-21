//go:build windows && (amd64 || arm64)

package ffi

// The functions of opengl32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type opengl32Calls interface {
	//c0:fn procWGLCreateContext.Addr()
	WGLCreateContext(hdc uintptr) uintptr
	//c0:fn procWGLDeleteContext.Addr()
	WGLDeleteContext(hglrc uintptr)
	//c0:fn procWGLGetProcAddress.Addr()
	WGLGetProcAddress(lpszProc *byte) uintptr
	//c0:fn procWGLMakeCurrent.Addr()
	WGLMakeCurrent(hdc uintptr, hglrc uintptr) uintptr
}

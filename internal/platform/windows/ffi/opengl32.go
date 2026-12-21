//go:build windows && (amd64 || arm64)

package ffi

// The functions of opengl32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type opengl32Calls interface {
	//c0:fn procWGLCreateContext.Addr()
	WGLCreateContext(param0 uintptr) uintptr
	//c0:fn procWGLDeleteContext.Addr()
	WGLDeleteContext(param0 uintptr)
	//c0:fn procWGLGetProcAddress.Addr()
	WGLGetProcAddress(param0 *byte) uintptr
	//c0:fn procWGLMakeCurrent.Addr()
	WGLMakeCurrent(param0 uintptr, param1 uintptr) uintptr
}

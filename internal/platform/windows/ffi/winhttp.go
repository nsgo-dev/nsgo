//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of winhttp.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type winhttpCalls interface {
	//c0:fn procWinHttpCloseHandle.Addr()
	WinHttpCloseHandle(conn uintptr)
	//c0:fn procWinHttpSetOption.Addr()
	WinHttpSetOption(h uintptr, winHTTPOptDecompression uintptr, all *uint32, a3 uintptr)
	//c0:fn procWinHttpSetTimeouts.Addr()
	WinHttpSetTimeouts(h uintptr, resolveTimeoutMS uintptr, connectMS uintptr, readMS uintptr, readMS2 uintptr)
}

// The functions of winhttp.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot. Their last error is returned after their result.
//
//c0:c errno
type winhttpCallsErrno interface {
	//c0:fn procWinHttpConnect.Addr()
	WinHttpConnect(s uintptr, a1 *uint16, port uintptr, a3 uintptr) uintptr
	//c0:fn procWinHttpOpen.Addr()
	WinHttpOpen(a0 *uint16, winHTTPAutomaticProxy uintptr, a2 uintptr, a3 uintptr, a4 uintptr) uintptr
	//c0:fn procWinHttpOpenRequest.Addr()
	WinHttpOpenRequest(conn uintptr, a1 *uint16, a2 *uint16, a3 uintptr, a4 uintptr, a5 uintptr, flags uintptr) uintptr
	//c0:fn procWinHttpQueryHeaders.Addr()
	WinHttpQueryHeaders(req uintptr, winHTTPRawHeaders uintptr, a2 uintptr, buf unsafe.Pointer, size *uint32, a5 uintptr) uintptr
	//c0:fn procWinHttpReadData.Addr()
	WinHttpReadData(h uintptr, p *byte, a2 uintptr, n *uint32) uintptr
	//c0:fn procWinHttpReceiveResponse.Addr()
	WinHttpReceiveResponse(req uintptr, a1 uintptr) uintptr
	//c0:fn procWinHttpSendRequest.Addr()
	WinHttpSendRequest(req uintptr, headers uintptr, headersLen uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr) uintptr
}

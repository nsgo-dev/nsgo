//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func WinHttpCloseHandle(conn uintptr) {
	procWinHttpCloseHandle.Call(conn)
}

func WinHttpConnect(s uintptr, a1 *uint16, port uintptr, a3 uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpConnect.Call(s, uintptr(unsafe.Pointer(a1)), port, a3)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpOpen(a0 *uint16, winHTTPAutomaticProxy uintptr, a2 uintptr, a3 uintptr, a4 uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpOpen.Call(uintptr(unsafe.Pointer(a0)), winHTTPAutomaticProxy, a2, a3, a4)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpOpenRequest(conn uintptr, a1 *uint16, a2 *uint16, a3 uintptr, a4 uintptr, a5 uintptr, flags uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpOpenRequest.Call(conn, uintptr(unsafe.Pointer(a1)), uintptr(unsafe.Pointer(a2)), a3, a4, a5, flags)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpQueryHeaders(req uintptr, winHTTPRawHeaders uintptr, a2 uintptr, buf unsafe.Pointer, size *uint32, a5 uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpQueryHeaders.Call(req, winHTTPRawHeaders, a2, uintptr(buf), uintptr(unsafe.Pointer(size)), a5)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpReadData(h uintptr, p *byte, a2 uintptr, n *uint32) (uintptr, uintptr) {
	r, _, err := procWinHttpReadData.Call(h, uintptr(unsafe.Pointer(p)), a2, uintptr(unsafe.Pointer(n)))
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpReceiveResponse(req uintptr, a1 uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpReceiveResponse.Call(req, a1)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpSendRequest(req uintptr, headers uintptr, headersLen uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpSendRequest.Call(req, headers, headersLen, a3, a4, a5, a6)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpSetOption(h uintptr, winHTTPOptDecompression uintptr, all *uint32, a3 uintptr) {
	procWinHttpSetOption.Call(h, winHTTPOptDecompression, uintptr(unsafe.Pointer(all)), a3)
}

func WinHttpSetTimeouts(h uintptr, resolveTimeoutMS uintptr, connectMS uintptr, readMS uintptr, readMS2 uintptr) {
	procWinHttpSetTimeouts.Call(h, resolveTimeoutMS, connectMS, readMS, readMS2)
}

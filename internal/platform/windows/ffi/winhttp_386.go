//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func WinHttpCloseHandle(hInternet uintptr) {
	procWinHttpCloseHandle.Call(hInternet)
}

func WinHttpConnect(hSession uintptr, pswzServerName *uint16, nServerPort uintptr, dwReserved uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpConnect.Call(hSession, uintptr(unsafe.Pointer(pswzServerName)), nServerPort, dwReserved)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpOpen(pszAgentW *uint16, dwAccessType uintptr, pszProxyW uintptr, pszProxyBypassW uintptr, dwFlags uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpOpen.Call(uintptr(unsafe.Pointer(pszAgentW)), dwAccessType, pszProxyW, pszProxyBypassW, dwFlags)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpOpenRequest(hConnect uintptr, pwszVerb *uint16, pwszObjectName *uint16, pwszVersion uintptr, pwszReferrer uintptr, ppwszAcceptTypes uintptr, dwFlags uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpOpenRequest.Call(hConnect, uintptr(unsafe.Pointer(pwszVerb)), uintptr(unsafe.Pointer(pwszObjectName)), pwszVersion, pwszReferrer, ppwszAcceptTypes, dwFlags)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpQueryHeaders(hRequest uintptr, dwInfoLevel uintptr, pwszName uintptr, lpBuffer unsafe.Pointer, lpdwBufferLength *uint32, lpdwIndex uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpQueryHeaders.Call(hRequest, dwInfoLevel, pwszName, uintptr(lpBuffer), uintptr(unsafe.Pointer(lpdwBufferLength)), lpdwIndex)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpReadData(hRequest uintptr, lpBuffer *byte, dwNumberOfBytesToRead uintptr, lpdwNumberOfBytesRead *uint32) (uintptr, uintptr) {
	r, _, err := procWinHttpReadData.Call(hRequest, uintptr(unsafe.Pointer(lpBuffer)), dwNumberOfBytesToRead, uintptr(unsafe.Pointer(lpdwNumberOfBytesRead)))
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpReceiveResponse(hRequest uintptr, lpReserved uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpReceiveResponse.Call(hRequest, lpReserved)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpSendRequest(hRequest uintptr, lpszHeaders uintptr, dwHeadersLength uintptr, lpOptional uintptr, dwOptionalLength uintptr, dwTotalLength uintptr, dwContext uintptr) (uintptr, uintptr) {
	r, _, err := procWinHttpSendRequest.Call(hRequest, lpszHeaders, dwHeadersLength, lpOptional, dwOptionalLength, dwTotalLength, dwContext)
	return r, uintptr(err.(syscall.Errno))
}

func WinHttpSetOption(hInternet uintptr, dwOption uintptr, lpBuffer *uint32, dwBufferLength uintptr) {
	procWinHttpSetOption.Call(hInternet, dwOption, uintptr(unsafe.Pointer(lpBuffer)), dwBufferLength)
}

func WinHttpSetTimeouts(hInternet uintptr, nResolveTimeout uintptr, nConnectTimeout uintptr, nSendTimeout uintptr, nReceiveTimeout uintptr) {
	procWinHttpSetTimeouts.Call(hInternet, nResolveTimeout, nConnectTimeout, nSendTimeout, nReceiveTimeout)
}

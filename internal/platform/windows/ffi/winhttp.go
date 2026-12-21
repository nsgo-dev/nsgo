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
	WinHttpCloseHandle(hInternet uintptr)
	//c0:fn procWinHttpSetOption.Addr()
	WinHttpSetOption(hInternet uintptr, dwOption uintptr, lpBuffer *uint32, dwBufferLength uintptr)
	//c0:fn procWinHttpSetTimeouts.Addr()
	WinHttpSetTimeouts(hInternet uintptr, nResolveTimeout uintptr, nConnectTimeout uintptr, nSendTimeout uintptr, nReceiveTimeout uintptr)
}

// The functions of winhttp.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot. Their last error is returned after their result.
//
//c0:c errno
type winhttpCallsErrno interface {
	//c0:fn procWinHttpConnect.Addr()
	WinHttpConnect(hSession uintptr, pswzServerName *uint16, nServerPort uintptr, dwReserved uintptr) uintptr
	//c0:fn procWinHttpOpen.Addr()
	WinHttpOpen(pszAgentW *uint16, dwAccessType uintptr, pszProxyW uintptr, pszProxyBypassW uintptr, dwFlags uintptr) uintptr
	//c0:fn procWinHttpOpenRequest.Addr()
	WinHttpOpenRequest(hConnect uintptr, pwszVerb *uint16, pwszObjectName *uint16, pwszVersion uintptr, pwszReferrer uintptr, ppwszAcceptTypes uintptr, dwFlags uintptr) uintptr
	//c0:fn procWinHttpQueryHeaders.Addr()
	WinHttpQueryHeaders(hRequest uintptr, dwInfoLevel uintptr, pwszName uintptr, lpBuffer unsafe.Pointer, lpdwBufferLength *uint32, lpdwIndex uintptr) uintptr
	//c0:fn procWinHttpReadData.Addr()
	WinHttpReadData(hRequest uintptr, lpBuffer *byte, dwNumberOfBytesToRead uintptr, lpdwNumberOfBytesRead *uint32) uintptr
	//c0:fn procWinHttpReceiveResponse.Addr()
	WinHttpReceiveResponse(hRequest uintptr, lpReserved uintptr) uintptr
	//c0:fn procWinHttpSendRequest.Addr()
	WinHttpSendRequest(hRequest uintptr, lpszHeaders uintptr, dwHeadersLength uintptr, lpOptional uintptr, dwOptionalLength uintptr, dwTotalLength uintptr, dwContext uintptr) uintptr
}

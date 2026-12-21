//go:build windows && (amd64 || arm64)

package ffi

// The COM methods of network.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type networkMethods interface {
	//c0:slot 13
	GetConnectivity(self uintptr, flags *uint32) uintptr
	//c0:slot 3
	GetCost(self uintptr, amount *uint32, a1 uintptr) uintptr
}

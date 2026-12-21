//go:build ios

package ffi

// BackBoardServices' functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type backBoardServicesCallsIos interface {
	//c0:fn symBKSHIDEventSetDigitizerInfo
	BKSHIDEventSetDigitizerInfo(event uintptr, context uint32, gesturePossible uint8, gestureChange uint8, display uintptr, initial float64, force float32)
}

var (
	symBKSHIDEventSetDigitizerInfo uintptr
)

func init() {
	backBoardServicesLib.bind(&symBKSHIDEventSetDigitizerInfo, "BKSHIDEventSetDigitizerInfo")
}

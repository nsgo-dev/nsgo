//go:build darwin && !ios

package ffi

// SystemConfiguration's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type systemConfigurationCallsMacos interface {
	//c0:fn symSCDynamicStoreCopyComputerName
	SCDynamicStoreCopyComputerName(store uintptr, nameEncoding *uint32) uintptr
}

var (
	symSCDynamicStoreCopyComputerName uintptr
)

func init() {
	systemConfigurationLib.bind(&symSCDynamicStoreCopyComputerName, "SCDynamicStoreCopyComputerName")
}

//go:build darwin && !ios

package ffi

// CoreFoundation's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type coreFoundationCallsMacos interface {
	//c0:fn symCFRunLoopAddCommonMode
	CFRunLoopAddCommonMode(rl uintptr, mode uintptr)
}

// CoreFoundation's functions that are leaves, each group saying why.
//
//c0:c noreenter
type coreFoundationLeavesMacos interface {
	// CoreFoundation getters read and creators copy or retain plain
	// CoreFoundation values: retaining never calls Go.
	//c0:fn symCFArrayGetTypeID
	CFArrayGetTypeID() uintptr
	//c0:fn symCFDictionaryGetTypeID
	CFDictionaryGetTypeID() uintptr
	//c0:fn symCFNumberGetTypeID
	CFNumberGetTypeID() uintptr
	//c0:fn symCFStringGetMaximumSizeForEncoding
	CFStringGetMaximumSizeForEncoding(length int, encoding uint32) int
	//c0:fn symCFStringGetTypeID
	CFStringGetTypeID() uintptr
}

var (
	symCFArrayGetTypeID                  uintptr
	symCFDictionaryGetTypeID             uintptr
	symCFNumberGetTypeID                 uintptr
	symCFRunLoopAddCommonMode            uintptr
	symCFStringGetMaximumSizeForEncoding uintptr
	symCFStringGetTypeID                 uintptr
)

func init() {
	coreFoundationLib.bind(&symCFArrayGetTypeID, "CFArrayGetTypeID")
	coreFoundationLib.bind(&symCFDictionaryGetTypeID, "CFDictionaryGetTypeID")
	coreFoundationLib.bind(&symCFNumberGetTypeID, "CFNumberGetTypeID")
	coreFoundationLib.bind(&symCFRunLoopAddCommonMode, "CFRunLoopAddCommonMode")
	coreFoundationLib.bind(&symCFStringGetMaximumSizeForEncoding, "CFStringGetMaximumSizeForEncoding")
	coreFoundationLib.bind(&symCFStringGetTypeID, "CFStringGetTypeID")
}

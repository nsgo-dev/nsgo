//go:build darwin

package ffi

// The Swift libraries the nsgo tool builds into an app that asks for them,
// found in its bundle at run time by internal/platform/apple: each starts
// with the callback it answers through and takes calls as an ID and a
// JSON request. They reenter, as Swift may answer on the calling thread.
//
//c0:c
type appLibraries interface {
	//c0:fn symAgeRangeStart
	AgeRangeStart(answer uintptr)
	//c0:fn symAgeRangeCall
	ageRangeCall(id uint32, request *byte)
	//c0:fn symStoreKitStart
	StoreKitStart(answer uintptr)
	//c0:fn symStoreKitCall
	storeKitCall(id uint32, request *byte)
}

var symAgeRangeStart, symAgeRangeCall, symStoreKitStart, symStoreKitCall uintptr

// BindAgeRange finds NSGoDeclaredAgeRange's functions in lib, a handle
// purego.Dlopen returned, returning the name of the first it lacks, or "".
func BindAgeRange(lib uintptr) (missing string) {
	return bindAll(lib, []binding{{&symAgeRangeStart, "nsgo_agerange_start"}, {&symAgeRangeCall, "nsgo_agerange_call"}})
}

// AgeRangeCall sends NSGoDeclaredAgeRange call id's request.
func AgeRangeCall(id uint32, request string) { ageRangeCall(id, cString(request)) }

// BindStoreKit finds NSGoStoreKit's functions in lib, as BindAgeRange.
func BindStoreKit(lib uintptr) (missing string) {
	return bindAll(lib, []binding{{&symStoreKitStart, "nsgo_storekit_start"}, {&symStoreKitCall, "nsgo_storekit_call"}})
}

// StoreKitCall sends NSGoStoreKit call id's request.
func StoreKitCall(id uint32, request string) { storeKitCall(id, cString(request)) }

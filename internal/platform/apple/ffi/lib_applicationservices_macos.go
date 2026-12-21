//go:build darwin && !ios

package ffi

import (
	"github.com/ebitengine/purego/objc"
)

// ApplicationServices' functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type applicationServicesCallsMacos interface {
	//c0:fn symAXIsProcessTrusted
	AXIsProcessTrusted() bool
	//c0:fn symAXIsProcessTrustedWithOptions
	AXIsProcessTrustedWithOptions(options objc.ID) bool
}

// HasAXIsProcessTrusted reports whether AXIsProcessTrusted exists, once LoadApplicationServices has run.
func HasAXIsProcessTrusted() bool { return symAXIsProcessTrusted != 0 }

// HasAXIsProcessTrustedWithOptions reports whether AXIsProcessTrustedWithOptions exists, once LoadApplicationServices has run.
func HasAXIsProcessTrustedWithOptions() bool { return symAXIsProcessTrustedWithOptions != 0 }

var (
	symAXIsProcessTrusted            uintptr
	symAXIsProcessTrustedWithOptions uintptr
)

func init() {
	applicationServicesLib.bind(&symAXIsProcessTrusted, "AXIsProcessTrusted")
	applicationServicesLib.bind(&symAXIsProcessTrustedWithOptions, "AXIsProcessTrustedWithOptions")
}

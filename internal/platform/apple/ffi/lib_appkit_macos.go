//go:build darwin && !ios

package ffi

import (
	"github.com/ebitengine/purego/objc"
)

// AppKit's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type appKitCallsMacos interface {
	//c0:fn symNSAccessibilityPostNotificationWithUserInfo
	NSAccessibilityPostNotificationWithUserInfo(element objc.ID, name objc.ID, info objc.ID)
	//c0:fn symNSAccessibilityRoleDescription
	NSAccessibilityRoleDescription(role objc.ID, subrole objc.ID) objc.ID
}

var (
	symNSAccessibilityPostNotificationWithUserInfo uintptr
	symNSAccessibilityRoleDescription              uintptr
)

func init() {
	appKitLib.bind(&symNSAccessibilityPostNotificationWithUserInfo, "NSAccessibilityPostNotificationWithUserInfo")
	appKitLib.bind(&symNSAccessibilityRoleDescription, "NSAccessibilityRoleDescription")
}

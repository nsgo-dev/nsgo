//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// setAppIcon shows the PNG data as the app's icon in the Dock and the app switcher, and empty data the bundle's again: AppKit restores it when applicationIconImage is set to nil, and the bundle is never touched. An image AppKit cannot read leaves the icon as it was and reports false. A Dock tile drawing task progress draws its icon itself, so it takes the new one too.
func setAppIcon(data []byte) bool {
	var image objc.ID
	if len(data) > 0 {
		image = ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSImage")), selAlloc), sel("initWithData:"), apple.NSData(data))
		if image == 0 {
			return false
		}
		defer ffi.Send(image, selRelease)
	}
	app := nsApp()
	ffi.SendID(app, sel("setApplicationIconImage:"), image)
	if dockProgressIcon != 0 {
		ffi.SendID(dockProgressIcon, sel("setImage:"), ffi.GetID(app, sel("applicationIconImage")))
		ffi.Send(ffi.GetID(app, sel("dockTile")), sel("display"))
	}
	return true
}

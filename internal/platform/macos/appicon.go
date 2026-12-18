//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// setAppIcon shows the PNG data as the app's icon in the Dock and the app switcher, and empty data the bundle's again: AppKit restores it when applicationIconImage is set to nil, and the bundle is never touched. An image AppKit cannot read leaves the icon as it was and reports false. A Dock tile drawing task progress draws its icon itself, so it takes the new one too.
func setAppIcon(data []byte) bool {
	var image objc.ID
	if len(data) > 0 {
		image = objc.ID(apple.Class("NSImage")).Send(selAlloc).Send(sel("initWithData:"), apple.NSData(data))
		if image == 0 {
			return false
		}
		defer image.Send(selRelease)
	}
	app := nsApp()
	app.Send(sel("setApplicationIconImage:"), image)
	if dockProgressIcon != 0 {
		dockProgressIcon.Send(sel("setImage:"), app.Send(sel("applicationIconImage")))
		app.Send(sel("dockTile")).Send(sel("display"))
	}
	return true
}

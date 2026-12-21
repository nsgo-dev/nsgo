//go:build darwin && !ios && !nsgowatch

package gameservices

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func presentGameCenterVC(vc objc.ID) {
	if vc == 0 {
		return
	}
	dcCls := ffi.GetClass("GKDialogController")
	if dcCls == 0 || !responds(objc.ID(dcCls), sel("sharedDialogController")) {
		return
	}
	dc := ffi.GetID(objc.ID(dcCls), sel("sharedDialogController"))
	if dc == 0 {
		return
	}
	if appCls := ffi.GetClass("NSApplication"); appCls != 0 && responds(objc.ID(appCls), sel("sharedApplication")) {
		app := ffi.GetID(objc.ID(appCls), sel("sharedApplication"))
		var win objc.ID
		if responds(app, sel("keyWindow")) {
			win = ffi.GetID(app, sel("keyWindow"))
		}
		if win == 0 && responds(app, sel("mainWindow")) {
			win = ffi.GetID(app, sel("mainWindow"))
		}
		if win != 0 && responds(dc, sel("setParentWindow:")) {
			ffi.SendID(dc, sel("setParentWindow:"), win)
		}
	}
	if responds(dc, sel("presentViewController:")) {
		ffi.SendID(dc, sel("presentViewController:"), vc)
	}
}

func dismissGameCenterVC(vc objc.ID) {
	if vc == 0 {
		return
	}
	dcCls := ffi.GetClass("GKDialogController")
	if dcCls == 0 || !responds(objc.ID(dcCls), sel("sharedDialogController")) {
		return
	}
	dc := ffi.GetID(objc.ID(dcCls), sel("sharedDialogController"))
	if responds(dc, sel("dismiss:")) {
		ffi.SendID(dc, sel("dismiss:"), vc)
	}
}

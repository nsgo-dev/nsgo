//go:build ios && !nsgowatch

package gameservices

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func topViewController() objc.ID {
	appCls := ffi.GetClass("UIApplication")
	if appCls == 0 || !responds(objc.ID(appCls), sel("sharedApplication")) {
		return 0
	}
	app := ffi.GetID(objc.ID(appCls), sel("sharedApplication"))
	if app == 0 {
		return 0
	}
	var win objc.ID
	if responds(app, sel("connectedScenes")) {
		scenes := ffi.GetID(app, sel("connectedScenes"))
		if responds(scenes, sel("allObjects")) {
			arr := ffi.GetID(scenes, sel("allObjects"))
			n := ffi.GetUint(arr, sel("count"))
			for i := range n {
				scene := ffi.GetIDOfUint(arr, sel("objectAtIndex:"), i)
				if !responds(scene, sel("windows")) {
					continue
				}
				wins := ffi.GetID(scene, sel("windows"))
				wn := ffi.GetUint(wins, sel("count"))
				for j := range wn {
					w := ffi.GetIDOfUint(wins, sel("objectAtIndex:"), j)
					if responds(w, sel("isKeyWindow")) && ffi.GetBool(w, sel("isKeyWindow")) {
						win = w
						break
					}
					if win == 0 {
						win = w
					}
				}
				if win != 0 {
					break
				}
			}
		}
	}
	if win == 0 && responds(app, sel("keyWindow")) {
		win = ffi.GetID(app, sel("keyWindow"))
	}
	if win == 0 || !responds(win, sel("rootViewController")) {
		return 0
	}
	top := ffi.GetID(win, sel("rootViewController"))
	for top != 0 && responds(top, sel("presentedViewController")) {
		next := ffi.GetID(top, sel("presentedViewController"))
		if next == 0 {
			break
		}
		top = next
	}
	return top
}

func presentGameCenterVC(vc objc.ID) {
	if vc == 0 {
		return
	}
	top := topViewController()
	if responds(top, sel("presentViewController:animated:completion:")) {
		ffi.SendIDBoolID(top, sel("presentViewController:animated:completion:"), vc, true, objc.ID(0))
	}
}

func dismissGameCenterVC(vc objc.ID) {
	if responds(vc, sel("dismissViewControllerAnimated:completion:")) {
		ffi.SendBoolID(vc, sel("dismissViewControllerAnimated:completion:"), true, objc.ID(0))
	}
}

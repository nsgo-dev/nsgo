//go:build darwin

package apple

import (
	"runtime"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var pipPlayerHostClass objc.Class

// AVPlayer can vend video to only one layer at a time. Present the second
// layer in the controller's public contentOverlayView, between its own
// video and its controls; putting it behind the controller would obscure
// the frames with the controller's now-empty video surface. A flexible
// view follows the controls into full screen and lays the layer out.
func newPiPPlayerHost(overlay, layer objc.ID) objc.ID {
	if pipPlayerHostClass == 0 {
		name, layout := "UIView", "layoutSubviews"
		var methods []objc.MethodDef
		if runtime.GOOS != "ios" {
			name, layout = "NSView", "layout"
			methods = append(methods,
				objc.MethodDef{Cmd: sel("isFlipped"), Fn: func(objc.ID, objc.SEL) bool { return true }},
				objc.MethodDef{Cmd: sel("hitTest:"), Fn: func(objc.ID, objc.SEL, CGPoint) objc.ID { return 0 }})
		}
		methods = append(methods,
			objc.MethodDef{Cmd: sel(layout), Fn: func(self objc.ID, cmd objc.SEL) {
				Super(self, cmd)
				parent := ffi.GetID(self, sel("layer"))
				layers := ffi.GetID(parent, sel("sublayers"))
				if ffi.GetUint(layers, sel("count")) > 0 {
					WithoutAnimation(func() {
						ffi.SendRect(ffi.GetIDOfUint(layers, sel("objectAtIndex:"), uint(0)), sel("setFrame:"), ffi.GetRect(self, sel("bounds")))
					})
				}
			}})
		pipPlayerHostClass = RegisterClass("NsgoPiPPlayerHost", Class(name), nil, methods)
	}
	host := ffi.GetIDOfRect(ffi.GetID(objc.ID(pipPlayerHostClass), sel("alloc")), sel("initWithFrame:"), ffi.GetRect(overlay, sel("bounds")))
	if runtime.GOOS == "ios" {
		ffi.SendBool(host, sel("setUserInteractionEnabled:"), false)
	} else {
		ffi.SendBool(host, sel("setWantsLayer:"), true)
	}
	ffi.SendUint(host, sel("setAutoresizingMask:"), uint(2|16))
	ffi.SendRect(layer, sel("setFrame:"), ffi.GetRect(host, sel("bounds")))
	ffi.SendID(ffi.GetID(host, sel("layer")), sel("addSublayer:"), layer)
	ffi.SendID(overlay, sel("addSubview:"), host)
	return host
}

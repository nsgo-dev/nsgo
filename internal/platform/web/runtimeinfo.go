//go:build js && wasm

package web

import (
	"strings"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// RuntimeInfo reports the fonts and browser image decoders the web backend uses (core.NativeRuntime).
func RuntimeInfo() driver.RuntimeInfo {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		return driver.RuntimeInfo{
			Fonts:  browserFontRuntime(),
			Images: browserImageDecoders(false, nil),
		}
	}
	var canvas js.Value
	probe := func(mime string) (ok bool) {
		defer func() {
			if recover() != nil {
				ok = false
			}
		}()
		if !canvas.Truthy() {
			canvas = doc.Call("createElement", "canvas")
			if !canvas.Truthy() {
				return false
			}
			canvas.Set("width", 1)
			canvas.Set("height", 1)
		}
		if canvas.Get("toDataURL").Type() != js.TypeFunction {
			return false
		}
		url := canvas.Call("toDataURL", mime).String()
		return strings.HasPrefix(strings.ToLower(url), "data:"+mime)
	}
	return driver.RuntimeInfo{
		Fonts:  browserFontRuntime(),
		Images: browserImageDecoders(true, probe),
	}
}

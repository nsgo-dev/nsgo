//go:build darwin && !ios

package macos

import (
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

const carbonPath = "/System/Library/Frameworks/Carbon.framework/Carbon"

// Text Input Sources, which change the source whichever view has the
// keyboard: a field's input context would be gone by the time a palette
// restores what it replaced.
var (
	inputSources = sync.OnceValue(func() (tis struct {
		id uintptr
	}) {
		if !ffi.LoadCarbon() {
			panic("macos: Carbon did not load")
		}
		tis.id = uintptr(apple.Global(carbonPath, "kTISPropertyInputSourceID"))
		return tis
	})
	// inputSourceWas is what inputSourceSet replaced, for restoring.
	inputSourceWas, inputSourceSet string
)

// currentInputSource is the ID of the selected input source.
func currentInputSource() string {
	tis := inputSources()
	source := ffi.TISCopyCurrentKeyboardInputSource()
	defer apple.Release(source)
	return apple.GoString(objc.ID(ffi.TISGetInputSourceProperty(source, tis.id)))
}

// selectInputSource selects the enabled source of id, reporting whether
// there is one.
func selectInputSource(id string) bool {
	tis := inputSources()
	filter := ffi.GetIDOfIDUintptr(objc.ID(apple.Class("NSDictionary")), sel("dictionaryWithObject:forKey:"), apple.NSString(id), tis.id)
	found := objc.ID(ffi.TISCreateInputSourceList(uintptr(filter), false))
	defer apple.Release(uintptr(found))
	return found != 0 && ffi.GetID(found, sel("count")) != 0 && ffi.TISSelectInputSource(uintptr(ffi.GetID(found, sel("firstObject")))) == 0
}

// setInputSource selects id, or with none goes back to what was selected
// before, unless the user chose another since. Marked text ends as AppKit
// ends it: nothing here touches a field.
func setInputSource(id string) {
	if id != "" {
		was := currentInputSource()
		if was != id && selectInputSource(id) {
			inputSourceWas, inputSourceSet = was, id
		}
		return
	}
	was, set := inputSourceWas, inputSourceSet
	inputSourceWas, inputSourceSet = "", ""
	if set != "" && currentInputSource() == set {
		selectInputSource(was)
	}
}

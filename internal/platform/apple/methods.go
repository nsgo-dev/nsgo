//go:build darwin

package apple

import (
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// adaptMethod is objcblock's adapter for methods whose signatures name
// structs of this package's own.
func adaptMethod(fn any, cmd objc.SEL) (ffi.Kind, string, ffi.Hook, bool) {
	switch fn := fn.(type) {
	case func(objc.ID, objc.SEL, objc.ID) cmTimeRange:
		return ffi.KindMemory6, "{cmTimeRange={cmTime=qiIq}{cmTime=qiIq}}@:@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			r := fn(a0, cmd, a2)
			return ffi.ResultOf(unsafe.Pointer(&r), unsafe.Sizeof(r))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, cmTime, objc.Block):
		return ffi.KindWord, "v@:@{cmTime=qiIq}@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			var a3 cmTime
			a.Memory(unsafe.Pointer(&a3), unsafe.Sizeof(a3))
			a4 := objc.Block(a.Word())
			fn(a0, cmd, a2, a3, a4)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, cmVideoDimensions):
		return ffi.KindWord, "v@:@{cmVideoDimensions=ii}", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			var a3 cmVideoDimensions
			a.Pair(unsafe.Pointer(&a3), unsafe.Sizeof(a3))
			fn(a0, cmd, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, affine):
		return ffi.KindWord, "v@:{affine=dddddd}", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			var a2 affine
			a.Memory(unsafe.Pointer(&a2), unsafe.Sizeof(a2))
			fn(a0, cmd, a2)
			return ffi.Result{}
		}, true
	}
	return 0, "", nil, false
}

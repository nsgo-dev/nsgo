//go:build darwin

package objcblock

import (
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// adapt returns the hook running fn, a block's function (func(objc.Block,
// ...)) or a method's (func(objc.ID, objc.SEL, ...), with cmd for its
// selector), its result's kind and its type encoding, and false for a
// signature it does not know: each reads its arguments from ffi.Args in
// order, as the ABI placed them, and passes its result back as its kind
// returns it. A signature a backend needs adds a case here.
func adapt(fn any, cmd objc.SEL) (ffi.Kind, string, ffi.Hook, bool) {
	switch fn := fn.(type) {
	case func(objc.Block):
		return ffi.KindWord, "v@?", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			fn(a0)
			return ffi.Result{}
		}, true
	case func(objc.Block) objc.ID:
		return ffi.KindWord, "@@?", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			return ffi.ResultWord(uintptr(fn(a0)))
		}, true
	case func(objc.Block, bool):
		return ffi.KindWord, "v@?B", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := a.Bool()
			fn(a0, a1)
			return ffi.Result{}
		}, true
	case func(objc.Block, bool, objc.ID):
		return ffi.KindWord, "v@?B@", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := a.Bool()
			a2 := objc.ID(a.Word())
			fn(a0, a1, a2)
			return ffi.Result{}
		}, true
	case func(objc.Block, objc.ID):
		return ffi.KindWord, "v@?@", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := objc.ID(a.Word())
			fn(a0, a1)
			return ffi.Result{}
		}, true
	case func(objc.Block, objc.ID) objc.ID:
		return ffi.KindWord, "@@?@", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, a1)))
		}, true
	case func(objc.Block, objc.ID) int:
		return ffi.KindWord, "q@?@", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, a1)))
		}, true
	case func(objc.Block, objc.ID, *bool):
		return ffi.KindWord, "v@?@^B", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := objc.ID(a.Word())
			a2 := (*bool)(a.Ptr())
			fn(a0, a1, a2)
			return ffi.Result{}
		}, true
	case func(objc.Block, objc.ID, objc.ID):
		return ffi.KindWord, "v@?@@", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			fn(a0, a1, a2)
			return ffi.Result{}
		}, true
	case func(objc.Block, objc.ID, objc.ID, objc.ID):
		return ffi.KindWord, "v@?@@@", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			fn(a0, a1, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.Block, objc.ID, objc.ID, objc.ID, uint64, objc.ID):
		return ffi.KindWord, "v@?@@@Q@", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := uint64(a.Word())
			a5 := objc.ID(a.Word())
			fn(a0, a1, a2, a3, a4, a5)
			return ffi.Result{}
		}, true
	case func(objc.Block, objc.ID, objc.ID, int, objc.ID):
		return ffi.KindWord, "v@?@@q@", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := int(a.Word())
			a4 := objc.ID(a.Word())
			fn(a0, a1, a2, a3, a4)
			return ffi.Result{}
		}, true
	case func(objc.Block, ffi.CGSize) objc.ID:
		return ffi.KindWord, "@@?{CGSize=dd}", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := a.Size()
			return ffi.ResultWord(uintptr(fn(a0, a1)))
		}, true
	case func(objc.Block, int):
		return ffi.KindWord, "v@?q", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := int(a.Word())
			fn(a0, a1)
			return ffi.Result{}
		}, true
	case func(objc.Block, int, objc.ID):
		return ffi.KindWord, "v@?q@", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := int(a.Word())
			a2 := objc.ID(a.Word())
			fn(a0, a1, a2)
			return ffi.Result{}
		}, true
	case func(objc.Block, int64):
		return ffi.KindWord, "v@?q", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := int64(a.Word())
			fn(a0, a1)
			return ffi.Result{}
		}, true
	case func(objc.Block, uint):
		return ffi.KindWord, "v@?Q", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := uint(a.Word())
			fn(a0, a1)
			return ffi.Result{}
		}, true
	case func(objc.Block, uintptr):
		return ffi.KindWord, "v@?^", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := a.Word()
			fn(a0, a1)
			return ffi.Result{}
		}, true
	case func(objc.Block, uintptr) bool:
		return ffi.KindWord, "B@?^", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := a.Word()
			return ffi.ResultBool(fn(a0, a1))
		}, true
	case func(objc.Block, uintptr, objc.ID):
		return ffi.KindWord, "v@?^@", func(a ffi.Args) ffi.Result {
			a0 := objc.Block(a.Block())
			a1 := a.Word()
			a2 := objc.ID(a.Word())
			fn(a0, a1, a2)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL):
		return ffi.KindWord, "v@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			fn(a0, cmd)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL) bool:
		return ffi.KindWord, "B@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			return ffi.ResultBool(fn(a0, cmd))
		}, true
	case func(objc.ID, objc.SEL) float64:
		return ffi.KindFloats, "d@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			return ffi.ResultFloat64(fn(a0, cmd))
		}, true
	case func(objc.ID, objc.SEL) objc.ID:
		return ffi.KindWord, "@@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd)))
		}, true
	case func(objc.ID, objc.SEL) ffi.CGPoint:
		return ffi.KindFloats, "{CGPoint=dd}@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			r := fn(a0, cmd)
			return ffi.ResultOf(unsafe.Pointer(&r), unsafe.Sizeof(r))
		}, true
	case func(objc.ID, objc.SEL) ffi.CGRect:
		return ffi.KindRect, "{CGRect={CGPoint=dd}{CGSize=dd}}@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			r := fn(a0, cmd)
			return ffi.ResultOf(unsafe.Pointer(&r), unsafe.Sizeof(r))
		}, true
	case func(objc.ID, objc.SEL) ffi.CGSize:
		return ffi.KindFloats, "{CGSize=dd}@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			r := fn(a0, cmd)
			return ffi.ResultOf(unsafe.Pointer(&r), unsafe.Sizeof(r))
		}, true
	case func(objc.ID, objc.SEL) ffi.NSRange:
		return ffi.KindPair, "{NSRange=QQ}@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			r := fn(a0, cmd)
			return ffi.ResultOf(unsafe.Pointer(&r), unsafe.Sizeof(r))
		}, true
	case func(objc.ID, objc.SEL) int:
		return ffi.KindWord, "q@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd)))
		}, true
	case func(objc.ID, objc.SEL) uint:
		return ffi.KindWord, "Q@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd)))
		}, true
	case func(objc.ID, objc.SEL) uint64:
		return ffi.KindWord, "Q@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd)))
		}, true
	case func(objc.ID, objc.SEL, bool):
		return ffi.KindWord, "v@:B", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Bool()
			fn(a0, cmd, a2)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, float64):
		return ffi.KindWord, "v@:d", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Float64()
			fn(a0, cmd, a2)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.Block):
		return ffi.KindWord, "v@:@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.Block(a.Word())
			fn(a0, cmd, a2)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.Class) bool:
		return ffi.KindWord, "B@:#", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.Class(a.Word())
			return ffi.ResultBool(fn(a0, cmd, a2))
		}, true
	case func(objc.ID, objc.SEL, objc.ID):
		return ffi.KindWord, "v@:@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			fn(a0, cmd, a2)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID) bool:
		return ffi.KindWord, "B@:@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			return ffi.ResultBool(fn(a0, cmd, a2))
		}, true
	case func(objc.ID, objc.SEL, objc.ID) objc.ID:
		return ffi.KindWord, "@@:@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID) ffi.CGPoint:
		return ffi.KindFloats, "{CGPoint=dd}@:@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			r := fn(a0, cmd, a2)
			return ffi.ResultOf(unsafe.Pointer(&r), unsafe.Sizeof(r))
		}, true
	case func(objc.ID, objc.SEL, objc.ID) ffi.CGRect:
		return ffi.KindRect, "{CGRect={CGPoint=dd}{CGSize=dd}}@:@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			r := fn(a0, cmd, a2)
			return ffi.ResultOf(unsafe.Pointer(&r), unsafe.Sizeof(r))
		}, true
	case func(objc.ID, objc.SEL, objc.ID) int:
		return ffi.KindWord, "q@:@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID) uint:
		return ffi.KindWord, "Q@:@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, bool):
		return ffi.KindWord, "v@:@B", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := a.Bool()
			fn(a0, cmd, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, bool) bool:
		return ffi.KindWord, "B@:@B", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := a.Bool()
			return ffi.ResultBool(fn(a0, cmd, a2, a3))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.Block):
		return ffi.KindWord, "v@:@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.Block(a.Word())
			fn(a0, cmd, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.Block) uintptr:
		return ffi.KindWord, "^@:@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.Block(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID):
		return ffi.KindWord, "v@:@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			fn(a0, cmd, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID) bool:
		return ffi.KindWord, "B@:@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			return ffi.ResultBool(fn(a0, cmd, a2, a3))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID) objc.ID:
		return ffi.KindWord, "@@:@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID) ffi.CGRect:
		return ffi.KindRect, "{CGRect={CGPoint=dd}{CGSize=dd}}@:@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			r := fn(a0, cmd, a2, a3)
			return ffi.ResultOf(unsafe.Pointer(&r), unsafe.Sizeof(r))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID) int:
		return ffi.KindWord, "q@:@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, *objc.ID) bool:
		return ffi.KindWord, "B@:@@^@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := (*objc.ID)(a.Ptr())
			return ffi.ResultBool(fn(a0, cmd, a2, a3, a4))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, bool):
		return ffi.KindWord, "v@:@@B", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := a.Bool()
			fn(a0, cmd, a2, a3, a4)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, bool) objc.ID:
		return ffi.KindWord, "@@:@@B", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := a.Bool()
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3, a4)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, objc.ID):
		return ffi.KindWord, "v@:@@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := objc.ID(a.Word())
			fn(a0, cmd, a2, a3, a4)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, objc.ID) bool:
		return ffi.KindWord, "B@:@@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := objc.ID(a.Word())
			return ffi.ResultBool(fn(a0, cmd, a2, a3, a4))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, objc.ID) objc.ID:
		return ffi.KindWord, "@@:@@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3, a4)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, objc.ID, objc.ID):
		return ffi.KindWord, "v@:@@@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := objc.ID(a.Word())
			a5 := objc.ID(a.Word())
			fn(a0, cmd, a2, a3, a4, a5)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, objc.ID, objc.ID) objc.ID:
		return ffi.KindWord, "@@:@@@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := objc.ID(a.Word())
			a5 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3, a4, a5)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, objc.ID, objc.ID, objc.ID):
		return ffi.KindWord, "v@:@@@@@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := objc.ID(a.Word())
			a5 := objc.ID(a.Word())
			a6 := objc.ID(a.Word())
			fn(a0, cmd, a2, a3, a4, a5, a6)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, objc.ID, int, objc.ID):
		return ffi.KindWord, "v@:@@@q@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := objc.ID(a.Word())
			a5 := int(a.Word())
			a6 := objc.ID(a.Word())
			fn(a0, cmd, a2, a3, a4, a5, a6)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, objc.ID, uintptr):
		return ffi.KindWord, "v@:@@@^", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := objc.ID(a.Word())
			a5 := a.Word()
			fn(a0, cmd, a2, a3, a4, a5)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, objc.SEL) bool:
		return ffi.KindWord, "B@:@@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := objc.SEL(a.Word())
			return ffi.ResultBool(fn(a0, cmd, a2, a3, a4))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, int, objc.ID):
		return ffi.KindWord, "v@:@@q@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := int(a.Word())
			a5 := objc.ID(a.Word())
			fn(a0, cmd, a2, a3, a4, a5)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, int64, int64, int64):
		return ffi.KindWord, "v@:@@qqq", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := int64(a.Word())
			a5 := int64(a.Word())
			a6 := int64(a.Word())
			fn(a0, cmd, a2, a3, a4, a5, a6)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.ID, uint):
		return ffi.KindWord, "v@:@@Q", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.ID(a.Word())
			a4 := uint(a.Word())
			fn(a0, cmd, a2, a3, a4)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, objc.SEL) bool:
		return ffi.KindWord, "B@:@:", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := objc.SEL(a.Word())
			return ffi.ResultBool(fn(a0, cmd, a2, a3))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, ffi.CGPoint, uint):
		return ffi.KindWord, "v@:@{CGPoint=dd}Q", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := a.Point()
			a4 := uint(a.Word())
			fn(a0, cmd, a2, a3, a4)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, ffi.CGPoint, unsafe.Pointer):
		return ffi.KindWord, "v@:@{CGPoint=dd}^v", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := a.Point()
			a4 := a.Ptr()
			fn(a0, cmd, a2, a3, a4)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, ffi.NSRange):
		return ffi.KindWord, "v@:@{NSRange=QQ}", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := a.Range()
			fn(a0, cmd, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, ffi.NSRange, objc.ID) bool:
		return ffi.KindWord, "B@:@{NSRange=QQ}@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := a.Range()
			a4 := objc.ID(a.Word())
			return ffi.ResultBool(fn(a0, cmd, a2, a3, a4))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, ffi.NSRange, objc.ID) objc.ID:
		return ffi.KindWord, "@@:@{NSRange=QQ}@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := a.Range()
			a4 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3, a4)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, int):
		return ffi.KindWord, "v@:@q", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := int(a.Word())
			fn(a0, cmd, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, int) objc.ID:
		return ffi.KindWord, "@@:@q", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := int(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, int) int:
		return ffi.KindWord, "q@:@q", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := int(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, int) uint:
		return ffi.KindWord, "Q@:@q", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := int(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, int, objc.ID):
		return ffi.KindWord, "v@:@q@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := int(a.Word())
			a4 := objc.ID(a.Word())
			fn(a0, cmd, a2, a3, a4)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, int, int) objc.ID:
		return ffi.KindWord, "@@:@qq", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := int(a.Word())
			a4 := int(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3, a4)))
		}, true
	case func(objc.ID, objc.SEL, objc.ID, int32):
		return ffi.KindWord, "v@:@i", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := int32(a.Word())
			fn(a0, cmd, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, uintptr):
		return ffi.KindWord, "v@:@^", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := a.Word()
			fn(a0, cmd, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, uintptr, objc.ID):
		return ffi.KindWord, "v@:@^@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := a.Word()
			a4 := objc.ID(a.Word())
			fn(a0, cmd, a2, a3, a4)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.ID, uintptr, int):
		return ffi.KindWord, "v@:@^q", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.ID(a.Word())
			a3 := a.Word()
			a4 := int(a.Word())
			fn(a0, cmd, a2, a3, a4)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, objc.SEL) bool:
		return ffi.KindWord, "B@::", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.SEL(a.Word())
			return ffi.ResultBool(fn(a0, cmd, a2))
		}, true
	case func(objc.ID, objc.SEL, objc.SEL) objc.ID:
		return ffi.KindWord, "@@::", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.SEL(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2)))
		}, true
	case func(objc.ID, objc.SEL, objc.SEL, objc.ID) bool:
		return ffi.KindWord, "B@::@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := objc.SEL(a.Word())
			a3 := objc.ID(a.Word())
			return ffi.ResultBool(fn(a0, cmd, a2, a3))
		}, true
	case func(objc.ID, objc.SEL, ffi.CGPoint):
		return ffi.KindWord, "v@:{CGPoint=dd}", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Point()
			fn(a0, cmd, a2)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, ffi.CGPoint) objc.ID:
		return ffi.KindWord, "@@:{CGPoint=dd}", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Point()
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2)))
		}, true
	case func(objc.ID, objc.SEL, ffi.CGPoint, objc.ID) objc.ID:
		return ffi.KindWord, "@@:{CGPoint=dd}@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Point()
			a3 := objc.ID(a.Word())
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2, a3)))
		}, true
	case func(objc.ID, objc.SEL, ffi.CGRect):
		return ffi.KindWord, "v@:{CGRect={CGPoint=dd}{CGSize=dd}}", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Rect()
			fn(a0, cmd, a2)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, ffi.CGRect) objc.ID:
		return ffi.KindWord, "@@:{CGRect={CGPoint=dd}{CGSize=dd}}", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Rect()
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2)))
		}, true
	case func(objc.ID, objc.SEL, ffi.CGRect, objc.ID):
		return ffi.KindWord, "v@:{CGRect={CGPoint=dd}{CGSize=dd}}@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Rect()
			a3 := objc.ID(a.Word())
			fn(a0, cmd, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, ffi.CGSize):
		return ffi.KindWord, "v@:{CGSize=dd}", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Size()
			fn(a0, cmd, a2)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, ffi.CGSize) ffi.CGSize:
		return ffi.KindFloats, "{CGSize=dd}@:{CGSize=dd}", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Size()
			r := fn(a0, cmd, a2)
			return ffi.ResultOf(unsafe.Pointer(&r), unsafe.Sizeof(r))
		}, true
	case func(objc.ID, objc.SEL, ffi.NSRange, unsafe.Pointer) ffi.CGRect:
		return ffi.KindRect, "{CGRect={CGPoint=dd}{CGSize=dd}}@:{NSRange=QQ}^v", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Range()
			a3 := a.Ptr()
			r := fn(a0, cmd, a2, a3)
			return ffi.ResultOf(unsafe.Pointer(&r), unsafe.Sizeof(r))
		}, true
	case func(objc.ID, objc.SEL, ffi.Transform3D):
		return ffi.KindWord, "v@:{Transform3D=dddddddddddddddd}", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			var a2 ffi.Transform3D
			a.Memory(unsafe.Pointer(&a2), unsafe.Sizeof(a2))
			fn(a0, cmd, a2)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, int):
		return ffi.KindWord, "v@:q", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := int(a.Word())
			fn(a0, cmd, a2)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, int, objc.ID):
		return ffi.KindWord, "v@:q@", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := int(a.Word())
			a3 := objc.ID(a.Word())
			fn(a0, cmd, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, int, int):
		return ffi.KindWord, "v@:qq", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := int(a.Word())
			a3 := int(a.Word())
			fn(a0, cmd, a2, a3)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, int64) bool:
		return ffi.KindWord, "B@:q", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := int64(a.Word())
			return ffi.ResultBool(fn(a0, cmd, a2))
		}, true
	case func(objc.ID, objc.SEL, uintptr):
		return ffi.KindWord, "v@:^", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Word()
			fn(a0, cmd, a2)
			return ffi.Result{}
		}, true
	case func(objc.ID, objc.SEL, uintptr) objc.ID:
		return ffi.KindWord, "@@:^", func(a ffi.Args) ffi.Result {
			a0 := objc.ID(a.Word())
			a2 := a.Word()
			return ffi.ResultWord(uintptr(fn(a0, cmd, a2)))
		}, true
	}
	return 0, "", nil, false
}

//go:build darwin

// Package objcblock creates Objective-C blocks, and implementations of
// Objective-C methods, that run Go functions. Each is a block whose
// invoke function is one of a few native callbacks ffi generates with c0
// (ekesti.dev/c0), which find the Go function by a handle the block
// carries and pass it its arguments through an adapter of its signature
// (adapters.go), without reflection and without allocating.
package objcblock

import (
	"fmt"
	"reflect"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// New returns a retained block for fn, whose first argument must be
// objc.Block, followed by scalars, pointers, objects or structs: one of
// a signature adapters.go knows passes them without reflection, any
// other through it. The caller releases its
// reference with ffi.BlockRelease after the receiving API has copied the
// block, or once the callback is no longer needed.
func New(fn any) objc.Block { return NewWithCleanup(fn, nil) }

// NewWithCleanup is New with cleanup called when the block's final native
// reference is released. Cleanup may run on any thread.
func NewWithCleanup(fn any, cleanup func()) objc.Block {
	kind, signature, hook := adapter(fn, 0)
	return ffi.NewBlock(kind, signature, hook, cleanup)
}

// NewIMP returns an implementation of the method cmd running fn, a
// func(objc.ID, objc.SEL, ...), and the method's type encoding; ok is
// false for what is no such function or takes what no block can.
// The implementation lives as long as the process.
func NewIMP(cmd objc.SEL, fn any) (imp uintptr, types string, ok bool) {
	if !isFunc(fn) {
		return 0, "", false
	}
	kind, types, hook, ok := adapt(fn, cmd)
	if !ok {
		var err error
		if kind, types, hook, err = reflectAdapt(fn, cmd); err != nil {
			return 0, "", false
		}
	}
	return ffi.MethodIMP(kind, hook), types, true
}

func adapter(fn any, cmd objc.SEL) (ffi.Kind, string, ffi.Hook) {
	if !isFunc(fn) {
		panic("objcblock: expected a non-nil function")
	}
	kind, signature, hook, ok := adapt(fn, cmd)
	if !ok {
		var err error
		if kind, signature, hook, err = reflectAdapt(fn, cmd); err != nil {
			panic(fmt.Sprintf("objcblock: %v", err))
		}
	}
	return kind, signature, hook
}

// isFunc reports whether fn is a non-nil function, as a typed nil passes
// the type switch.
func isFunc(fn any) bool {
	v := reflect.ValueOf(fn)
	return v.Kind() == reflect.Func && !v.IsNil()
}

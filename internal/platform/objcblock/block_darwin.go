//go:build darwin

// Package objcblock creates Objective-C blocks, and implementations of
// Objective-C methods, that run Go functions. Each is a block whose
// invoke function is one of a few native callbacks ffi generates with c0
// (ekesti.dev/c0), which find the Go function by a handle the block
// carries and pass it its arguments through an adapter of its signature
// (adapters.go), without reflection and without allocating. Only an
// app's block, through the public apple.NewBlock, may take a signature
// NSGo has no adapter for, which NewReflected runs with reflection.
package objcblock

import (
	"fmt"
	"reflect"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// New returns a retained block for fn, whose first argument must be
// objc.Block, followed by scalars, pointers, objects or structs, of a
// signature adapters.go takes: any other panics naming it, as
// TestObjectiveCFunctionsHaveAdapters (internal/moduletest) keeps NSGo's
// own from doing. The caller releases its reference with
// ffi.BlockRelease after the receiving API has copied the block, or once
// the callback is no longer needed.
func New(fn any) objc.Block { return NewWithCleanup(fn, nil) }

// NewWithCleanup is New with cleanup called when the block's final native
// reference is released. Cleanup may run on any thread.
func NewWithCleanup(fn any, cleanup func()) objc.Block {
	if !isFunc(fn) {
		panic("objcblock: expected a non-nil function")
	}
	kind, signature, hook, ok := adapt(fn, 0)
	if !ok {
		panic(fmt.Sprintf("objcblock: no adapter takes a %T; add a case to adapters.go", fn))
	}
	return ffi.NewBlock(kind, signature, hook, cleanup)
}

// NewIMP returns an implementation of the method cmd running fn, a
// func(objc.ID, objc.SEL, ...) of a signature adapters.go takes, and the
// method's type encoding; ok is false for any other.
// The implementation lives as long as the process.
func NewIMP(cmd objc.SEL, fn any) (imp uintptr, types string, ok bool) {
	if !isFunc(fn) {
		return 0, "", false
	}
	kind, types, hook, ok := adapt(fn, cmd)
	if !ok {
		return 0, "", false
	}
	return ffi.MethodIMP(kind, hook), types, true
}

// isFunc reports whether fn is a non-nil function, as a typed nil passes
// the type switch.
func isFunc(fn any) bool {
	v := reflect.ValueOf(fn)
	return v.Kind() == reflect.Func && !v.IsNil()
}

// RegisterClass registers name, a subclass of super adopting protocols,
// whose methods run Go functions through NewIMP, for the packages that do
// not link internal/platform/apple, whose RegisterClass also takes native
// methods and answers. A selector without a method's function, a protocol
// the class cannot adopt and a name the runtime already has are errors.
func RegisterClass(name string, super objc.Class, protocols []*objc.Protocol, methods []objc.MethodDef) (objc.Class, error) {
	class := ffi.AllocateClassPair(super, name)
	if class == 0 {
		return 0, fmt.Errorf("objcblock: cannot create class %s", name)
	}
	for _, p := range protocols {
		if p != nil && !ffi.AddProtocol(class, p) {
			return 0, fmt.Errorf("objcblock: class %s cannot adopt a protocol", name)
		}
	}
	for _, m := range methods {
		imp, types, ok := NewIMP(m.Cmd, m.Fn)
		if !ok {
			return 0, fmt.Errorf("objcblock: class %s implements %s with a %T, which is no method's function", name, ffi.SelName(m.Cmd), m.Fn)
		}
		if !ffi.AddMethod(class, m.Cmd, imp, types) {
			return 0, fmt.Errorf("objcblock: class %s cannot add %s", name, ffi.SelName(m.Cmd))
		}
	}
	ffi.RegisterClassPair(class)
	return class, nil
}

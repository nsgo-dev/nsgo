//go:build darwin

package apple

import (
	"fmt"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// Classes NSGo registers call their superclass's methods through the
// Super functions (supers.go). a send to super from the
// object's own class, which KVO may have replaced with a subclass of
// NSGo's at run time; the call then lands in NSGo's method again and
// recurses until the stack runs out.

var (
	ownClasses  = map[objc.Class]bool{}
	selSubviews = sel("subviews")
)

// RegisterClass registers an Objective-C class whose methods may call the
// Super functions. A method's Fn is an Answer or a Native, native
// implementations (answer.go), or a Go function of a signature objcblock
// or methods.go adapts, which runs as a block (objcblock.NewIMP); any
// other signature panics naming the method. A
// selector defined twice panics naming it: the runtime refuses the second
// method with only its index, and the class is registered at launch, so
// every app would fail to start.
func RegisterClass(name string, super objc.Class, protocols []*objc.Protocol, methods []objc.MethodDef) objc.Class {
	class := registerClass(name, super, protocols, methods)
	ownClasses[class] = true
	return class
}

// RegisterClassKeepingSuper registers a subclass of an NSGo class whose
// own methods never send to their superclass: its instances' inherited
// methods keep sending to the NSGo class's superclass, as they would not
// if Super took the subclass for the instance's NSGo class.
func RegisterClassKeepingSuper(name string, super objc.Class, protocols []*objc.Protocol, methods []objc.MethodDef) objc.Class {
	return registerClass(name, super, protocols, methods)
}

func registerClass(name string, super objc.Class, protocols []*objc.Protocol, methods []objc.MethodDef) objc.Class {
	if cmd, ok := duplicateSelector(methods); ok {
		panic("apple: class " + name + " defines " + ffi.SelName(cmd) + " twice")
	}
	class := ffi.AllocateClassPair(super, name)
	if class == 0 {
		panic("apple: cannot create class " + name)
	}
	for _, p := range protocols {
		if p != nil && !ffi.AddProtocol(class, p) {
			panic("apple: class " + name + " cannot adopt a protocol")
		}
	}
	for _, m := range methods {
		imp, types := methodIMP(name, super, m)
		if !ffi.AddMethod(class, m.Cmd, imp, types) {
			panic("apple: class " + name + " cannot add " + ffi.SelName(m.Cmd))
		}
	}
	ffi.RegisterClassPair(class)
	return class
}

// methodIMP returns m's implementation and type encoding: a native one's
// with its superclass's encoding of the selector, a Go function's with
// the encoding of its signature.
func methodIMP(name string, super objc.Class, m objc.MethodDef) (uintptr, string) {
	var imp uintptr
	switch fn := m.Fn.(type) {
	case Native:
		imp = uintptr(fn)
	case Answer:
		imp = answerNoIMP
		if fn {
			imp = answerYesIMP
		}
	default:
		return NewIMP(name, m.Cmd, m.Fn)
	}
	types, ok := ffi.InstanceMethodTypes(super, m.Cmd)
	if !ok {
		panic("apple: class " + name + " answers " + ffi.SelName(m.Cmd) + ", which its superclass does not have")
	}
	return imp, types
}

// NewIMP returns the implementation of the method cmd of the class named
// name running fn, and its type encoding; a function of a signature no
// adapter takes panics, as the class is registered at launch.
func NewIMP(name string, cmd objc.SEL, fn any) (uintptr, string) {
	if kind, types, hook, ok := adaptMethod(fn, cmd); ok {
		return ffi.MethodIMP(kind, hook), types
	}
	imp, types, ok := objcblock.NewIMP(cmd, fn)
	if !ok {
		panic(fmt.Sprintf("apple: class %s implements %s with a %T, which no adapter takes; add a case to objcblock's adapters.go", name, ffi.SelName(cmd), fn))
	}
	return imp, types
}

// duplicateSelector returns a selector methods define more than once.
func duplicateSelector(methods []objc.MethodDef) (objc.SEL, bool) {
	seen := make(map[objc.SEL]bool, len(methods))
	for _, m := range methods {
		if seen[m.Cmd] {
			return m.Cmd, true
		}
		seen[m.Cmd] = true
	}
	return 0, false
}

// ClassOf returns the runtime class of self.
func ClassOf(self objc.ID) objc.Class { return ffi.ClassOf(self) }

// ownClass returns the nearest class of self's that NSGo registered.
func ownClass(self objc.ID) objc.Class {
	for k := ClassOf(self); k != 0; k = ffi.SuperClass(k) {
		if ownClasses[k] {
			return k
		}
	}
	return ClassOf(self)
}

// Subviews returns a view's subviews, back to front.
func Subviews(view objc.ID) []objc.ID {
	arr := ffi.GetID(view, selSubviews)
	n := ffi.GetUint(arr, selCount)
	out := make([]objc.ID, n)
	for i := range n {
		out[i] = ffi.GetIDOfUint(arr, selObjectAtIndex, i)
	}
	return out
}

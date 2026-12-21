//go:build darwin

package apple

import (
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Classes NSGo registers call their superclass's methods through the
// Super functions (supers.go). purego's objc.SendSuper starts from the
// object's own class, which KVO may have replaced with a subclass of NSGo's at run time; the
// call then lands in NSGo's method again and recurses until the stack
// runs out.

var (
	ownClasses  = map[objc.Class]bool{}
	selSubviews = sel("subviews")
)

// RegisterClass registers an Objective-C class whose methods may call
// SendSuper. A method whose Fn is an Answer or a Native is native (answer.go). A selector defined twice panics naming it: the runtime refuses the second method with only its index, and the class is registered at launch, so every app would fail to start.
func RegisterClass(name string, super objc.Class, protocols []*objc.Protocol, methods []objc.MethodDef) objc.Class {
	if cmd, ok := duplicateSelector(methods); ok {
		var selName func(objc.SEL) string
		purego.RegisterLibFunc(&selName, load("/usr/lib/libobjc.A.dylib"), "sel_getName")
		panic("apple: class " + name + " defines " + selName(cmd) + " twice")
	}
	if protocols == nil {
		protocols = []*objc.Protocol{}
	}
	var answers, calls []objc.MethodDef
	for _, m := range methods {
		switch m.Fn.(type) {
		case Answer, Native:
			answers = append(answers, m)
		default:
			calls = append(calls, m)
		}
	}
	c, err := objc.RegisterClass(name, super, protocols, []objc.FieldDef{}, calls)
	if err != nil {
		panic(err)
	}
	addAnswers(name, c, super, answers)
	ownClasses[c] = true
	return c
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

// ClassOf returns the runtime class of self without purego reflection.
func ClassOf(self objc.ID) objc.Class {
	return objc.Class(ffi.ClassOf(uintptr(self)))
}

// ownClass returns the nearest class of self's that NSGo registered.
func ownClass(self objc.ID) objc.Class {
	for k := ClassOf(self); k != 0; k = k.SuperClass() {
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

//go:build darwin

package apple

import (
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// Answer, as a MethodDef's Fn, gives the method a native implementation
// that returns YES or NO without calling into Go (answer_arm64.s,
// answer_amd64.s), whatever arguments it takes. AppKit asks some
// methods, isFlipped above all, of every view each time it converts a
// point or lays a view out, thousands of times a second while a window
// with many views resizes, and a Go callback pays purego's reflection on
// each call. RegisterClass adds such a method once the class exists, with
// the type encoding of the superclass's method of the same selector.
type Answer bool

// AnswerYes and AnswerNo answer YES and NO.
const (
	AnswerYes Answer = true
	AnswerNo  Answer = false
)

// Native, as a MethodDef's Fn, is the address of a C-callable function
// that implements the method, such as a callback c0 generates
// (ekesti.dev/c0), which calls into Go without purego's reflection.
// RegisterClass adds it as it adds an Answer, with the type encoding of
// the superclass's method of the same selector.
type Native uintptr

// answerYesIMP and answerNoIMP are the native functions' addresses
// (answer_*.s).
var answerYesIMP, answerNoIMP uintptr

var (
	classInstanceMethod  func(objc.Class, objc.SEL) uintptr
	methodTypeEncoding   func(uintptr) string
	answerFunctionsReady bool
)

// addAnswers gives class the methods of answers natively, each with its
// superclass's type encoding; a superclass without the selector panics,
// as the class is registered at launch.
func addAnswers(name string, class, super objc.Class, answers []objc.MethodDef) {
	if len(answers) == 0 {
		return
	}
	if !answerFunctionsReady {
		lib := load("/usr/lib/libobjc.A.dylib")
		purego.RegisterLibFunc(&classInstanceMethod, lib, "class_getInstanceMethod")
		purego.RegisterLibFunc(&methodTypeEncoding, lib, "method_getTypeEncoding")
		answerFunctionsReady = true
	}
	for _, m := range answers {
		var imp uintptr
		switch fn := m.Fn.(type) {
		case Native:
			imp = uintptr(fn)
		case Answer:
			imp = answerNoIMP
			if fn {
				imp = answerYesIMP
			}
		}
		method := classInstanceMethod(super, m.Cmd)
		if method == 0 {
			panic("apple: class " + name + " answers " + selectorName(m.Cmd) + ", which its superclass does not have")
		}
		if !class.AddMethod(m.Cmd, objc.IMP(imp), methodTypeEncoding(method)) {
			panic("apple: class " + name + " cannot answer " + selectorName(m.Cmd))
		}
	}
}

// selectorName returns cmd's name, for a panic.
func selectorName(cmd objc.SEL) string {
	var name func(objc.SEL) string
	purego.RegisterLibFunc(&name, load("/usr/lib/libobjc.A.dylib"), "sel_getName")
	return name(cmd)
}

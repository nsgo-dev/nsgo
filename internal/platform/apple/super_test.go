//go:build darwin

package apple

import (
	"strings"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// TestRegisterClassRejectsDuplicateSelector checks that a class defining a selector twice panics naming it, before the runtime refuses the second method with only its index, as NsgoWindowDelegate once did with windowDidFailToEnterFullScreen: at every macOS app's launch.
func TestRegisterClassRejectsDuplicateSelector(t *testing.T) {
	nop := func(objc.ID, objc.SEL, objc.ID) {}
	cmd := ffi.RegisterName("nsgoTestDuplicate:")
	defer func() {
		msg, _ := recover().(string)
		if !strings.Contains(msg, "NsgoTestDuplicateSelector") || !strings.Contains(msg, "nsgoTestDuplicate:") {
			t.Errorf("a duplicate selector panics with %q, want the class and selector named", msg)
		}
	}()
	RegisterClass("NsgoTestDuplicateSelector", Class("NSObject"), nil, []objc.MethodDef{
		{Cmd: cmd, Fn: nop},
		{Cmd: ffi.RegisterName("nsgoTestOther:"), Fn: nop},
		{Cmd: cmd, Fn: nop},
	})
	t.Error("a class defining a selector twice registered")
}

// TestRegisterClassAnswersNatively checks that a method whose Fn is an Answer returns it from a native function, with no Go callback behind it, whatever arguments it takes, as NSGo's views answer isFlipped.
func TestRegisterClassAnswersNatively(t *testing.T) {
	var methodImplementation func(objc.Class, objc.SEL) uintptr
	purego.RegisterLibFunc(&methodImplementation, load("/usr/lib/libobjc.A.dylib"), "class_getMethodImplementation")
	isProxy, conforms := ffi.RegisterName("isProxy"), ffi.RegisterName("conformsToProtocol:")
	class := RegisterClass("NsgoTestAnswers", Class("NSObject"), nil, []objc.MethodDef{
		{Cmd: isProxy, Fn: AnswerYes},
		{Cmd: conforms, Fn: AnswerNo},
	})
	obj := ffi.GetID(objc.ID(class), ffi.RegisterName("new"))
	defer ffi.Send(obj, ffi.RegisterName("release"))
	if !ffi.GetBool(obj, isProxy) {
		t.Error("isProxy answers NO, want YES")
	}
	if ffi.GetBoolOfID(obj, conforms, objc.ID(0)) {
		t.Error("conformsToProtocol: answers YES, want NO")
	}
	if got := methodImplementation(class, isProxy); got != answerYesIMP {
		t.Errorf("isProxy's implementation is %#x, want the native YES at %#x", got, answerYesIMP)
	}
	if got := methodImplementation(class, conforms); got != answerNoIMP {
		t.Errorf("conformsToProtocol:'s implementation is %#x, want the native NO at %#x", got, answerNoIMP)
	}
}

// TestRegisterClassRejectsAnswerTheSuperclassLacks checks that an answer for a selector the superclass doesn't have, whose type encoding nothing gives, panics naming it.
func TestRegisterClassRejectsAnswerTheSuperclassLacks(t *testing.T) {
	defer func() {
		msg, _ := recover().(string)
		if !strings.Contains(msg, "NsgoTestAnswerMissing") || !strings.Contains(msg, "nsgoTestNoSuchMethod") {
			t.Errorf("an answer the superclass lacks panics with %q, want the class and selector named", msg)
		}
	}()
	RegisterClass("NsgoTestAnswerMissing", Class("NSObject"), nil, []objc.MethodDef{
		{Cmd: ffi.RegisterName("nsgoTestNoSuchMethod"), Fn: AnswerYes},
	})
	t.Error("a class answering a selector its superclass lacks registered")
}

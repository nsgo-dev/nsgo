//go:build darwin

package apple

import (
	"strings"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// TestRegisterClassRejectsDuplicateSelector checks that a class defining a selector twice panics naming it, before the runtime refuses the second method with only its index, as NsgoWindowDelegate once did with windowDidFailToEnterFullScreen: at every macOS app's launch.
func TestRegisterClassRejectsDuplicateSelector(t *testing.T) {
	nop := func(objc.ID, objc.SEL, objc.ID) {}
	cmd := objc.RegisterName("nsgoTestDuplicate:")
	defer func() {
		msg, _ := recover().(string)
		if !strings.Contains(msg, "NsgoTestDuplicateSelector") || !strings.Contains(msg, "nsgoTestDuplicate:") {
			t.Errorf("a duplicate selector panics with %q, want the class and selector named", msg)
		}
	}()
	RegisterClass("NsgoTestDuplicateSelector", Class("NSObject"), nil, []objc.MethodDef{
		{Cmd: cmd, Fn: nop},
		{Cmd: objc.RegisterName("nsgoTestOther:"), Fn: nop},
		{Cmd: cmd, Fn: nop},
	})
	t.Error("a class defining a selector twice registered")
}

// TestRegisterClassAnswersNatively checks that a method whose Fn is an Answer returns it from a native function, with no Go callback behind it, whatever arguments it takes, as NSGo's views answer isFlipped.
func TestRegisterClassAnswersNatively(t *testing.T) {
	var methodImplementation func(objc.Class, objc.SEL) uintptr
	purego.RegisterLibFunc(&methodImplementation, load("/usr/lib/libobjc.A.dylib"), "class_getMethodImplementation")
	isProxy, conforms := objc.RegisterName("isProxy"), objc.RegisterName("conformsToProtocol:")
	class := RegisterClass("NsgoTestAnswers", Class("NSObject"), nil, []objc.MethodDef{
		{Cmd: isProxy, Fn: AnswerYes},
		{Cmd: conforms, Fn: AnswerNo},
	})
	obj := objc.ID(class).Send(objc.RegisterName("new"))
	defer obj.Send(objc.RegisterName("release"))
	if !objc.Send[bool](obj, isProxy) {
		t.Error("isProxy answers NO, want YES")
	}
	if objc.Send[bool](obj, conforms, objc.ID(0)) {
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
		{Cmd: objc.RegisterName("nsgoTestNoSuchMethod"), Fn: AnswerYes},
	})
	t.Error("a class answering a selector its superclass lacks registered")
}

// TestAddClassMethod checks that AddClassMethod attaches an Objective-C class
// method on the class's metaclass that responds to selectors and returns BOOL.
func TestAddClassMethod(t *testing.T) {
	class := RegisterClass("NsgoTestClassMethod", Class("NSObject"), nil, nil)
	cmd := objc.RegisterName("nsgoHandle:block:")
	var got string
	AddClassMethod(class, cmd, func(_ objc.ID, _ objc.SEL, arg, _ objc.ID) bool {
		got = GoString(arg)
		return got == "match"
	}, "B@:@@")
	if !objc.Send[bool](objc.ID(class), objc.RegisterName("respondsToSelector:"), cmd) {
		t.Fatal("class does not respond to added class method")
	}
	if !objc.Send[bool](objc.ID(class), cmd, NSString("match"), objc.ID(0)) {
		t.Fatal("class method returned NO for matching argument, want YES")
	}
	if objc.Send[bool](objc.ID(class), cmd, NSString("other"), objc.ID(0)) {
		t.Fatal("class method returned YES for non-matching argument, want NO")
	}
	if got != "other" {
		t.Fatalf("last argument = %q, want %q", got, "other")
	}
}

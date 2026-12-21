//go:build darwin

package apple

// Answer, as a MethodDef's Fn, gives the method a native implementation
// that returns YES or NO without calling into Go (answer_arm64.s,
// answer_amd64.s), whatever arguments it takes. AppKit asks some
// methods, isFlipped above all, of every view each time it converts a
// point or lays a view out, thousands of times a second while a window
// with many views resizes, and a Go method pays a callback into Go on
// each call. RegisterClass adds it with the type encoding of the
// superclass's method of the same selector.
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

//go:build windows && (amd64 || arm64)

package ffi

// Leaves: a text layout's setters of values store them, and DirectWrite lays the text out, asking its inline objects, only when the layout is read or drawn; setting an inline object or a drawing effect takes a reference to it, which may be NSGo's, and reenters.
//
//c0:com noreenter
type inputLayoutsetters interface {
	//c0:slot 37
	LayoutSetStrikethrough(self uintptr, hasStrikethrough uintptr, textRange TextRange)
	//c0:slot 36
	LayoutSetUnderline(self uintptr, hasUnderline uintptr, textRange TextRange)
}

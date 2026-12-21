//go:build windows

package ffi

func LayoutSetStrikethrough(self uintptr, hasStrikethrough uintptr, textRange TextRange) {
	comCall(self, 37, hasStrikethrough, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetUnderline(self uintptr, hasUnderline uintptr, textRange TextRange) {
	comCall(self, 36, hasUnderline, uintptr(textRange.Start), uintptr(textRange.Length))
}

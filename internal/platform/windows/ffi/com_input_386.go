//go:build windows

package ffi

func LayoutSetStrikethrough(self uintptr, a0 uintptr, textRange TextRange) {
	comCall(self, 37, a0, uintptr(textRange.Start), uintptr(textRange.Length))
}

func LayoutSetUnderline(self uintptr, a0 uintptr, textRange TextRange) {
	comCall(self, 36, a0, uintptr(textRange.Start), uintptr(textRange.Length))
}

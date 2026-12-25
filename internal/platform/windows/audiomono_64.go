//go:build windows && (amd64 || arm64)

package windows

import "syscall"

// monoTransformBoundsSlot returns IMFTransform::SetOutputBounds, whose two LONGLONGs are a register each.
func monoTransformBoundsSlot() uintptr {
	return syscall.NewCallback(func(_ *monoTransform, _, _ uintptr) uintptr { return eNotImpl })
}

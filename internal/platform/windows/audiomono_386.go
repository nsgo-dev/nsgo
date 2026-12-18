//go:build windows && 386

package windows

import "syscall"

// monoTransformBoundsSlot returns IMFTransform::SetOutputBounds. On 386 stdcall its two LONGLONGs are four 32-bit words on the stack, which the callback must pop.
func monoTransformBoundsSlot() uintptr {
	return syscall.NewCallback(func(_ *monoTransform, _, _, _, _ uintptr) uintptr { return eNotImpl })
}

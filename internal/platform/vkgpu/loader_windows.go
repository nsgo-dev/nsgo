//go:build windows && (amd64 || arm64)

package vkgpu

import (
	"fmt"
	"sync"
	"syscall"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

var (
	vkLoadOnce sync.Once
	vkLibErr   error
	vkGetInst  uintptr
)

func loadVulkanLoader() (uintptr, error) {
	vkLoadOnce.Do(func() {
		dll := syscall.NewLazyDLL("vulkan-1.dll")
		if err := dll.Load(); err != nil {
			vkLibErr = fmt.Errorf("vulkan-1.dll unavailable: %w", err)
			return
		}
		proc := dll.NewProc("vkGetInstanceProcAddr")
		if err := proc.Find(); err != nil {
			vkLibErr = fmt.Errorf("vkGetInstanceProcAddr missing: %w", err)
			return
		}
		vkGetInst = proc.Addr()
	})
	return vkGetInst, vkLibErr
}

// vkCall calls a Vulkan function through c0 as a leaf: NSGo installs no
// debug messenger or allocation callbacks, so Vulkan never runs Go.
//
//go:uintptrescapes
func vkCall(fn uintptr, args ...uintptr) uintptr {
	return ffi.CallLeaf(fn, args...)
}

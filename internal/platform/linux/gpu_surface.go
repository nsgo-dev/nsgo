package linux

import "github.com/nsgo-dev/nsgo/internal/driver"

// resolveLinuxGPUSurface chooses the negotiated swapchain pixel format and color
// space for cfg on Linux given the color space negotiated with the compositor.
func resolveLinuxGPUSurface(cfg driver.GPUViewConfig, negotiatedCS driver.GPUColorSpace) (driver.GPUTextureFormat, driver.GPUColorSpace) {
	if negotiatedCS == driver.GPUColorSpaceDefault {
		negotiatedCS = driver.GPUColorSpaceSRGB
	}
	switch negotiatedCS {
	case driver.GPUColorSpaceExtendedLinearSRGB:
		return driver.GPUFormatRGBA16Float, driver.GPUColorSpaceExtendedLinearSRGB
	case driver.GPUColorSpaceHDR10PQ, driver.GPUColorSpaceHDR10HLG:
		if cfg.ColorFormat == driver.GPUFormatRGBA16Float {
			return driver.GPUFormatRGBA16Float, negotiatedCS
		}
		return driver.GPUFormatRGB10A2Unorm, negotiatedCS
	}
	if cfg.ColorFormat == driver.GPUFormatRGBA16Float || cfg.ColorFormat == driver.GPUFormatRGB10A2Unorm {
		return cfg.ColorFormat, negotiatedCS
	}
	return driver.GPUFormatRGBA8Unorm, negotiatedCS
}

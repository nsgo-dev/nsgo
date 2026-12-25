// Package headless links the host's hardware GPU backend, which gpu.NewHardwareRenderer draws with and gpu.NewComputeRenderer computes with, into a program that is not an NSGo app, such as a command-line renderer or an asset baker. Import it for its side effect:
//
//	import _ "github.com/nsgo-dev/nsgo/gpu/headless"
//
// It links Metal on macOS and iOS, OpenGL, Direct3D 11 and Vulkan compute on Windows, OpenGL through EGL and Vulkan compute on Linux, and Vulkan compute alone on Android, where NewHardwareRenderer returns gpu.ErrUnsupported, and nothing elsewhere, where both do. It starts no app runtime, locks no thread to main and leaves os.Args alone. NSGo apps and nsgotest link the backend already.
//
// Experimental: this package's API may change without a deprecation window
// alongside package gpu (see api-stability.yaml).
package headless

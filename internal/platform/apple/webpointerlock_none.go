//go:build darwin && (ios || nsgo_appstore)

package apple

import "github.com/ebitengine/purego/objc"

// webPointerLock is empty where App Review looks for private API, on iOS and in a Mac App Store build: WebKit asks about the pointer lock through a private method alone.
func webPointerLock() []objc.MethodDef { return nil }

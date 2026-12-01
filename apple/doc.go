// Package apple holds what an app needs to call an Apple framework NSGo does not wrap through purego and its objc package: Objective-C blocks that survive Go's stack moves and garbage collection, the main thread, and autorelease pools off it.
//
// Its functions build only for macOS, iOS, tvOS and watchOS (GOOS darwin and ios); on other targets the package is empty, so code calling it goes in files built for Apple's targets, such as record_darwin.go. They forward to the implementations NSGo's own Apple backends use, so an app's blocks, main-thread work and pools behave as the backends' do.
package apple

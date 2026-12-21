//go:build darwin

package ffi

// The libraries whose functions the lib_*.go files declare. Load<Library>
// finds them all, the first time it is called: call it before any of its
// functions, as a function whose library is not loaded is a nil call.

var (
	aeLib                  = &library{path: "/System/Library/Frameworks/CoreServices.framework/Frameworks/AE.framework/AE"}
	accelerateLib          = &library{path: "/System/Library/Frameworks/Accelerate.framework/Accelerate"}
	appKitLib              = &library{path: "/System/Library/Frameworks/AppKit.framework/AppKit"}
	applicationServicesLib = &library{path: "/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices"}
	audioToolboxLib        = &library{path: "/System/Library/Frameworks/AudioToolbox.framework/AudioToolbox"}
	backBoardServicesLib   = &library{path: "/System/Library/PrivateFrameworks/BackBoardServices.framework/BackBoardServices"}
	carbonLib              = &library{path: "/System/Library/Frameworks/Carbon.framework/Carbon"}
	coreAudioLib           = &library{path: "/System/Library/Frameworks/CoreAudio.framework/CoreAudio"}
	coreFoundationLib      = &library{path: "/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation"}
	coreGraphicsLib        = &library{path: "/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics"}
	coreMediaLib           = &library{path: "/System/Library/Frameworks/CoreMedia.framework/CoreMedia"}
	coreTextLib            = &library{path: "/System/Library/Frameworks/CoreText.framework/CoreText"}
	coreVideoLib           = &library{path: "/System/Library/Frameworks/CoreVideo.framework/CoreVideo"}
	foundationLib          = &library{path: "/System/Library/Frameworks/Foundation.framework/Foundation"}
	graphicsServicesLib    = &library{path: "/System/Library/PrivateFrameworks/GraphicsServices.framework/GraphicsServices"}
	ioKitLib               = &library{path: "/System/Library/Frameworks/IOKit.framework/IOKit"}
	ioSurfaceLib           = &library{path: "/System/Library/Frameworks/IOSurface.framework/IOSurface"}
	imageIOLib             = &library{path: "/System/Library/Frameworks/ImageIO.framework/ImageIO"}
	mediaAccessibilityLib  = &library{path: "/System/Library/Frameworks/MediaAccessibility.framework/MediaAccessibility"}
	mediaToolboxLib        = &library{path: "/System/Library/Frameworks/MediaToolbox.framework/MediaToolbox"}
	metalLib               = &library{path: "/System/Library/Frameworks/Metal.framework/Metal"}
	networkLib             = &library{path: "/System/Library/Frameworks/Network.framework/Network"}
	objCLib                = &library{path: "/usr/lib/libobjc.A.dylib"}
	securityLib            = &library{path: "/System/Library/Frameworks/Security.framework/Security"}
	systemLib              = &library{path: "/usr/lib/libSystem.B.dylib"}
	systemConfigurationLib = &library{path: "/System/Library/Frameworks/SystemConfiguration.framework/SystemConfiguration"}
	uiKitLib               = &library{path: "/System/Library/Frameworks/UIKit.framework/UIKit"}
	videoToolboxLib        = &library{path: "/System/Library/Frameworks/VideoToolbox.framework/VideoToolbox"}
)

// LoadAE loads AE and finds the functions this package declares of it, reporting whether it loaded.
func LoadAE() bool { return aeLib.load() }

// LoadAccelerate loads Accelerate and finds the functions this package declares of it, reporting whether it loaded.
func LoadAccelerate() bool { return accelerateLib.load() }

// LoadAppKit loads AppKit and finds the functions this package declares of it, reporting whether it loaded.
func LoadAppKit() bool { return appKitLib.load() }

// LoadApplicationServices loads ApplicationServices and finds the functions this package declares of it, reporting whether it loaded.
func LoadApplicationServices() bool { return applicationServicesLib.load() }

// LoadAudioToolbox loads AudioToolbox and finds the functions this package declares of it, reporting whether it loaded.
func LoadAudioToolbox() bool { return audioToolboxLib.load() }

// LoadBackBoardServices loads BackBoardServices and finds the functions this package declares of it, reporting whether it loaded.
func LoadBackBoardServices() bool { return backBoardServicesLib.load() }

// LoadCarbon loads Carbon and finds the functions this package declares of it, reporting whether it loaded.
func LoadCarbon() bool { return carbonLib.load() }

// LoadCoreAudio loads CoreAudio and finds the functions this package declares of it, reporting whether it loaded.
func LoadCoreAudio() bool { return coreAudioLib.load() }

// LoadCoreFoundation loads CoreFoundation and finds the functions this package declares of it, reporting whether it loaded.
func LoadCoreFoundation() bool { return coreFoundationLib.load() }

// LoadCoreGraphics loads CoreGraphics and finds the functions this package declares of it, reporting whether it loaded.
func LoadCoreGraphics() bool { return coreGraphicsLib.load() }

// LoadCoreMedia loads CoreMedia and finds the functions this package declares of it, reporting whether it loaded.
func LoadCoreMedia() bool { return coreMediaLib.load() }

// LoadCoreText loads CoreText and finds the functions this package declares of it, reporting whether it loaded.
func LoadCoreText() bool { return coreTextLib.load() }

// LoadCoreVideo loads CoreVideo and finds the functions this package declares of it, reporting whether it loaded.
func LoadCoreVideo() bool { return coreVideoLib.load() }

// LoadFoundation loads Foundation and finds the functions this package declares of it, reporting whether it loaded.
func LoadFoundation() bool { return foundationLib.load() }

// LoadGraphicsServices loads GraphicsServices and finds the functions this package declares of it, reporting whether it loaded.
func LoadGraphicsServices() bool { return graphicsServicesLib.load() }

// LoadIOKit loads IOKit and finds the functions this package declares of it, reporting whether it loaded.
func LoadIOKit() bool { return ioKitLib.load() }

// LoadIOSurface loads IOSurface and finds the functions this package declares of it, reporting whether it loaded.
func LoadIOSurface() bool { return ioSurfaceLib.load() }

// LoadImageIO loads ImageIO and finds the functions this package declares of it, reporting whether it loaded.
func LoadImageIO() bool { return imageIOLib.load() }

// LoadMediaAccessibility loads MediaAccessibility and finds the functions this package declares of it, reporting whether it loaded.
func LoadMediaAccessibility() bool { return mediaAccessibilityLib.load() }

// LoadMediaToolbox loads MediaToolbox and finds the functions this package declares of it, reporting whether it loaded.
func LoadMediaToolbox() bool { return mediaToolboxLib.load() }

// LoadMetal loads Metal and finds the functions this package declares of it, reporting whether it loaded.
func LoadMetal() bool { return metalLib.load() }

// LoadNetwork loads Network and finds the functions this package declares of it, reporting whether it loaded.
func LoadNetwork() bool { return networkLib.load() }

// LoadObjC loads libobjc.A.dylib and finds the functions this package declares of it, reporting whether it loaded.
func LoadObjC() bool { return objCLib.load() }

// LoadSecurity loads Security and finds the functions this package declares of it, reporting whether it loaded.
func LoadSecurity() bool { return securityLib.load() }

// LoadSystem loads libSystem.B.dylib and finds the functions this package declares of it, reporting whether it loaded.
func LoadSystem() bool { return systemLib.load() }

// LoadSystemConfiguration loads SystemConfiguration and finds the functions this package declares of it, reporting whether it loaded.
func LoadSystemConfiguration() bool { return systemConfigurationLib.load() }

// LoadUIKit loads UIKit and finds the functions this package declares of it, reporting whether it loaded.
func LoadUIKit() bool { return uiKitLib.load() }

// LoadVideoToolbox loads VideoToolbox and finds the functions this package declares of it, reporting whether it loaded.
func LoadVideoToolbox() bool { return videoToolboxLib.load() }

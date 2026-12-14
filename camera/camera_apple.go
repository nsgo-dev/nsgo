//go:build darwin && !(ios && nsgowatch) && !nsgoandroidhost && !nsgotui

package camera

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"structs"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

const (
	cvPixelFormat32BGRA       = uint32(0x42475241) // 'BGRA'
	cvPixelFormat420v         = uint32(0x34323076) // '420v' NV12 video range
	cvPixelFormat420f         = uint32(0x34323066) // '420f' NV12 full range
	cvPixelFormatI420         = uint32(0x79343230) // 'y420' I420 video range
	cvPixelFormatI420Full     = uint32(0x66343230) // 'f420' I420 full range
	cvPixelBufferLockReadOnly = uint64(1)

	avCaptureDevicePositionUnspecified = 0
	avCaptureDevicePositionBack        = 1
	avCaptureDevicePositionFront       = 2

	uiUserInterfaceIdiomTV = 2
)

type cmTime struct {
	_         structs.HostLayout
	Value     int64
	Timescale int32
	Flags     uint32
	Epoch     int64
}

func (t cmTime) duration() time.Duration {
	const valid, indefinite = 1, 0x10
	if t.Flags&valid == 0 || t.Flags&indefinite != 0 || t.Timescale == 0 {
		return 0
	}
	return time.Duration(float64(t.Value) / float64(t.Timescale) * float64(time.Second))
}

var (
	selRetain  = objc.RegisterName("retain")
	selRelease = objc.RegisterName("release")
)

func sel(name string) objc.SEL { return objc.RegisterName(name) }

var appleCam struct {
	once      sync.Once
	supported bool

	// libobjc & GCD
	autoreleasePush func() uintptr
	autoreleasePop  func(uintptr)
	newQueue        func(string, uintptr) uintptr
	releaseQueue    func(uintptr)

	// CoreVideo
	cvPixelLock          func(uintptr, uint64) int32
	cvPixelUnlock        func(uintptr, uint64) int32
	cvPixelIsPlanar      func(uintptr) bool
	cvPixelPlaneCount    func(uintptr) uintptr
	cvPixelWidth         func(uintptr) int
	cvPixelHeight        func(uintptr) int
	cvPixelRow           func(uintptr) uintptr
	cvPixelBase          func(uintptr) unsafe.Pointer
	cvPixelPlaneHeight   func(uintptr, uintptr) int
	cvPixelPlaneRow      func(uintptr, uintptr) uintptr
	cvPixelPlaneBase     func(uintptr, uintptr) unsafe.Pointer
	cvPixelFormatType    func(uintptr) uint32
	cvPixelFormatTypeKey objc.ID

	// CoreMedia
	cmSampleImageBuffer func(uintptr) uintptr
	cmSamplePTS         func(uintptr) cmTime
	cmVideoDims         func(uintptr) int64

	// AVFoundation constants
	avMediaTypeVideo             objc.ID
	avDeviceBuiltInWide          objc.ID
	avDeviceBuiltInUltraWide     objc.ID
	avDeviceBuiltInTelephoto     objc.ID
	avDeviceExternal             objc.ID
	avNoteRuntimeError           objc.ID
	avNoteWasInterrupted         objc.ID
	avNoteDeviceWasDisconnected  objc.ID
	avCaptureSessionPreset1280   objc.ID
	avCaptureSessionPreset640    objc.ID
	avCaptureSessionPresetHigh   objc.ID
	avCaptureSessionPresetMedium objc.ID

	delegateClass objc.Class
}

func isAppleTV() bool {
	if runtime.GOOS != "ios" {
		return false
	}
	cls := objc.GetClass("UIDevice")
	if cls == 0 {
		return false
	}
	dev := objc.ID(cls).Send(sel("currentDevice"))
	if dev == 0 {
		return false
	}
	return objc.Send[int](dev, sel("userInterfaceIdiom")) == uiUserInterfaceIdiomTV
}

func loadAppleCamera() bool {
	appleCam.once.Do(func() {
		if isAppleTV() {
			return
		}
		if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return
		}
		avf, err := purego.Dlopen("/System/Library/Frameworks/AVFoundation.framework/AVFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		cv, err := purego.Dlopen("/System/Library/Frameworks/CoreVideo.framework/CoreVideo", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		cm, err := purego.Dlopen("/System/Library/Frameworks/CoreMedia.framework/CoreMedia", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		if objc.GetClass("AVCaptureSession") == 0 || objc.GetClass("AVCaptureDevice") == 0 || objc.GetClass("AVCaptureVideoDataOutput") == 0 {
			return
		}

		purego.RegisterLibFunc(&appleCam.autoreleasePush, purego.RTLD_DEFAULT, "objc_autoreleasePoolPush")
		purego.RegisterLibFunc(&appleCam.autoreleasePop, purego.RTLD_DEFAULT, "objc_autoreleasePoolPop")
		purego.RegisterLibFunc(&appleCam.newQueue, purego.RTLD_DEFAULT, "dispatch_queue_create")
		purego.RegisterLibFunc(&appleCam.releaseQueue, purego.RTLD_DEFAULT, "dispatch_release")

		purego.RegisterLibFunc(&appleCam.cvPixelLock, cv, "CVPixelBufferLockBaseAddress")
		purego.RegisterLibFunc(&appleCam.cvPixelUnlock, cv, "CVPixelBufferUnlockBaseAddress")
		purego.RegisterLibFunc(&appleCam.cvPixelIsPlanar, cv, "CVPixelBufferIsPlanar")
		purego.RegisterLibFunc(&appleCam.cvPixelPlaneCount, cv, "CVPixelBufferGetPlaneCount")
		purego.RegisterLibFunc(&appleCam.cvPixelWidth, cv, "CVPixelBufferGetWidth")
		purego.RegisterLibFunc(&appleCam.cvPixelHeight, cv, "CVPixelBufferGetHeight")
		purego.RegisterLibFunc(&appleCam.cvPixelRow, cv, "CVPixelBufferGetBytesPerRow")
		purego.RegisterLibFunc(&appleCam.cvPixelBase, cv, "CVPixelBufferGetBaseAddress")
		purego.RegisterLibFunc(&appleCam.cvPixelPlaneHeight, cv, "CVPixelBufferGetHeightOfPlane")
		purego.RegisterLibFunc(&appleCam.cvPixelPlaneRow, cv, "CVPixelBufferGetBytesPerRowOfPlane")
		purego.RegisterLibFunc(&appleCam.cvPixelPlaneBase, cv, "CVPixelBufferGetBaseAddressOfPlane")
		purego.RegisterLibFunc(&appleCam.cvPixelFormatType, cv, "CVPixelBufferGetPixelFormatType")
		appleCam.cvPixelFormatTypeKey = globalObjCID(cv, "kCVPixelBufferPixelFormatTypeKey")

		purego.RegisterLibFunc(&appleCam.cmSampleImageBuffer, cm, "CMSampleBufferGetImageBuffer")
		purego.RegisterLibFunc(&appleCam.cmSamplePTS, cm, "CMSampleBufferGetPresentationTimeStamp")
		purego.RegisterLibFunc(&appleCam.cmVideoDims, cm, "CMVideoFormatDescriptionGetDimensions")

		appleCam.avMediaTypeVideo = globalObjCID(avf, "AVMediaTypeVideo")
		appleCam.avDeviceBuiltInWide = globalObjCID(avf, "AVCaptureDeviceTypeBuiltInWideAngleCamera")
		appleCam.avDeviceBuiltInUltraWide = globalObjCID(avf, "AVCaptureDeviceTypeBuiltInUltraWideCamera")
		appleCam.avDeviceBuiltInTelephoto = globalObjCID(avf, "AVCaptureDeviceTypeBuiltInTelephotoCamera")
		appleCam.avDeviceExternal = globalObjCID(avf, "AVCaptureDeviceTypeExternal")
		if appleCam.avDeviceExternal == 0 {
			appleCam.avDeviceExternal = globalObjCID(avf, "AVCaptureDeviceTypeExternalUnknown")
		}
		appleCam.avNoteRuntimeError = globalObjCID(avf, "AVCaptureSessionRuntimeErrorNotification")
		appleCam.avNoteWasInterrupted = globalObjCID(avf, "AVCaptureSessionWasInterruptedNotification")
		appleCam.avNoteDeviceWasDisconnected = globalObjCID(avf, "AVCaptureDeviceWasDisconnectedNotification")
		appleCam.avCaptureSessionPreset1280 = globalObjCID(avf, "AVCaptureSessionPreset1280x720")
		appleCam.avCaptureSessionPreset640 = globalObjCID(avf, "AVCaptureSessionPreset640x480")
		appleCam.avCaptureSessionPresetHigh = globalObjCID(avf, "AVCaptureSessionPresetHigh")
		appleCam.avCaptureSessionPresetMedium = globalObjCID(avf, "AVCaptureSessionPresetMedium")

		appleCam.delegateClass = registerAppleCameraDelegate()
		appleCam.supported = appleCam.delegateClass != 0 && appleCam.avMediaTypeVideo != 0
	})
	return appleCam.supported
}

func globalObjCID(lib uintptr, name string) objc.ID {
	sym, err := purego.Dlsym(lib, name)
	if err != nil || sym == 0 {
		return 0
	}
	return **(**objc.ID)(unsafe.Pointer(&sym))
}

func withAutoreleasePool(fn func()) {
	if appleCam.autoreleasePush == nil {
		fn()
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := appleCam.autoreleasePush()
	defer appleCam.autoreleasePop(pool)
	fn()
}

func nsString(s string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(sel("stringWithUTF8String:"), s)
}

func goString(id objc.ID) string {
	if id == 0 {
		return ""
	}
	ptr := objc.Send[*byte](id, sel("UTF8String"))
	if ptr == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(ptr), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(ptr, n))
}

func responds(o objc.ID, name string) bool {
	return o != 0 && objc.Send[bool](o, sel("respondsToSelector:"), sel(name))
}

var warnUndeclaredCameraOnce sync.Once

func warnUndeclaredCamera() {
	warnUndeclaredCameraOnce.Do(func() {
		logging.Errorf("nsgo: package camera needs NSCameraUsageDescription in the app's Info.plist (nsgo.yaml's apple.info)")
	})
}

func ensureAppleCameraPermission(done func(error)) {
	if !privacy.DeclaresUsage("NSCameraUsageDescription") {
		warnUndeclaredCamera()
		done(ErrDenied)
		return
	}
	switch privacy.Status(driver.PermissionCamera) {
	case driver.PermissionGranted:
		done(nil)
	case driver.PermissionNotAsked:
		privacy.Request(driver.PermissionCamera, func(status int) {
			if status == driver.PermissionGranted {
				done(nil)
			} else {
				done(ErrDenied)
			}
		})
	default:
		done(ErrDenied)
	}
}

func platformSupported() bool {
	return loadAppleCamera()
}

func appleFacingForDevice(d objc.ID) Facing {
	pos := objc.Send[int](d, sel("position"))
	switch pos {
	case avCaptureDevicePositionFront:
		return FacingFront
	case avCaptureDevicePositionBack:
		return FacingBack
	}
	if responds(d, "deviceType") {
		dt := d.Send(sel("deviceType"))
		if dt != 0 && appleCam.avDeviceExternal != 0 && objc.Send[bool](dt, sel("isEqualToString:"), appleCam.avDeviceExternal) {
			return FacingExternal
		}
	}
	return inferFacingFromName(goString(d.Send(sel("localizedName"))))
}

func discoverAppleDevices() []Device {
	if !loadAppleCamera() {
		return nil
	}
	var out []Device
	withAutoreleasePool(func() {
		defaultID := ""
		if def := objc.ID(objc.GetClass("AVCaptureDevice")).Send(sel("defaultDeviceWithMediaType:"), appleCam.avMediaTypeVideo); def != 0 {
			defaultID = goString(def.Send(sel("uniqueID")))
		}
		types := objc.ID(objc.GetClass("NSMutableArray")).Send(sel("array"))
		for _, t := range []objc.ID{
			appleCam.avDeviceBuiltInWide,
			appleCam.avDeviceBuiltInUltraWide,
			appleCam.avDeviceBuiltInTelephoto,
			appleCam.avDeviceExternal,
		} {
			if t != 0 {
				types.Send(sel("addObject:"), t)
			}
		}
		seen := map[DeviceID]bool{}
		appendDevice := func(d objc.ID) {
			if d == 0 {
				return
			}
			id := DeviceID(goString(d.Send(sel("uniqueID"))))
			if id == "" || seen[id] {
				return
			}
			seen[id] = true
			out = append(out, Device{
				ID:      id,
				Name:    goString(d.Send(sel("localizedName"))),
				Facing:  appleFacingForDevice(d),
				Default: string(id) == defaultID,
			})
		}
		discovery := objc.GetClass("AVCaptureDeviceDiscoverySession")
		if discovery != 0 && objc.Send[uint](types, sel("count")) > 0 {
			session := objc.ID(discovery).Send(sel("discoverySessionWithDeviceTypes:mediaType:position:"), types, appleCam.avMediaTypeVideo, avCaptureDevicePositionUnspecified)
			if session != 0 {
				devices := session.Send(sel("devices"))
				count := objc.Send[uint](devices, sel("count"))
				for i := range count {
					appendDevice(devices.Send(sel("objectAtIndex:"), i))
				}
			}
		}
		if len(out) == 0 {
			if def := objc.ID(objc.GetClass("AVCaptureDevice")).Send(sel("defaultDeviceWithMediaType:"), appleCam.avMediaTypeVideo); def != 0 {
				appendDevice(def)
			}
		}
		if len(out) > 0 {
			hasDefault := false
			for _, d := range out {
				if d.Default {
					hasDefault = true
					break
				}
			}
			if !hasDefault {
				out[0].Default = true
			}
		}
	})
	return out
}

func platformDevices(done func([]Device, error)) {
	if !loadAppleCamera() {
		done(nil, ErrUnsupported)
		return
	}
	go func() {
		if !privacy.DeclaresUsage("NSCameraUsageDescription") {
			warnUndeclaredCamera()
			done(nil, ErrDenied)
			return
		}
		if privacy.Status(driver.PermissionCamera) != driver.PermissionGranted {
			done(nil, ErrDenied)
			return
		}
		done(discoverAppleDevices(), nil)
	}()
}

var appleCameraSessions struct {
	mu   sync.RWMutex
	byID map[objc.ID]*appleCameraSession
}

func registerAppleCameraDelegate() objc.Class {
	if existing := objc.GetClass("NsgoCameraVideoDelegate"); existing != 0 {
		return existing
	}
	var protocols []*objc.Protocol
	if p := objc.GetProtocol("AVCaptureVideoDataOutputSampleBufferDelegate"); p != nil {
		protocols = append(protocols, p)
	}
	cls, err := objc.RegisterClass("NsgoCameraVideoDelegate", objc.GetClass("NSObject"), protocols, nil, []objc.MethodDef{
		{
			Cmd: sel("captureOutput:didOutputSampleBuffer:fromConnection:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, sampleBuffer uintptr, connection objc.ID) {
				if sampleBuffer == 0 {
					return
				}
				appleCameraSessions.mu.RLock()
				s := appleCameraSessions.byID[self]
				appleCameraSessions.mu.RUnlock()
				if s != nil {
					s.handleSampleBuffer(sampleBuffer, connection)
				}
			},
		},
	})
	if err != nil {
		return objc.GetClass("NsgoCameraVideoDelegate")
	}
	return cls
}

type appleCameraSession struct {
	opts    Options
	onFrame func(Frame)
	done    func(error)

	mu          sync.Mutex
	runMu       sync.Mutex
	stopped     bool
	finished    bool
	session     objc.ID
	output      objc.ID
	delegate    objc.ID
	device      objc.ID
	deviceID    DeviceID
	facing      Facing
	queue       uintptr
	observers   []objc.ID
	hasFirstPTS bool
	firstPTS    time.Duration
}

func platformFrames(o Options, frame func(Frame), done func(error)) (stop func()) {
	if !loadAppleCamera() {
		done(ErrUnsupported)
		return func() {}
	}
	s := &appleCameraSession{
		opts:    o,
		onFrame: frame,
		done:    done,
	}
	go func() {
		ensureAppleCameraPermission(func(err error) {
			if err != nil {
				s.finish(err)
				return
			}
			s.start()
		})
	}()
	return s.stop
}

func (s *appleCameraSession) start() {
	withAutoreleasePool(func() {
		s.mu.Lock()
		if s.stopped {
			s.mu.Unlock()
			s.finish(nil)
			return
		}
		s.mu.Unlock()

		devices := discoverAppleDevices()
		chosen, ok := selectDevice(devices, s.opts.Device, s.opts.Facing)
		if !ok {
			if s.opts.Device != "" {
				s.finish(fmt.Errorf("%w: device %q", ErrNotFound, s.opts.Device))
			} else {
				s.finish(fmt.Errorf("%w: no camera is connected", ErrNotFound))
			}
			return
		}

		dev := objc.ID(objc.GetClass("AVCaptureDevice")).Send(sel("deviceWithUniqueID:"), nsString(string(chosen.ID)))
		if dev == 0 || !objc.Send[bool](dev, sel("isConnected")) {
			s.finish(fmt.Errorf("%w: device %q", ErrNotFound, chosen.ID))
			return
		}

		var nsErr objc.ID
		input := objc.ID(objc.GetClass("AVCaptureDeviceInput")).Send(sel("deviceInputWithDevice:error:"), dev, unsafe.Pointer(&nsErr))
		if input == 0 {
			s.finish(errors.New("camera: failed to open capture device input"))
			return
		}

		session := objc.ID(objc.GetClass("AVCaptureSession")).Send(sel("new"))
		if session == 0 {
			s.finish(errors.New("camera: failed to create AVCaptureSession"))
			return
		}
		if !objc.Send[bool](session, sel("canAddInput:"), input) {
			session.Send(selRelease)
			s.finish(errors.New("camera: capture session rejected device input"))
			return
		}
		session.Send(sel("beginConfiguration"))
		session.Send(sel("addInput:"), input)

		output := objc.ID(objc.GetClass("AVCaptureVideoDataOutput")).Send(sel("new"))
		if output == 0 || !objc.Send[bool](session, sel("canAddOutput:"), output) {
			session.Send(sel("commitConfiguration"))
			if output != 0 {
				output.Send(selRelease)
			}
			session.Send(selRelease)
			s.finish(errors.New("camera: capture session rejected video data output"))
			return
		}
		output.Send(sel("setAlwaysDiscardsLateVideoFrames:"), true)
		configureAppleOutputFormat(output, s.opts.Format)
		session.Send(sel("addOutput:"), output)
		configureAppleDeviceFormat(dev, session, s.opts)
		session.Send(sel("commitConfiguration"))

		delegate := objc.ID(appleCam.delegateClass).Send(sel("new"))
		queue := appleCam.newQueue("dev.nsgo.camera", 0)
		output.Send(sel("setSampleBufferDelegate:queue:"), delegate, queue)

		appleCameraSessions.mu.Lock()
		if appleCameraSessions.byID == nil {
			appleCameraSessions.byID = map[objc.ID]*appleCameraSession{}
		}
		appleCameraSessions.byID[delegate] = s
		appleCameraSessions.mu.Unlock()

		dev.Send(selRetain)
		observers := s.installObservers(session, dev)

		s.runMu.Lock()
		s.mu.Lock()
		if s.stopped {
			s.mu.Unlock()
			s.runMu.Unlock()
			s.cleanupObjects(session, output, delegate, dev, queue, observers)
			s.finish(nil)
			return
		}
		s.session = session
		s.output = output
		s.delegate = delegate
		s.device = dev
		s.deviceID = chosen.ID
		s.facing = chosen.Facing
		s.queue = queue
		s.observers = observers
		session.Send(selRetain)
		s.mu.Unlock()

		session.Send(sel("startRunning"))
		running := objc.Send[bool](session, sel("isRunning"))
		session.Send(selRelease)
		s.runMu.Unlock()
		if !running {
			s.mu.Lock()
			wasStopped := s.stopped
			s.mu.Unlock()
			if !wasStopped {
				s.teardown(errors.New("camera: capture session failed to start"))
			}
		}
	})
}

func configureAppleOutputFormat(output objc.ID, format PixelFormat) {
	if appleCam.cvPixelFormatTypeKey == 0 {
		return
	}
	var want uint32
	switch format {
	case FormatBGRA, FormatRGBA:
		want = cvPixelFormat32BGRA
	case FormatI420:
		want = cvPixelFormatI420
		if !appleOutputSupportsPixelFormat(output, want) {
			want = cvPixelFormat420v
		}
	default: // FormatAny, FormatNV12
		want = cvPixelFormat420v
		if !appleOutputSupportsPixelFormat(output, want) {
			want = cvPixelFormat420f
		}
		if !appleOutputSupportsPixelFormat(output, want) {
			want = cvPixelFormat32BGRA
		}
	}
	num := objc.ID(objc.GetClass("NSNumber")).Send(sel("numberWithUnsignedInt:"), want)
	dict := objc.ID(objc.GetClass("NSDictionary")).Send(sel("dictionaryWithObject:forKey:"), num, appleCam.cvPixelFormatTypeKey)
	if dict != 0 {
		output.Send(sel("setVideoSettings:"), dict)
	}
}

func appleOutputSupportsPixelFormat(output objc.ID, fourcc uint32) bool {
	if !responds(output, "availableVideoCVPixelFormatTypes") {
		return true
	}
	arr := output.Send(sel("availableVideoCVPixelFormatTypes"))
	if arr == 0 {
		return true
	}
	n := objc.Send[uint](arr, sel("count"))
	for i := range n {
		el := arr.Send(sel("objectAtIndex:"), i)
		if el != 0 && objc.Send[uint32](el, sel("unsignedIntValue")) == fourcc {
			return true
		}
	}
	return false
}

func configureAppleDeviceFormat(dev, session objc.ID, o Options) {
	if o.Width <= 0 && o.Height <= 0 && o.FPS <= 0 {
		return
	}
	var lockErr objc.ID
	if !objc.Send[bool](dev, sel("lockForConfiguration:"), unsafe.Pointer(&lockErr)) {
		applyApplePresetFallback(session, o)
		return
	}
	defer dev.Send(sel("unlockForConfiguration"))

	if o.Width > 0 && o.Height > 0 && responds(dev, "formats") && appleCam.cmVideoDims != nil {
		formats := dev.Send(sel("formats"))
		count := objc.Send[uint](formats, sel("count"))
		var best objc.ID
		bestScore := math.MaxFloat64
		for i := range count {
			f := formats.Send(sel("objectAtIndex:"), i)
			desc := objc.Send[uintptr](f, sel("formatDescription"))
			if desc == 0 {
				continue
			}
			dims := appleCam.cmVideoDims(desc)
			w := int(int32(dims & 0xffffffff))
			h := int(int32(dims >> 32))
			if w <= 0 || h <= 0 {
				continue
			}
			dw := float64(w - o.Width)
			dh := float64(h - o.Height)
			score := dw*dw + dh*dh
			if score < bestScore {
				bestScore = score
				best = f
			}
		}
		if best != 0 {
			dev.Send(sel("setActiveFormat:"), best)
		}
	}

	if o.FPS > 0 && responds(dev, "activeFormat") {
		active := dev.Send(sel("activeFormat"))
		if active != 0 && responds(active, "videoSupportedFrameRateRanges") {
			ranges := active.Send(sel("videoSupportedFrameRateRanges"))
			count := objc.Send[uint](ranges, sel("count"))
			wantFPS := float64(o.FPS)
			chosenFPS := 0.0
			bestDist := math.MaxFloat64
			for i := range count {
				r := ranges.Send(sel("objectAtIndex:"), i)
				minRate := objc.Send[float64](r, sel("minFrameRate"))
				maxRate := objc.Send[float64](r, sel("maxFrameRate"))
				if maxRate <= 0 {
					continue
				}
				clamped := math.Max(minRate, math.Min(maxRate, wantFPS))
				dist := math.Abs(clamped - wantFPS)
				if dist < bestDist {
					bestDist = dist
					chosenFPS = clamped
				}
			}
			if chosenFPS >= 1 {
				dur := cmTime{Value: 1, Timescale: int32(math.Round(chosenFPS)), Flags: 1}
				dev.Send(sel("setActiveVideoMinFrameDuration:"), dur)
				dev.Send(sel("setActiveVideoMaxFrameDuration:"), dur)
			}
		}
	}
}

func applyApplePresetFallback(session objc.ID, o Options) {
	var preset objc.ID
	switch {
	case o.Width >= 1280 || o.Height >= 720:
		preset = appleCam.avCaptureSessionPreset1280
	case o.Width > 0 && o.Width <= 640:
		preset = appleCam.avCaptureSessionPreset640
	default:
		preset = appleCam.avCaptureSessionPresetHigh
	}
	if preset != 0 && objc.Send[bool](session, sel("canSetSessionPreset:"), preset) {
		session.Send(sel("setSessionPreset:"), preset)
	}
}

func (s *appleCameraSession) installObservers(session, dev objc.ID) []objc.ID {
	center := objc.ID(objc.GetClass("NSNotificationCenter")).Send(sel("defaultCenter"))
	if center == 0 {
		return nil
	}
	var tokens []objc.ID
	add := func(name, obj objc.ID) {
		if name == 0 {
			return
		}
		block := objcblock.New(func(_ objc.Block, _ objc.ID) {
			go s.teardown(ErrInterrupted)
		})
		token := center.Send(sel("addObserverForName:object:queue:usingBlock:"), name, obj, objc.ID(0), block)
		block.Release()
		if token != 0 {
			token.Send(selRetain)
			tokens = append(tokens, token)
		}
	}
	add(appleCam.avNoteRuntimeError, session)
	add(appleCam.avNoteWasInterrupted, session)
	add(appleCam.avNoteDeviceWasDisconnected, dev)
	return tokens
}

func (s *appleCameraSession) handleSampleBuffer(sampleBuffer uintptr, connection objc.ID) {
	withAutoreleasePool(func() {
		pixelBuf := appleCam.cmSampleImageBuffer(sampleBuffer)
		if pixelBuf == 0 {
			return
		}
		pts := appleCam.cmSamplePTS(sampleBuffer).duration()

		s.mu.Lock()
		if s.stopped || s.finished {
			s.mu.Unlock()
			return
		}
		onFrame := s.onFrame
		wantFormat := s.opts.Format
		facing := s.facing
		var rel time.Duration
		if !s.hasFirstPTS {
			s.hasFirstPTS = true
			s.firstPTS = pts
		} else if pts > s.firstPTS {
			rel = pts - s.firstPTS
		}
		s.mu.Unlock()

		if onFrame == nil {
			return
		}
		frame, ok := extractApplePixelBuffer(pixelBuf, rel, connection, facing)
		if !ok {
			return
		}
		if wantFormat != FormatAny && frame.Format != wantFormat {
			frame = convertFrame(frame, wantFormat)
		}
		onFrame(frame)
	})
}

func extractApplePixelBuffer(pixelBuf uintptr, ts time.Duration, connection objc.ID, facing Facing) (Frame, bool) {
	if appleCam.cvPixelLock(pixelBuf, cvPixelBufferLockReadOnly) != 0 {
		return Frame{}, false
	}
	defer appleCam.cvPixelUnlock(pixelBuf, cvPixelBufferLockReadOnly)

	w := appleCam.cvPixelWidth(pixelBuf)
	h := appleCam.cvPixelHeight(pixelBuf)
	if w <= 0 || h <= 0 {
		return Frame{}, false
	}

	rotation := 0
	mirrored := facing == FacingFront
	if connection != 0 {
		if responds(connection, "videoRotationAngle") {
			rotation = normalizeRotation(int(math.Round(objc.Send[float64](connection, sel("videoRotationAngle")))))
		} else if responds(connection, "videoOrientation") {
			switch objc.Send[int](connection, sel("videoOrientation")) {
			case 2: // PortraitUpsideDown
				rotation = 180
			case 3: // LandscapeRight
				rotation = 90
			case 4: // LandscapeLeft
				rotation = 270
			}
		}
		if responds(connection, "isVideoMirrored") {
			mirrored = objc.Send[bool](connection, sel("isVideoMirrored"))
		}
	}

	fourcc := appleCam.cvPixelFormatType(pixelBuf)
	if appleCam.cvPixelIsPlanar(pixelBuf) {
		planeCount := int(appleCam.cvPixelPlaneCount(pixelBuf))
		switch {
		case (fourcc == cvPixelFormat420v || fourcc == cvPixelFormat420f) && planeCount >= 2:
			yBase := appleCam.cvPixelPlaneBase(pixelBuf, 0)
			uvBase := appleCam.cvPixelPlaneBase(pixelBuf, 1)
			if yBase == nil || uvBase == nil {
				return Frame{}, false
			}
			yStride := int(appleCam.cvPixelPlaneRow(pixelBuf, 0))
			yRows := appleCam.cvPixelPlaneHeight(pixelBuf, 0)
			uvStride := int(appleCam.cvPixelPlaneRow(pixelBuf, 1))
			uvRows := appleCam.cvPixelPlaneHeight(pixelBuf, 1)
			uvW := ((w + 1) / 2) * 2
			uvH := (h + 1) / 2
			if yStride < w || yRows <= 0 || uvStride < uvW || uvRows <= 0 {
				return Frame{}, false
			}
			planes, total := nv12Planes(w, h)
			data := make([]byte, total)
			ySrc := unsafe.Slice((*byte)(yBase), yStride*yRows)
			for row := range min(h, yRows) {
				copy(data[row*w:(row+1)*w], ySrc[row*yStride:row*yStride+w])
			}
			uvSrc := unsafe.Slice((*byte)(uvBase), uvStride*uvRows)
			uvOff := planes[1].Offset
			for row := range min(uvH, uvRows) {
				copy(data[uvOff+row*uvW:uvOff+(row+1)*uvW], uvSrc[row*uvStride:row*uvStride+uvW])
			}
			return Frame{
				Data:      data,
				Format:    FormatNV12,
				Width:     w,
				Height:    h,
				Stride:    planes[0].Stride,
				Planes:    planes,
				Timestamp: ts,
				Rotation:  rotation,
				Mirrored:  mirrored,
			}, true

		case (fourcc == cvPixelFormatI420 || fourcc == cvPixelFormatI420Full) && planeCount >= 3:
			planes, total := i420Planes(w, h)
			data := make([]byte, total)
			for i := range 3 {
				base := appleCam.cvPixelPlaneBase(pixelBuf, uintptr(i))
				if base == nil {
					return Frame{}, false
				}
				srcStride := int(appleCam.cvPixelPlaneRow(pixelBuf, uintptr(i)))
				srcRows := appleCam.cvPixelPlaneHeight(pixelBuf, uintptr(i))
				dstStride := planes[i].Stride
				dstRows := planes[i].Rows
				if srcStride < dstStride || srcRows <= 0 {
					return Frame{}, false
				}
				dstOff := planes[i].Offset
				src := unsafe.Slice((*byte)(base), srcStride*srcRows)
				for row := range min(dstRows, srcRows) {
					copy(data[dstOff+row*dstStride:dstOff+(row+1)*dstStride], src[row*srcStride:row*srcStride+dstStride])
				}
			}
			return Frame{
				Data:      data,
				Format:    FormatI420,
				Width:     w,
				Height:    h,
				Stride:    planes[0].Stride,
				Planes:    planes,
				Timestamp: ts,
				Rotation:  rotation,
				Mirrored:  mirrored,
			}, true
		}
		return Frame{}, false
	}

	base := appleCam.cvPixelBase(pixelBuf)
	if base == nil {
		return Frame{}, false
	}
	srcStride := int(appleCam.cvPixelRow(pixelBuf))
	rowBytes := w * 4
	if srcStride < rowBytes {
		return Frame{}, false
	}
	src := unsafe.Slice((*byte)(base), srcStride*h)
	data := make([]byte, rowBytes*h)
	for row := range h {
		copy(data[row*rowBytes:(row+1)*rowBytes], src[row*srcStride:row*srcStride+rowBytes])
	}
	return Frame{
		Data:      data,
		Format:    FormatBGRA,
		Width:     w,
		Height:    h,
		Stride:    rowBytes,
		Planes:    packedPlanes(rowBytes, h),
		Timestamp: ts,
		Rotation:  rotation,
		Mirrored:  mirrored,
	}, true
}

func (s *appleCameraSession) stop() {
	s.teardown(nil)
}

func (s *appleCameraSession) teardown(cause error) {
	s.mu.Lock()
	if s.stopped && cause == nil {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	session := s.session
	output := s.output
	delegate := s.delegate
	dev := s.device
	queue := s.queue
	observers := s.observers
	s.session = 0
	s.output = 0
	s.delegate = 0
	s.device = 0
	s.queue = 0
	s.observers = nil
	s.mu.Unlock()

	if session != 0 || output != 0 || delegate != 0 || dev != 0 || queue != 0 || len(observers) > 0 {
		go func() {
			withAutoreleasePool(func() {
				s.cleanupObjects(session, output, delegate, dev, queue, observers)
			})
			s.finish(cause)
		}()
		return
	}
	s.finish(cause)
}

func (s *appleCameraSession) cleanupObjects(session, output, delegate, dev objc.ID, queue uintptr, observers []objc.ID) {
	if len(observers) > 0 {
		center := objc.ID(objc.GetClass("NSNotificationCenter")).Send(sel("defaultCenter"))
		for _, tok := range observers {
			if center != 0 {
				center.Send(sel("removeObserver:"), tok)
			}
			tok.Send(selRelease)
		}
	}
	if delegate != 0 {
		appleCameraSessions.mu.Lock()
		delete(appleCameraSessions.byID, delegate)
		appleCameraSessions.mu.Unlock()
	}
	if output != 0 {
		output.Send(sel("setSampleBufferDelegate:queue:"), objc.ID(0), uintptr(0))
	}
	if session != 0 {
		s.runMu.Lock()
		session.Send(sel("stopRunning"))
		s.runMu.Unlock()
		session.Send(selRelease)
	}
	if output != 0 {
		output.Send(selRelease)
	}
	if delegate != 0 {
		delegate.Send(selRelease)
	}
	if dev != 0 {
		dev.Send(selRelease)
	}
	if queue != 0 {
		appleCam.releaseQueue(queue)
	}
}

func (s *appleCameraSession) finish(err error) {
	s.mu.Lock()
	if s.finished {
		s.mu.Unlock()
		return
	}
	s.finished = true
	done := s.done
	s.mu.Unlock()
	if done != nil {
		done(err)
	}
}

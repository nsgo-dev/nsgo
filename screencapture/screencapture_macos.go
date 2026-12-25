//go:build darwin && !ios && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"runtime"
	"strconv"
	"structs"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

const (
	pixelFormatBGRA       = uint32(0x42475241) // kCVPixelFormatType_32BGRA
	scStreamOutputScreen  = 0
	scStreamOutputAudio   = 1
	scFrameStatusComplete = 0

	cmSampleFlagAssure16ByteAlign = uint32(1)
	audioFormatLinearPCM          = uint32(0x6c70636d) // 'lpcm'
	linearPCMFlagIsFloat          = uint32(1)
	linearPCMFlagIsSignedInt      = uint32(1 << 2)
	linearPCMFlagIsNonInterleaved = uint32(1 << 5)
	macAudioSampleRate            = 48000
	macAudioChannels              = 2
	scFrameStatusStarted          = 4
	scErrUserDeclined             = -3801
	cvPixelBufferReadOnly         = 1
	scPickerModeWindow            = uint(1 << 0)
	scPickerModeDisplay           = uint(1 << 4)
	scShareableStyleWindow        = 1
)

type cgPoint struct {
	_    structs.HostLayout
	X, Y float64
}

type cgSize struct {
	_             structs.HostLayout
	Width, Height float64
}

type cgRect struct {
	_      structs.HostLayout
	Origin cgPoint
	Size   cgSize
}

type cmTime struct {
	_         structs.HostLayout
	Value     int64
	Timescale int32
	Flags     uint32
	Epoch     int64
}

func cmTimeNs(d time.Duration) cmTime {
	return cmTime{Value: d.Nanoseconds(), Timescale: int32(time.Second), Flags: 1}
}

func cmTimeFPS(fps int) cmTime {
	if fps <= 0 {
		fps = defaultFPS
	}
	return cmTime{Value: 1, Timescale: int32(fps), Flags: 1}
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

var mac struct {
	once      sync.Once
	supported bool

	// libobjc & GCD
	autoreleasePush func() uintptr
	autoreleasePop  func(uintptr)
	newQueue        func(string, uintptr) uintptr
	releaseQueue    func(uintptr)

	// CoreFoundation
	cfRetain           func(uintptr) uintptr
	cfRelease          func(uintptr)
	cfArrayGetCount    func(uintptr) int
	cfArrayGetValueAt  func(uintptr, int) uintptr
	cfDictionaryGetVal func(uintptr, uintptr) uintptr

	// CoreGraphics
	cgMainDisplayID       func() uint32
	cgDisplayBounds       func(uint32) cgRect
	cgDisplayIsBuiltin    func(uint32) bool
	cgDisplayCopyMode     func(uint32) uintptr
	cgDisplayModeWidth    func(uintptr) uintptr
	cgDisplayModePixWidth func(uintptr) uintptr

	// CoreVideo
	cvPixelLock   func(uintptr, uint64) int32
	cvPixelUnlock func(uintptr, uint64) int32
	cvPixelBase   func(uintptr) unsafe.Pointer
	cvPixelRow    func(uintptr) uintptr
	cvPixelWidth  func(uintptr) int
	cvPixelHeight func(uintptr) int

	// CoreMedia
	cmSampleImageBuffer   func(uintptr) uintptr
	cmSamplePTS           func(uintptr) cmTime
	cmSampleAttachments   func(uintptr, bool) uintptr
	cmSampleNumSamples    func(uintptr) int
	cmSampleFormatDesc    func(uintptr) uintptr
	cmAudioFormatDescASBD func(uintptr) *audioStreamBasicDesc
	cmSampleAudioBufList  func(sbuf uintptr, sizeNeeded *uintptr, listOut unsafe.Pointer, listSize, blockAlloc, memAlloc uintptr, flags uint32, blockOut *uintptr) int32

	// ScreenCaptureKit & AVFoundation string constants
	scFrameInfoStatus          objc.ID
	avFileTypeQuickTimeMovie   objc.ID
	avFileTypeMPEG4            objc.ID
	avMediaTypeVideo           objc.ID
	avVideoCodecKey            objc.ID
	avVideoCodecH264           objc.ID
	avVideoCodecHEVC           objc.ID
	avVideoWidthKey            objc.ID
	avVideoHeightKey           objc.ID
	avVideoCompressionKey      objc.ID
	avVideoExpectedFPSKey      objc.ID
	avVideoMaxKeyFrameInterval objc.ID
	avVideoAverageBitRateKey   objc.ID

	delegateClass       objc.Class
	pickerObserverClass objc.Class
}

func loadMacFrameworks() bool {
	mac.once.Do(func() {
		if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return
		}
		sck, err := purego.Dlopen("/System/Library/Frameworks/ScreenCaptureKit.framework/ScreenCaptureKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		avf, err := purego.Dlopen("/System/Library/Frameworks/AVFoundation.framework/AVFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW|purego.RTLD_GLOBAL)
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

		// Require macOS 14+ ScreenCaptureKit (SCShareableContent +infoForFilter:).
		scContent := objc.GetClass("SCShareableContent")
		if scContent == 0 || objc.GetClass("SCStream") == 0 || objc.GetClass("AVAssetWriter") == 0 {
			return
		}
		if !objc.Send[bool](objc.ID(scContent), sel("respondsToSelector:"), sel("infoForFilter:")) {
			return
		}

		purego.RegisterLibFunc(&mac.autoreleasePush, purego.RTLD_DEFAULT, "objc_autoreleasePoolPush")
		purego.RegisterLibFunc(&mac.autoreleasePop, purego.RTLD_DEFAULT, "objc_autoreleasePoolPop")
		purego.RegisterLibFunc(&mac.newQueue, purego.RTLD_DEFAULT, "dispatch_queue_create")
		purego.RegisterLibFunc(&mac.releaseQueue, purego.RTLD_DEFAULT, "dispatch_release")

		purego.RegisterLibFunc(&mac.cfRetain, cf, "CFRetain")
		purego.RegisterLibFunc(&mac.cfRelease, cf, "CFRelease")
		purego.RegisterLibFunc(&mac.cfArrayGetCount, cf, "CFArrayGetCount")
		purego.RegisterLibFunc(&mac.cfArrayGetValueAt, cf, "CFArrayGetValueAtIndex")
		purego.RegisterLibFunc(&mac.cfDictionaryGetVal, cf, "CFDictionaryGetValue")

		purego.RegisterLibFunc(&mac.cgMainDisplayID, cg, "CGMainDisplayID")
		purego.RegisterLibFunc(&mac.cgDisplayBounds, cg, "CGDisplayBounds")
		purego.RegisterLibFunc(&mac.cgDisplayIsBuiltin, cg, "CGDisplayIsBuiltin")
		purego.RegisterLibFunc(&mac.cgDisplayCopyMode, cg, "CGDisplayCopyDisplayMode")
		purego.RegisterLibFunc(&mac.cgDisplayModeWidth, cg, "CGDisplayModeGetWidth")
		purego.RegisterLibFunc(&mac.cgDisplayModePixWidth, cg, "CGDisplayModeGetPixelWidth")

		purego.RegisterLibFunc(&mac.cvPixelLock, cv, "CVPixelBufferLockBaseAddress")
		purego.RegisterLibFunc(&mac.cvPixelUnlock, cv, "CVPixelBufferUnlockBaseAddress")
		purego.RegisterLibFunc(&mac.cvPixelBase, cv, "CVPixelBufferGetBaseAddress")
		purego.RegisterLibFunc(&mac.cvPixelRow, cv, "CVPixelBufferGetBytesPerRow")
		purego.RegisterLibFunc(&mac.cvPixelWidth, cv, "CVPixelBufferGetWidth")
		purego.RegisterLibFunc(&mac.cvPixelHeight, cv, "CVPixelBufferGetHeight")

		purego.RegisterLibFunc(&mac.cmSampleImageBuffer, cm, "CMSampleBufferGetImageBuffer")
		purego.RegisterLibFunc(&mac.cmSamplePTS, cm, "CMSampleBufferGetPresentationTimeStamp")
		purego.RegisterLibFunc(&mac.cmSampleAttachments, cm, "CMSampleBufferGetSampleAttachmentsArray")
		registerOptionalSym(&mac.cmSampleNumSamples, cm, "CMSampleBufferGetNumSamples")
		registerOptionalSym(&mac.cmSampleFormatDesc, cm, "CMSampleBufferGetFormatDescription")
		registerOptionalSym(&mac.cmAudioFormatDescASBD, cm, "CMAudioFormatDescriptionGetStreamBasicDescription")
		registerOptionalSym(&mac.cmSampleAudioBufList, cm, "CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer")

		mac.scFrameInfoStatus = globalID(sck, "SCStreamFrameInfoStatus")
		mac.avFileTypeQuickTimeMovie = globalID(avf, "AVFileTypeQuickTimeMovie")
		mac.avFileTypeMPEG4 = globalID(avf, "AVFileTypeMPEG4")
		mac.avMediaTypeVideo = globalID(avf, "AVMediaTypeVideo")
		mac.avVideoCodecKey = globalID(avf, "AVVideoCodecKey")
		mac.avVideoCodecH264 = globalID(avf, "AVVideoCodecTypeH264")
		mac.avVideoCodecHEVC = globalID(avf, "AVVideoCodecTypeHEVC")
		mac.avVideoWidthKey = globalID(avf, "AVVideoWidthKey")
		mac.avVideoHeightKey = globalID(avf, "AVVideoHeightKey")
		mac.avVideoCompressionKey = globalID(avf, "AVVideoCompressionPropertiesKey")
		mac.avVideoExpectedFPSKey = globalID(avf, "AVVideoExpectedSourceFrameRateKey")
		mac.avVideoMaxKeyFrameInterval = globalID(avf, "AVVideoMaxKeyFrameIntervalKey")
		mac.avVideoAverageBitRateKey = globalID(avf, "AVVideoAverageBitRateKey")

		mac.delegateClass = registerStreamDelegateClass()
		mac.pickerObserverClass = registerPickerObserverClass()
		mac.supported = mac.delegateClass != 0
	})
	return mac.supported
}

type audioStreamBasicDesc struct {
	_                structs.HostLayout
	sampleRate       float64
	formatID         uint32
	formatFlags      uint32
	bytesPerPacket   uint32
	framesPerPacket  uint32
	bytesPerFrame    uint32
	channelsPerFrame uint32
	bitsPerChannel   uint32
	reserved         uint32
}

type macAudioBuffer struct {
	_        structs.HostLayout
	channels uint32
	bytes    uint32
	data     unsafe.Pointer
}

func registerOptionalSym(fn any, lib uintptr, name string) {
	if sym, err := purego.Dlsym(lib, name); err == nil && sym != 0 {
		purego.RegisterFunc(fn, sym)
	}
}

func globalID(lib uintptr, name string) objc.ID {
	sym, err := purego.Dlsym(lib, name)
	if err != nil || sym == 0 {
		return 0
	}
	return **(**objc.ID)(unsafe.Pointer(&sym))
}

func withAutoreleasePool(fn func()) {
	if mac.autoreleasePush == nil {
		fn()
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := mac.autoreleasePush()
	defer mac.autoreleasePop(pool)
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

func nsNumberInt(v int) objc.ID {
	return objc.ID(objc.GetClass("NSNumber")).Send(sel("numberWithInteger:"), v)
}

func nsErrorMessage(errObj objc.ID) string {
	if errObj == 0 {
		return "unknown error"
	}
	if desc := goString(errObj.Send(sel("localizedDescription"))); desc != "" {
		return desc
	}
	return fmt.Sprintf("error code %d", objc.Send[int](errObj, sel("code")))
}

func mapSCError(errObj objc.ID, fallback error) error {
	if errObj == 0 {
		return fallback
	}
	code := objc.Send[int](errObj, sel("code"))
	desc := nsErrorMessage(errObj)
	if code == scErrUserDeclined {
		return fmt.Errorf("%w: %s", ErrDenied, desc)
	}
	if fallback != nil {
		return fmt.Errorf("%w: %s", fallback, desc)
	}
	return errors.New("screencapture: " + desc)
}

// screenRecordingAllowed reports whether TCC has granted Screen Recording
// permission to this process (without prompting the user).
func screenRecordingAllowed() bool {
	return privacy.Status(driver.PermissionScreenRecording) == driver.PermissionGranted
}

func platformSupported() bool {
	return loadMacFrameworks()
}

func platformAudioSupported() bool {
	return loadMacFrameworks() &&
		mac.cmSampleNumSamples != nil &&
		mac.cmSampleFormatDesc != nil &&
		mac.cmAudioFormatDescASBD != nil &&
		mac.cmSampleAudioBufList != nil
}

func displayScale(displayID uint32) float32 {
	if displayID == 0 || mac.cgDisplayCopyMode == nil {
		return 1
	}
	mode := mac.cgDisplayCopyMode(displayID)
	if mode == 0 {
		return 1
	}
	defer mac.cfRelease(mode)
	ptW := mac.cgDisplayModeWidth(mode)
	pxW := mac.cgDisplayModePixWidth(mode)
	if ptW == 0 || pxW == 0 {
		return 1
	}
	return float32(pxW) / float32(ptW)
}

func platformDisplays(done func([]Display, error)) {
	if !loadMacFrameworks() {
		done(nil, ErrUnsupported)
		return
	}
	if !screenRecordingAllowed() {
		done(nil, ErrDenied)
		return
	}
	withAutoreleasePool(func() {
		cls := objc.ID(objc.GetClass("SCShareableContent"))
		ready := objcblock.New(func(_ objc.Block, content, errObj objc.ID) {
			withAutoreleasePool(func() {
				if errObj != 0 || content == 0 {
					done(nil, mapSCError(errObj, nil))
					return
				}
				mainID := mac.cgMainDisplayID()
				displays := content.Send(sel("displays"))
				count := objc.Send[uint](displays, sel("count"))
				out := make([]Display, 0, count)
				for i := range count {
					d := displays.Send(sel("objectAtIndex:"), i)
					cgID := objc.Send[uint32](d, sel("displayID"))
					bounds := mac.cgDisplayBounds(cgID)
					if bounds.Size.Width <= 0 || bounds.Size.Height <= 0 {
						bounds = objc.Send[cgRect](d, sel("frame"))
					}
					name := fmt.Sprintf("Display %d", i+1)
					if mac.cgDisplayIsBuiltin != nil && mac.cgDisplayIsBuiltin(cgID) {
						name = "Built-in Display"
					}
					out = append(out, Display{
						ID:   DisplayID(strconv.FormatUint(uint64(cgID), 10)),
						Name: name,
						Frame: core.Bounds{
							Origin: core.Point{X: core.Points(bounds.Origin.X), Y: core.Points(bounds.Origin.Y)},
							Size:   core.Size{Width: core.Points(bounds.Size.Width), Height: core.Points(bounds.Size.Height)},
						},
						Scale: displayScale(cgID),
						Main:  cgID == mainID,
					})
				}
				done(out, nil)
			})
		})
		cls.Send(sel("getShareableContentWithCompletionHandler:"), ready)
		ready.Release()
	})
}

func platformWindows(done func([]Window, error)) {
	if !loadMacFrameworks() {
		done(nil, ErrUnsupported)
		return
	}
	if !screenRecordingAllowed() {
		done(nil, ErrDenied)
		return
	}
	withAutoreleasePool(func() {
		cls := objc.ID(objc.GetClass("SCShareableContent"))
		ready := objcblock.New(func(_ objc.Block, content, errObj objc.ID) {
			withAutoreleasePool(func() {
				if errObj != 0 || content == 0 {
					done(nil, mapSCError(errObj, nil))
					return
				}
				windows := content.Send(sel("windows"))
				count := objc.Send[uint](windows, sel("count"))
				out := make([]Window, 0, count)
				for i := range count {
					w := windows.Send(sel("objectAtIndex:"), i)
					if objc.Send[int](w, sel("windowLayer")) != 0 {
						continue
					}
					owner := w.Send(sel("owningApplication"))
					if owner == 0 {
						continue
					}
					frame := objc.Send[cgRect](w, sel("frame"))
					if frame.Size.Width <= 0 || frame.Size.Height <= 0 {
						continue
					}
					out = append(out, Window{
						ID:       WindowID(objc.Send[uint32](w, sel("windowID"))),
						Title:    goString(w.Send(sel("title"))),
						AppName:  goString(owner.Send(sel("applicationName"))),
						BundleID: goString(owner.Send(sel("bundleIdentifier"))),
						PID:      int(objc.Send[int32](owner, sel("processID"))),
						Frame: core.Bounds{
							Origin: core.Point{X: core.Points(frame.Origin.X), Y: core.Points(frame.Origin.Y)},
							Size:   core.Size{Width: core.Points(frame.Size.Width), Height: core.Points(frame.Size.Height)},
						},
						OnScreen: objc.Send[bool](w, sel("isOnScreen")),
					})
				}
				done(out, nil)
			})
		})
		cls.Send(sel("getShareableContentExcludingDesktopWindows:onScreenWindowsOnly:completionHandler:"), true, false, ready)
		ready.Release()
	})
}

// activeSessions maps each live NsgoScreenCaptureDelegate instance to its Go session.
var activeSessions struct {
	mu   sync.RWMutex
	byID map[objc.ID]*macCaptureSession
}

func registerStreamDelegateClass() objc.Class {
	if existing := objc.GetClass("NsgoScreenCaptureDelegate"); existing != 0 {
		return existing
	}
	var protocols []*objc.Protocol
	if p := objc.GetProtocol("SCStreamOutput"); p != nil {
		protocols = append(protocols, p)
	}
	if p := objc.GetProtocol("SCStreamDelegate"); p != nil {
		protocols = append(protocols, p)
	}
	cls, err := objc.RegisterClass("NsgoScreenCaptureDelegate", objc.GetClass("NSObject"), protocols, nil, []objc.MethodDef{
		{
			Cmd: sel("stream:didOutputSampleBuffer:ofType:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, sampleBuffer uintptr, outputType int) {
				if sampleBuffer == 0 || (outputType != scStreamOutputScreen && outputType != scStreamOutputAudio) {
					return
				}
				activeSessions.mu.RLock()
				s := activeSessions.byID[self]
				activeSessions.mu.RUnlock()
				if s == nil {
					return
				}
				if outputType == scStreamOutputAudio {
					s.handleAudioSampleBuffer(sampleBuffer)
				} else {
					s.handleSampleBuffer(sampleBuffer)
				}
			},
		},
		{
			Cmd: sel("stream:didStopWithError:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, errObj objc.ID) {
				activeSessions.mu.RLock()
				s := activeSessions.byID[self]
				activeSessions.mu.RUnlock()
				if s != nil {
					s.handleSystemStop(errObj)
				}
			},
		},
	})
	if err != nil {
		return objc.GetClass("NsgoScreenCaptureDelegate")
	}
	return cls
}

type macCaptureSession struct {
	opts         Options
	recordOut    string // non-empty for Record; empty for Frames
	captureAudio bool
	onFrame      func(Frame)
	onAudio      func(AudioFrame)
	doneFrame    func(error)
	doneRec      func(Recording, error)

	mu               sync.Mutex
	stopped          bool
	started          bool
	finished         bool
	stream           objc.ID
	delegate         objc.ID
	queue            uintptr
	audioQueue       uintptr
	writer           *macVideoWriter
	hasFirstPTS      bool
	firstPTS         time.Duration
	hasFirstAudioPTS bool
	firstAudioPTS    time.Duration
}

func platformFrames(o Options, frame func(Frame), done func(error)) (stop func()) {
	if !loadMacFrameworks() {
		done(ErrUnsupported)
		return func() {}
	}
	if !screenRecordingAllowed() {
		done(ErrDenied)
		return func() {}
	}
	s := &macCaptureSession{
		opts:      o,
		onFrame:   frame,
		doneFrame: done,
	}
	s.start()
	return s.stop
}

func platformRecord(path string, o Options, done func(Recording, error)) (stop func()) {
	if !loadMacFrameworks() {
		done(Recording{}, ErrUnsupported)
		return func() {}
	}
	if !screenRecordingAllowed() {
		done(Recording{}, ErrDenied)
		return func() {}
	}
	if _, err := os.Stat(path); err == nil {
		done(Recording{}, &fs.PathError{Op: "record", Path: path, Err: fs.ErrExist})
		return func() {}
	}
	s := &macCaptureSession{
		opts:      o,
		recordOut: path,
		doneRec:   done,
	}
	s.start()
	return s.stop
}

func (s *macCaptureSession) start() {
	withAutoreleasePool(func() {
		cls := objc.ID(objc.GetClass("SCShareableContent"))
		ready := objcblock.New(func(_ objc.Block, content, errObj objc.ID) {
			withAutoreleasePool(func() {
				s.mu.Lock()
				alreadyStopped := s.stopped
				s.mu.Unlock()
				if alreadyStopped {
					s.deliverDone(Recording{}, nil)
					return
				}
				if errObj != 0 || content == 0 {
					s.deliverDone(Recording{}, mapSCError(errObj, nil))
					return
				}
				s.configureAndStart(content)
			})
		})
		cls.Send(sel("getShareableContentExcludingDesktopWindows:onScreenWindowsOnly:completionHandler:"), false, false, ready)
		ready.Release()
	})
}

func (s *macCaptureSession) configureAndStart(content objc.ID) {
	filter, targetW, targetH, scale, isWindow, err := buildContentFilter(content, s.opts)
	if err != nil {
		s.deliverDone(Recording{}, err)
		return
	}
	s.startWithFilter(filter, targetW, targetH, scale, isWindow)
}

func (s *macCaptureSession) startWithFilter(filter objc.ID, targetW, targetH, scale float64, isWindow bool) {
	defer filter.Send(selRelease)

	recording := s.recordOut != ""
	crop, hasCrop, outW, outH, err := resolveCaptureGeometry(targetW, targetH, scale, s.opts, recording)
	if err != nil {
		s.deliverDone(Recording{}, err)
		return
	}

	config := objc.ID(objc.GetClass("SCStreamConfiguration")).Send(sel("new"))
	defer config.Send(selRelease)
	config.Send(sel("setWidth:"), uint(outW))
	config.Send(sel("setHeight:"), uint(outH))
	config.Send(sel("setMinimumFrameInterval:"), cmTimeFPS(s.opts.FPS))
	config.Send(sel("setPixelFormat:"), pixelFormatBGRA)
	config.Send(sel("setShowsCursor:"), s.opts.Cursor)
	config.Send(sel("setScalesToFit:"), true)
	config.Send(sel("setQueueDepth:"), int(6))
	wantAudio := s.captureAudio && s.onAudio != nil && platformAudioSupported()
	if wantAudio {
		config.Send(sel("setCapturesAudio:"), true)
		if s.opts.ExcludeSelf {
			config.Send(sel("setExcludesCurrentProcessAudio:"), true)
		}
		config.Send(sel("setSampleRate:"), int(macAudioSampleRate))
		config.Send(sel("setChannelCount:"), int(macAudioChannels))
	} else {
		config.Send(sel("setCapturesAudio:"), false)
	}
	if isWindow {
		config.Send(sel("setIgnoreShadowsSingleWindow:"), true)
	}
	if hasCrop {
		config.Send(sel("setSourceRect:"), cgRect{
			Origin: cgPoint{X: float64(crop.Min.X), Y: float64(crop.Min.Y)},
			Size:   cgSize{Width: float64(crop.Dx()), Height: float64(crop.Dy())},
		})
	}

	var writer *macVideoWriter
	if recording {
		writer, err = newMacVideoWriter(s.recordOut, outW, outH, s.opts.FPS, s.opts.Codec, true, func(wErr error) {
			go s.teardown(wErr, true)
		})
		if err != nil {
			s.deliverDone(Recording{}, err)
			return
		}
	}

	delegate := objc.ID(mac.delegateClass).Send(sel("new"))
	queue := mac.newQueue("dev.nsgo.screencapture", 0)
	stream := objc.ID(objc.GetClass("SCStream")).Send(sel("alloc")).Send(sel("initWithFilter:configuration:delegate:"), filter, config, delegate)
	if stream == 0 {
		delegate.Send(selRelease)
		if queue != 0 {
			mac.releaseQueue(queue)
		}
		if writer != nil {
			_, _ = writer.finalize(errors.New("screencapture: failed to initialize SCStream"))
		}
		s.deliverDone(Recording{}, errors.New("screencapture: failed to initialize SCStream"))
		return
	}

	var nsErr objc.ID
	added := objc.Send[bool](stream, sel("addStreamOutput:type:sampleHandlerQueue:error:"), delegate, scStreamOutputScreen, queue, unsafe.Pointer(&nsErr))
	if !added || nsErr != 0 {
		stream.Send(selRelease)
		delegate.Send(selRelease)
		if queue != 0 {
			mac.releaseQueue(queue)
		}
		addErr := mapSCError(nsErr, nil)
		if writer != nil {
			_, _ = writer.finalize(addErr)
		}
		s.deliverDone(Recording{}, addErr)
		return
	}
	var audioQueue uintptr
	if wantAudio {
		audioQueue = mac.newQueue("dev.nsgo.screencapture.audio", 0)
		if audioQueue != 0 {
			var audioErr objc.ID
			if ok := objc.Send[bool](stream, sel("addStreamOutput:type:sampleHandlerQueue:error:"), delegate, scStreamOutputAudio, audioQueue, unsafe.Pointer(&audioErr)); !ok || audioErr != 0 {
				mac.releaseQueue(audioQueue)
				audioQueue = 0
			}
		}
		if audioQueue == 0 {
			s.mu.Lock()
			s.captureAudio = false
			s.onAudio = nil
			s.mu.Unlock()
		}
	}

	activeSessions.mu.Lock()
	if activeSessions.byID == nil {
		activeSessions.byID = map[objc.ID]*macCaptureSession{}
	}
	activeSessions.byID[delegate] = s
	activeSessions.mu.Unlock()

	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		activeSessions.mu.Lock()
		delete(activeSessions.byID, delegate)
		activeSessions.mu.Unlock()
		stream.Send(selRelease)
		delegate.Send(selRelease)
		if queue != 0 {
			mac.releaseQueue(queue)
		}
		if audioQueue != 0 {
			mac.releaseQueue(audioQueue)
		}
		if writer != nil {
			_, _ = writer.finalize(nil)
		}
		s.deliverDone(Recording{}, nil)
		return
	}
	s.stream = stream
	s.delegate = delegate
	s.queue = queue
	s.audioQueue = audioQueue
	s.writer = writer
	s.mu.Unlock()

	startDone := objcblock.New(func(_ objc.Block, startErr objc.ID) {
		withAutoreleasePool(func() {
			if startErr != 0 {
				go s.teardown(mapSCError(startErr, nil), false)
				return
			}
			s.mu.Lock()
			s.started = true
			stoppedEarly := s.stopped
			s.mu.Unlock()
			if stoppedEarly {
				go s.teardown(nil, true)
			}
		})
	})
	stream.Send(sel("startCaptureWithCompletionHandler:"), startDone)
	startDone.Release()
}

func buildContentFilter(content objc.ID, o Options) (filter objc.ID, targetW, targetH, scale float64, isWindow bool, err error) {
	if o.Window != 0 {
		windows := content.Send(sel("windows"))
		for i := range objc.Send[uint](windows, sel("count")) {
			w := windows.Send(sel("objectAtIndex:"), i)
			if WindowID(objc.Send[uint32](w, sel("windowID"))) == o.Window {
				f := objc.ID(objc.GetClass("SCContentFilter")).Send(sel("alloc")).Send(sel("initWithDesktopIndependentWindow:"), w)
				if f == 0 {
					return 0, 0, 0, 0, true, errors.New("screencapture: failed to create window content filter")
				}
				rect := objc.Send[cgRect](f, sel("contentRect"))
				if rect.Size.Width <= 0 || rect.Size.Height <= 0 {
					rect = objc.Send[cgRect](w, sel("frame"))
				}
				sc := float64(objc.Send[float32](f, sel("pointPixelScale")))
				if sc <= 0 {
					sc = 1
				}
				return f, rect.Size.Width, rect.Size.Height, sc, true, nil
			}
		}
		return 0, 0, 0, 0, true, fmt.Errorf("%w: window %d", ErrNotFound, o.Window)
	}

	displays := content.Send(sel("displays"))
	var targetDisplay objc.ID
	var targetCGID uint32
	for i := range objc.Send[uint](displays, sel("count")) {
		d := displays.Send(sel("objectAtIndex:"), i)
		cgID := objc.Send[uint32](d, sel("displayID"))
		if DisplayID(strconv.FormatUint(uint64(cgID), 10)) == o.Display {
			targetDisplay = d
			targetCGID = cgID
			break
		}
	}
	if targetDisplay == 0 {
		return 0, 0, 0, 0, false, fmt.Errorf("%w: display %q", ErrNotFound, o.Display)
	}

	empty := objc.ID(objc.GetClass("NSArray")).Send(sel("array"))
	var f objc.ID
	if o.ExcludeSelf {
		pid := int32(os.Getpid())
		excludedApps := objc.ID(objc.GetClass("NSMutableArray")).Send(sel("array"))
		apps := content.Send(sel("applications"))
		for i := range objc.Send[uint](apps, sel("count")) {
			app := apps.Send(sel("objectAtIndex:"), i)
			if objc.Send[int32](app, sel("processID")) == pid {
				excludedApps.Send(sel("addObject:"), app)
			}
		}
		if objc.Send[uint](excludedApps, sel("count")) > 0 {
			f = objc.ID(objc.GetClass("SCContentFilter")).Send(sel("alloc")).Send(sel("initWithDisplay:excludingApplications:exceptingWindows:"), targetDisplay, excludedApps, empty)
		} else {
			excludedWins := objc.ID(objc.GetClass("NSMutableArray")).Send(sel("array"))
			windows := content.Send(sel("windows"))
			for i := range objc.Send[uint](windows, sel("count")) {
				w := windows.Send(sel("objectAtIndex:"), i)
				owner := w.Send(sel("owningApplication"))
				if owner != 0 && objc.Send[int32](owner, sel("processID")) == pid {
					excludedWins.Send(sel("addObject:"), w)
				}
			}
			f = objc.ID(objc.GetClass("SCContentFilter")).Send(sel("alloc")).Send(sel("initWithDisplay:excludingWindows:"), targetDisplay, excludedWins)
		}
	} else {
		f = objc.ID(objc.GetClass("SCContentFilter")).Send(sel("alloc")).Send(sel("initWithDisplay:excludingWindows:"), targetDisplay, empty)
	}
	if f == 0 {
		return 0, 0, 0, 0, false, errors.New("screencapture: failed to create display content filter")
	}

	rect := objc.Send[cgRect](f, sel("contentRect"))
	wPts, hPts := rect.Size.Width, rect.Size.Height
	if wPts <= 0 || hPts <= 0 {
		wPts = float64(objc.Send[int](targetDisplay, sel("width")))
		hPts = float64(objc.Send[int](targetDisplay, sel("height")))
	}
	sc := float64(objc.Send[float32](f, sel("pointPixelScale")))
	if sc <= 0 {
		sc = float64(displayScale(targetCGID))
	}
	if sc <= 0 {
		sc = 1
	}
	return f, math.Round(wPts), math.Round(hPts), sc, false, nil
}

func (s *macCaptureSession) handleSampleBuffer(sampleBuffer uintptr) {
	withAutoreleasePool(func() {
		if !sampleFrameDeliverable(sampleBuffer) {
			return
		}
		pixelBuf := mac.cmSampleImageBuffer(sampleBuffer)
		if pixelBuf == 0 {
			return
		}
		pts := mac.cmSamplePTS(sampleBuffer).duration()

		s.mu.Lock()
		if s.stopped || s.finished {
			s.mu.Unlock()
			return
		}
		writer := s.writer
		onFrame := s.onFrame
		var rel time.Duration
		if !s.hasFirstPTS {
			s.hasFirstPTS = true
			s.firstPTS = pts
		} else if pts > s.firstPTS {
			rel = pts - s.firstPTS
		}
		s.mu.Unlock()

		if writer != nil {
			_ = writer.appendPixelBuffer(pixelBuf, pts)
			return
		}
		if onFrame != nil {
			if f, ok := copyBGRAFrame(pixelBuf, rel); ok {
				onFrame(f)
			}
		}
	})
}

func (s *macCaptureSession) handleAudioSampleBuffer(sampleBuffer uintptr) {
	withAutoreleasePool(func() {
		pts := mac.cmSamplePTS(sampleBuffer).duration()
		s.mu.Lock()
		if s.stopped || s.finished {
			s.mu.Unlock()
			return
		}
		onAudio := s.onAudio
		var rel time.Duration
		if !s.hasFirstAudioPTS {
			s.hasFirstAudioPTS = true
			s.firstAudioPTS = pts
		} else if pts > s.firstAudioPTS {
			rel = pts - s.firstAudioPTS
		}
		s.mu.Unlock()

		if onAudio == nil {
			return
		}
		if f, ok := copyMacAudioFrame(sampleBuffer, rel); ok {
			onAudio(f)
		}
	})
}

func copyMacAudioFrame(sampleBuffer uintptr, ts time.Duration) (AudioFrame, bool) {
	numSamples := mac.cmSampleNumSamples(sampleBuffer)
	if numSamples <= 0 {
		return AudioFrame{}, false
	}
	fd := mac.cmSampleFormatDesc(sampleBuffer)
	if fd == 0 {
		return AudioFrame{}, false
	}
	asbd := mac.cmAudioFormatDescASBD(fd)
	if asbd == nil || asbd.formatID != audioFormatLinearPCM || asbd.sampleRate <= 0 || asbd.channelsPerFrame == 0 {
		return AudioFrame{}, false
	}
	var needed uintptr
	if status := mac.cmSampleAudioBufList(sampleBuffer, &needed, nil, 0, 0, 0, cmSampleFlagAssure16ByteAlign, nil); status != 0 || needed < 8 {
		return AudioFrame{}, false
	}
	words := make([]uint64, (needed+7)/8)
	var blockBuf uintptr
	if status := mac.cmSampleAudioBufList(sampleBuffer, nil, unsafe.Pointer(&words[0]), needed, 0, 0, cmSampleFlagAssure16ByteAlign, &blockBuf); status != 0 {
		return AudioFrame{}, false
	}
	if blockBuf != 0 {
		defer mac.cfRelease(blockBuf)
	}
	bufListPtr := unsafe.Pointer(&words[0])
	count := int(*(*uint32)(bufListPtr))
	if count <= 0 || needed < 8+uintptr(count)*unsafe.Sizeof(macAudioBuffer{}) {
		return AudioFrame{}, false
	}
	bufs := unsafe.Slice((*macAudioBuffer)(unsafe.Add(bufListPtr, 8)), count)
	ch := int(asbd.channelsPerFrame)
	isFloat := asbd.formatFlags&linearPCMFlagIsFloat != 0 && asbd.bitsPerChannel == 32
	isInt16 := asbd.formatFlags&linearPCMFlagIsSignedInt != 0 && asbd.bitsPerChannel == 16
	isInt32 := asbd.formatFlags&linearPCMFlagIsSignedInt != 0 && asbd.bitsPerChannel == 32
	if !isFloat && !isInt16 && !isInt32 {
		return AudioFrame{}, false
	}
	nonInterleaved := asbd.formatFlags&linearPCMFlagIsNonInterleaved != 0
	out := make([]float32, numSamples*ch)
	if nonInterleaved {
		if count < ch {
			return AudioFrame{}, false
		}
		for c := range ch {
			b := bufs[c]
			if b.data == nil {
				return AudioFrame{}, false
			}
			switch {
			case isFloat:
				if int(b.bytes) < numSamples*4 {
					return AudioFrame{}, false
				}
				src := unsafe.Slice((*float32)(b.data), numSamples)
				for i := range numSamples {
					out[i*ch+c] = src[i]
				}
			case isInt16:
				if int(b.bytes) < numSamples*2 {
					return AudioFrame{}, false
				}
				src := unsafe.Slice((*int16)(b.data), numSamples)
				for i := range numSamples {
					out[i*ch+c] = float32(src[i]) / 32768
				}
			case isInt32:
				if int(b.bytes) < numSamples*4 {
					return AudioFrame{}, false
				}
				src := unsafe.Slice((*int32)(b.data), numSamples)
				for i := range numSamples {
					out[i*ch+c] = float32(src[i]) / 2147483648
				}
			}
		}
	} else {
		b := bufs[0]
		if b.data == nil {
			return AudioFrame{}, false
		}
		total := numSamples * ch
		switch {
		case isFloat:
			if int(b.bytes) < total*4 {
				return AudioFrame{}, false
			}
			copy(out, unsafe.Slice((*float32)(b.data), total))
		case isInt16:
			if int(b.bytes) < total*2 {
				return AudioFrame{}, false
			}
			src := unsafe.Slice((*int16)(b.data), total)
			for i := range total {
				out[i] = float32(src[i]) / 32768
			}
		case isInt32:
			if int(b.bytes) < total*4 {
				return AudioFrame{}, false
			}
			src := unsafe.Slice((*int32)(b.data), total)
			for i := range total {
				out[i] = float32(src[i]) / 2147483648
			}
		}
	}
	return AudioFrame{
		Samples:    out,
		SampleRate: int(math.Round(asbd.sampleRate)),
		Channels:   ch,
		Timestamp:  ts,
	}, true
}

func sampleFrameDeliverable(sampleBuffer uintptr) bool {
	if mac.scFrameInfoStatus == 0 {
		return true
	}
	attachments := mac.cmSampleAttachments(sampleBuffer, false)
	if attachments == 0 || mac.cfArrayGetCount(attachments) == 0 {
		return true
	}
	dict := mac.cfArrayGetValueAt(attachments, 0)
	if dict == 0 {
		return true
	}
	val := mac.cfDictionaryGetVal(dict, uintptr(mac.scFrameInfoStatus))
	if val == 0 {
		return true
	}
	status := objc.Send[int](objc.ID(val), sel("integerValue"))
	return status == scFrameStatusComplete || status == scFrameStatusStarted
}

func copyBGRAFrame(pixelBuf uintptr, ts time.Duration) (Frame, bool) {
	if mac.cvPixelLock(pixelBuf, cvPixelBufferReadOnly) != 0 {
		return Frame{}, false
	}
	defer mac.cvPixelUnlock(pixelBuf, cvPixelBufferReadOnly)

	w := mac.cvPixelWidth(pixelBuf)
	h := mac.cvPixelHeight(pixelBuf)
	rowBytes := int(mac.cvPixelRow(pixelBuf))
	base := mac.cvPixelBase(pixelBuf)
	if w <= 0 || h <= 0 || rowBytes < w*4 || base == nil {
		return Frame{}, false
	}

	stride := w * 4
	pixels := make([]byte, stride*h)
	src := unsafe.Slice((*byte)(base), rowBytes*h)
	if rowBytes == stride {
		copy(pixels, src)
	} else {
		for y := range h {
			copy(pixels[y*stride:(y+1)*stride], src[y*rowBytes:y*rowBytes+stride])
		}
	}
	return Frame{
		Pixels:    pixels,
		Stride:    stride,
		Width:     w,
		Height:    h,
		Timestamp: ts,
	}, true
}

func (s *macCaptureSession) stop() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	started := s.started
	s.mu.Unlock()
	if started {
		go s.teardown(nil, true)
	}
}

func (s *macCaptureSession) handleSystemStop(errObj objc.ID) {
	withAutoreleasePool(func() {
		err := mapSCError(errObj, ErrInterrupted)
		go s.teardown(err, false)
	})
}

func (s *macCaptureSession) teardown(cause error, stopStream bool) {
	s.mu.Lock()
	if s.finished {
		s.mu.Unlock()
		return
	}
	s.finished = true
	s.stopped = true
	stream := s.stream
	delegate := s.delegate
	queue := s.queue
	audioQueue := s.audioQueue
	writer := s.writer
	s.stream, s.delegate, s.queue, s.audioQueue, s.writer = 0, 0, 0, 0, nil
	s.mu.Unlock()

	if stream != 0 && stopStream {
		stopDone := make(chan struct{})
		withAutoreleasePool(func() {
			block := objcblock.New(func(_ objc.Block, _ objc.ID) {
				close(stopDone)
			})
			stream.Send(sel("stopCaptureWithCompletionHandler:"), block)
			block.Release()
		})
		select {
		case <-stopDone:
		case <-time.After(5 * time.Second):
		}
	}

	if delegate != 0 {
		activeSessions.mu.Lock()
		delete(activeSessions.byID, delegate)
		activeSessions.mu.Unlock()
	}

	var rec Recording
	finalErr := cause
	if writer != nil {
		rec, finalErr = writer.finalize(cause)
	}

	withAutoreleasePool(func() {
		if stream != 0 {
			stream.Send(selRelease)
		}
		if delegate != 0 {
			delegate.Send(selRelease)
		}
	})
	if queue != 0 {
		mac.releaseQueue(queue)
	}
	if audioQueue != 0 {
		mac.releaseQueue(audioQueue)
	}

	s.deliverDone(rec, finalErr)
}

func (s *macCaptureSession) deliverDone(rec Recording, err error) {
	if s.doneRec != nil {
		s.doneRec(rec, err)
	} else if s.doneFrame != nil {
		s.doneFrame(err)
	}
}

var activePickers struct {
	mu   sync.RWMutex
	byID map[objc.ID]*macPickerSession
}

func registerPickerObserverClass() objc.Class {
	if objc.GetClass("SCContentSharingPicker") == 0 {
		return 0
	}
	if existing := objc.GetClass("NsgoScreenCapturePickerObserver"); existing != 0 {
		return existing
	}
	var protocols []*objc.Protocol
	if p := objc.GetProtocol("SCContentSharingPickerObserver"); p != nil {
		protocols = append(protocols, p)
	}
	cls, err := objc.RegisterClass("NsgoScreenCapturePickerObserver", objc.GetClass("NSObject"), protocols, nil, []objc.MethodDef{
		{
			Cmd: sel("contentSharingPicker:didUpdateWithFilter:forStream:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, filter objc.ID, _ objc.ID) {
				activePickers.mu.RLock()
				p := activePickers.byID[self]
				activePickers.mu.RUnlock()
				if p != nil {
					p.handlePicked(filter)
				}
			},
		},
		{
			Cmd: sel("contentSharingPicker:didCancelForStream:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, _ objc.ID) {
				activePickers.mu.RLock()
				p := activePickers.byID[self]
				activePickers.mu.RUnlock()
				if p != nil {
					p.handleCancelled()
				}
			},
		},
		{
			Cmd: sel("contentSharingPickerStartDidFailWithError:"),
			Fn: func(self objc.ID, _ objc.SEL, errObj objc.ID) {
				activePickers.mu.RLock()
				p := activePickers.byID[self]
				activePickers.mu.RUnlock()
				if p != nil {
					p.handleFailed(errObj)
				}
			},
		},
	})
	if err != nil {
		return objc.GetClass("NsgoScreenCapturePickerObserver")
	}
	return cls
}

func macPickerModes(kind SourceKind) uint {
	switch kind {
	case SourceDisplay:
		return scPickerModeDisplay
	case SourceWindow:
		return scPickerModeWindow
	default:
		return scPickerModeDisplay | scPickerModeWindow
	}
}

func runOnMacMain(fn func()) {
	withAutoreleasePool(func() {
		if objc.Send[bool](objc.ID(objc.GetClass("NSThread")), sel("isMainThread")) {
			fn()
			return
		}
		q := objc.ID(objc.GetClass("NSOperationQueue")).Send(sel("mainQueue"))
		block := objcblock.New(func(_ objc.Block) {
			withAutoreleasePool(fn)
		})
		q.Send(sel("addOperationWithBlock:"), block)
		block.Release()
	})
}

type macPickerSession struct {
	opts      PickOptions
	onFrame   func(Frame)
	onAudio   func(AudioFrame)
	doneFrame func(error)

	mu            sync.Mutex
	stopped       bool
	settled       bool
	observer      objc.ID
	streamSession *macCaptureSession
}

func platformPickFrames(_ *core.Scope, o PickOptions, frame func(Frame), audio func(AudioFrame), done func(error)) (stop func()) {
	if !loadMacFrameworks() || mac.pickerObserverClass == 0 || objc.GetClass("SCContentSharingPicker") == 0 {
		done(ErrUnsupported)
		return func() {}
	}
	p := &macPickerSession{
		opts:      o,
		onFrame:   frame,
		onAudio:   audio,
		doneFrame: done,
	}
	p.start()
	return p.stop
}

func (p *macPickerSession) start() {
	withAutoreleasePool(func() {
		obs := objc.ID(mac.pickerObserverClass).Send(sel("new"))
		activePickers.mu.Lock()
		if activePickers.byID == nil {
			activePickers.byID = map[objc.ID]*macPickerSession{}
		}
		activePickers.byID[obs] = p
		activePickers.mu.Unlock()

		p.mu.Lock()
		p.observer = obs
		p.mu.Unlock()

		runOnMacMain(func() {
			p.mu.Lock()
			if p.stopped || p.settled {
				p.mu.Unlock()
				p.detachObserver()
				return
			}
			p.mu.Unlock()

			cfg := objc.ID(objc.GetClass("SCContentSharingPickerConfiguration")).Send(sel("new"))
			defer cfg.Send(selRelease)
			cfg.Send(sel("setAllowedPickerModes:"), macPickerModes(p.opts.Sources))
			cfg.Send(sel("setAllowsChangingSelectedContent:"), false)
			if p.opts.ExcludeSelf {
				bundle := objc.ID(objc.GetClass("NSBundle")).Send(sel("mainBundle"))
				if bundle != 0 {
					bid := bundle.Send(sel("bundleIdentifier"))
					if bid != 0 {
						arr := objc.ID(objc.GetClass("NSArray")).Send(sel("arrayWithObject:"), bid)
						cfg.Send(sel("setExcludedBundleIDs:"), arr)
					}
				}
			}

			picker := objc.ID(objc.GetClass("SCContentSharingPicker")).Send(sel("sharedPicker"))
			picker.Send(sel("setDefaultConfiguration:"), cfg)
			picker.Send(sel("addObserver:"), obs)
			picker.Send(sel("setActive:"), true)
			picker.Send(sel("present"))
		})
	})
}

func (p *macPickerSession) detachObserver() {
	p.mu.Lock()
	obs := p.observer
	p.observer = 0
	p.mu.Unlock()
	if obs == 0 {
		return
	}
	activePickers.mu.Lock()
	delete(activePickers.byID, obs)
	activePickers.mu.Unlock()

	runOnMacMain(func() {
		picker := objc.ID(objc.GetClass("SCContentSharingPicker")).Send(sel("sharedPicker"))
		picker.Send(sel("removeObserver:"), obs)
		activePickers.mu.Lock()
		empty := len(activePickers.byID) == 0
		activePickers.mu.Unlock()
		if empty {
			picker.Send(sel("setActive:"), false)
		}
		obs.Send(selRelease)
	})
}

func (p *macPickerSession) handlePicked(filter objc.ID) {
	if filter == 0 {
		p.handleCancelled()
		return
	}
	p.mu.Lock()
	if p.settled || p.stopped {
		p.mu.Unlock()
		return
	}
	p.settled = true
	p.mu.Unlock()

	filter.Send(selRetain)
	p.detachObserver()

	withAutoreleasePool(func() {
		rect := objc.Send[cgRect](filter, sel("contentRect"))
		sc := float64(objc.Send[float32](filter, sel("pointPixelScale")))
		isWindow := false
		if info := objc.ID(objc.GetClass("SCShareableContent")).Send(sel("infoForFilter:"), filter); info != 0 {
			if rect.Size.Width <= 0 || rect.Size.Height <= 0 {
				rect = objc.Send[cgRect](info, sel("contentRect"))
			}
			if sc <= 0 {
				sc = float64(objc.Send[float32](info, sel("pointPixelScale")))
			}
			isWindow = objc.Send[int](info, sel("style")) == scShareableStyleWindow
		}
		if sc <= 0 {
			sc = 1
		}
		targetW, targetH := math.Round(rect.Size.Width), math.Round(rect.Size.Height)
		if targetW <= 0 {
			targetW = 1280
		}
		if targetH <= 0 {
			targetH = 720
		}

		s := &macCaptureSession{
			opts: Options{
				Width:       p.opts.Width,
				Height:      p.opts.Height,
				FPS:         p.opts.FPS,
				Cursor:      p.opts.Cursor,
				ExcludeSelf: p.opts.ExcludeSelf,
			},
			captureAudio: p.opts.Audio,
			onFrame:      p.onFrame,
			onAudio:      p.onAudio,
			doneFrame:    p.doneFrame,
		}

		p.mu.Lock()
		stoppedNow := p.stopped
		if !stoppedNow {
			p.streamSession = s
		}
		p.mu.Unlock()

		if stoppedNow {
			filter.Send(selRelease)
			p.doneFrame(nil)
			return
		}
		s.startWithFilter(filter, targetW, targetH, sc, isWindow)
	})
}

func (p *macPickerSession) handleCancelled() {
	p.mu.Lock()
	if p.settled || p.stopped {
		p.mu.Unlock()
		return
	}
	p.settled = true
	p.mu.Unlock()
	p.detachObserver()
	p.doneFrame(ErrCancelled)
}

func (p *macPickerSession) handleFailed(errObj objc.ID) {
	p.mu.Lock()
	if p.settled || p.stopped {
		p.mu.Unlock()
		return
	}
	p.settled = true
	p.mu.Unlock()
	p.detachObserver()
	withAutoreleasePool(func() {
		p.doneFrame(mapSCError(errObj, nil))
	})
}

func (p *macPickerSession) stop() {
	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		return
	}
	p.stopped = true
	s := p.streamSession
	alreadySettled := p.settled
	p.settled = true
	p.mu.Unlock()

	if s != nil {
		s.stop()
		return
	}
	p.detachObserver()
	if !alreadySettled {
		p.doneFrame(nil)
	}
}

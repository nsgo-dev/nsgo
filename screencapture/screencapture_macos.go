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
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

const (
	pixelFormatBGRA        = uint32(0x42475241) // kCVPixelFormatType_32BGRA
	scStreamOutputScreen   = 0
	scFrameStatusComplete  = 0
	scFrameStatusStarted   = 4
	scErrUserDeclined      = -3801
	cvPixelBufferReadOnly  = 1
	scPickerModeWindow     = uint(1 << 0)
	scPickerModeDisplay    = uint(1 << 4)
	scShareableStyleWindow = 1
)

type cgPoint = ffi.CGPoint

type cgSize = ffi.CGSize

type cgRect = ffi.CGRect

type cmTime = ffi.CMTime

func cmTimeNs(d time.Duration) cmTime {
	return cmTime{Value: d.Nanoseconds(), Timescale: int32(time.Second), Flags: 1}
}

func cmTimeFPS(fps int) cmTime {
	if fps <= 0 {
		fps = defaultFPS
	}
	return cmTime{Value: 1, Timescale: int32(fps), Flags: 1}
}

func cmDuration(t cmTime) time.Duration {
	const valid, indefinite = 1, 0x10
	if t.Flags&valid == 0 || t.Flags&indefinite != 0 || t.Timescale == 0 {
		return 0
	}
	return time.Duration(float64(t.Value) / float64(t.Timescale) * float64(time.Second))
}

var (
	selRetain  = ffi.RegisterName("retain")
	selRelease = ffi.RegisterName("release")
)

func sel(name string) objc.SEL { return ffi.RegisterName(name) }

var mac struct {
	once      sync.Once
	supported bool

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
		if !ffi.LoadObjC() || !ffi.LoadSystem() || !ffi.LoadCoreFoundation() || !ffi.LoadCoreGraphics() || !ffi.LoadCoreVideo() || !ffi.LoadCoreMedia() {
			return
		}

		// Require macOS 14+ ScreenCaptureKit (SCShareableContent +infoForFilter:).
		scContent := ffi.GetClass("SCShareableContent")
		if scContent == 0 || ffi.GetClass("SCStream") == 0 || ffi.GetClass("AVAssetWriter") == 0 {
			return
		}
		if !ffi.GetBoolOfSel(objc.ID(scContent), sel("respondsToSelector:"), sel("infoForFilter:")) {
			return
		}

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

func globalID(lib uintptr, name string) objc.ID {
	sym, err := purego.Dlsym(lib, name)
	if err != nil || sym == 0 {
		return 0
	}
	return **(**objc.ID)(unsafe.Pointer(&sym))
}

func withAutoreleasePool(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := ffi.ObjcAutoreleasePoolPush()
	defer ffi.ObjcAutoreleasePoolPop(pool)
	fn()
}

func nsNumberInt(v int) objc.ID {
	return ffi.GetIDOfInt(objc.ID(ffi.GetClass("NSNumber")), sel("numberWithInteger:"), v)
}

func nsErrorMessage(errObj objc.ID) string {
	if errObj == 0 {
		return "unknown error"
	}
	if desc := ffi.GoString(ffi.GetID(errObj, sel("localizedDescription"))); desc != "" {
		return desc
	}
	return fmt.Sprintf("error code %d", ffi.GetInt(errObj, sel("code")))
}

func mapSCError(errObj objc.ID, fallback error) error {
	if errObj == 0 {
		return fallback
	}
	code := ffi.GetInt(errObj, sel("code"))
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

func displayScale(displayID uint32) float32 {
	if displayID == 0 {
		return 1
	}
	mode := ffi.CGDisplayCopyDisplayMode(displayID)
	if mode == 0 {
		return 1
	}
	defer ffi.Release(mode)
	ptW := ffi.CGDisplayModeGetWidth(mode)
	pxW := ffi.CGDisplayModeGetPixelWidth(mode)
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
		cls := objc.ID(ffi.GetClass("SCShareableContent"))
		ready := objcblock.New(func(_ objc.Block, content, errObj objc.ID) {
			withAutoreleasePool(func() {
				if errObj != 0 || content == 0 {
					done(nil, mapSCError(errObj, nil))
					return
				}
				mainID := ffi.CGMainDisplayID()
				displays := ffi.GetID(content, sel("displays"))
				count := ffi.GetUint(displays, sel("count"))
				out := make([]Display, 0, count)
				for i := range count {
					d := ffi.GetIDOfUint(displays, sel("objectAtIndex:"), i)
					cgID := uint32(ffi.GetUint(d, sel("displayID")))
					bounds := ffi.CGDisplayBounds(cgID)
					if bounds.Size.Width <= 0 || bounds.Size.Height <= 0 {
						bounds = ffi.GetRect(d, sel("frame"))
					}
					name := fmt.Sprintf("Display %d", i+1)
					if ffi.CGDisplayIsBuiltin(cgID) {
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
		ffi.SendBlock(cls, sel("getShareableContentWithCompletionHandler:"), ready)
		ffi.BlockRelease(ready)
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
		cls := objc.ID(ffi.GetClass("SCShareableContent"))
		ready := objcblock.New(func(_ objc.Block, content, errObj objc.ID) {
			withAutoreleasePool(func() {
				if errObj != 0 || content == 0 {
					done(nil, mapSCError(errObj, nil))
					return
				}
				windows := ffi.GetID(content, sel("windows"))
				count := ffi.GetUint(windows, sel("count"))
				out := make([]Window, 0, count)
				for i := range count {
					w := ffi.GetIDOfUint(windows, sel("objectAtIndex:"), i)
					if ffi.GetInt(w, sel("windowLayer")) != 0 {
						continue
					}
					owner := ffi.GetID(w, sel("owningApplication"))
					if owner == 0 {
						continue
					}
					frame := ffi.GetRect(w, sel("frame"))
					if frame.Size.Width <= 0 || frame.Size.Height <= 0 {
						continue
					}
					out = append(out, Window{
						ID:       WindowID(uint32(ffi.GetUint(w, sel("windowID")))),
						Title:    ffi.GoString(ffi.GetID(w, sel("title"))),
						AppName:  ffi.GoString(ffi.GetID(owner, sel("applicationName"))),
						BundleID: ffi.GoString(ffi.GetID(owner, sel("bundleIdentifier"))),
						PID:      int(int32(ffi.GetInt(owner, sel("processID")))),
						Frame: core.Bounds{
							Origin: core.Point{X: core.Points(frame.Origin.X), Y: core.Points(frame.Origin.Y)},
							Size:   core.Size{Width: core.Points(frame.Size.Width), Height: core.Points(frame.Size.Height)},
						},
						OnScreen: ffi.GetBool(w, sel("isOnScreen")),
					})
				}
				done(out, nil)
			})
		})
		ffi.SendBoolBoolBlock(cls, sel("getShareableContentExcludingDesktopWindows:onScreenWindowsOnly:completionHandler:"), true, false, ready)
		ffi.BlockRelease(ready)
	})
}

// activeSessions maps each live NsgoScreenCaptureDelegate instance to its Go session.
var activeSessions struct {
	mu   sync.RWMutex
	byID map[objc.ID]*macCaptureSession
}

func registerStreamDelegateClass() objc.Class {
	if existing := ffi.GetClass("NsgoScreenCaptureDelegate"); existing != 0 {
		return existing
	}
	var protocols []*objc.Protocol
	if p := ffi.GetProtocol("SCStreamOutput"); p != nil {
		protocols = append(protocols, p)
	}
	if p := ffi.GetProtocol("SCStreamDelegate"); p != nil {
		protocols = append(protocols, p)
	}
	cls, err := objcblock.RegisterClass("NsgoScreenCaptureDelegate", ffi.GetClass("NSObject"), protocols, []objc.MethodDef{
		{
			Cmd: sel("stream:didOutputSampleBuffer:ofType:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, sampleBuffer uintptr, outputType int) {
				if outputType != scStreamOutputScreen || sampleBuffer == 0 {
					return
				}
				activeSessions.mu.RLock()
				s := activeSessions.byID[self]
				activeSessions.mu.RUnlock()
				if s != nil {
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
		return ffi.GetClass("NsgoScreenCaptureDelegate")
	}
	return cls
}

type macCaptureSession struct {
	opts      Options
	recordOut string // non-empty for Record; empty for Frames
	onFrame   func(Frame)
	doneFrame func(error)
	doneRec   func(Recording, error)

	mu          sync.Mutex
	stopped     bool
	started     bool
	finished    bool
	stream      objc.ID
	delegate    objc.ID
	queue       uintptr
	writer      *macVideoWriter
	hasFirstPTS bool
	firstPTS    time.Duration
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
		cls := objc.ID(ffi.GetClass("SCShareableContent"))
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
		ffi.SendBoolBoolBlock(cls, sel("getShareableContentExcludingDesktopWindows:onScreenWindowsOnly:completionHandler:"), false, false, ready)
		ffi.BlockRelease(ready)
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
	defer ffi.Send(filter, selRelease)

	recording := s.recordOut != ""
	crop, hasCrop, outW, outH, err := resolveCaptureGeometry(targetW, targetH, scale, s.opts, recording)
	if err != nil {
		s.deliverDone(Recording{}, err)
		return
	}

	config := ffi.GetID(objc.ID(ffi.GetClass("SCStreamConfiguration")), sel("new"))
	defer ffi.Send(config, selRelease)
	ffi.SendUint(config, sel("setWidth:"), uint(outW))
	ffi.SendUint(config, sel("setHeight:"), uint(outH))
	ffi.SendCMTime(config, sel("setMinimumFrameInterval:"), cmTimeFPS(s.opts.FPS))
	ffi.SendUint(config, sel("setPixelFormat:"), uint(pixelFormatBGRA))
	ffi.SendBool(config, sel("setShowsCursor:"), s.opts.Cursor)
	ffi.SendBool(config, sel("setScalesToFit:"), true)
	ffi.SendInt(config, sel("setQueueDepth:"), int(6))
	ffi.SendBool(config, sel("setCapturesAudio:"), false)
	if isWindow {
		ffi.SendBool(config, sel("setIgnoreShadowsSingleWindow:"), true)
	}
	if hasCrop {
		ffi.SendRect(config, sel("setSourceRect:"), cgRect{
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

	delegate := ffi.GetID(objc.ID(mac.delegateClass), sel("new"))
	queue := ffi.DispatchQueueCreate("dev.nsgo.screencapture", 0)
	stream := ffi.GetIDOfIDIDID(ffi.GetID(objc.ID(ffi.GetClass("SCStream")), sel("alloc")), sel("initWithFilter:configuration:delegate:"), filter, config, delegate)
	if stream == 0 {
		ffi.Send(delegate, selRelease)
		if queue != 0 {
			ffi.DispatchRelease(queue)
		}
		if writer != nil {
			_, _ = writer.finalize(errors.New("screencapture: failed to initialize SCStream"))
		}
		s.deliverDone(Recording{}, errors.New("screencapture: failed to initialize SCStream"))
		return
	}

	var nsErr objc.ID
	added := ffi.GetBoolOfIDIntUintptrPtr(stream, sel("addStreamOutput:type:sampleHandlerQueue:error:"), delegate, scStreamOutputScreen, queue, unsafe.Pointer(&nsErr))
	if !added || nsErr != 0 {
		ffi.Send(stream, selRelease)
		ffi.Send(delegate, selRelease)
		if queue != 0 {
			ffi.DispatchRelease(queue)
		}
		addErr := mapSCError(nsErr, nil)
		if writer != nil {
			_, _ = writer.finalize(addErr)
		}
		s.deliverDone(Recording{}, addErr)
		return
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
		ffi.Send(stream, selRelease)
		ffi.Send(delegate, selRelease)
		if queue != 0 {
			ffi.DispatchRelease(queue)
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
	ffi.SendBlock(stream, sel("startCaptureWithCompletionHandler:"), startDone)
	ffi.BlockRelease(startDone)
}

func buildContentFilter(content objc.ID, o Options) (filter objc.ID, targetW, targetH, scale float64, isWindow bool, err error) {
	if o.Window != 0 {
		windows := ffi.GetID(content, sel("windows"))
		for i := range ffi.GetUint(windows, sel("count")) {
			w := ffi.GetIDOfUint(windows, sel("objectAtIndex:"), i)
			if WindowID(uint32(ffi.GetUint(w, sel("windowID")))) == o.Window {
				f := ffi.GetIDOfID(ffi.GetID(objc.ID(ffi.GetClass("SCContentFilter")), sel("alloc")), sel("initWithDesktopIndependentWindow:"), w)
				if f == 0 {
					return 0, 0, 0, 0, true, errors.New("screencapture: failed to create window content filter")
				}
				rect := ffi.GetRect(f, sel("contentRect"))
				if rect.Size.Width <= 0 || rect.Size.Height <= 0 {
					rect = ffi.GetRect(w, sel("frame"))
				}
				sc := float64(ffi.GetFloat32(f, sel("pointPixelScale")))
				if sc <= 0 {
					sc = 1
				}
				return f, rect.Size.Width, rect.Size.Height, sc, true, nil
			}
		}
		return 0, 0, 0, 0, true, fmt.Errorf("%w: window %d", ErrNotFound, o.Window)
	}

	displays := ffi.GetID(content, sel("displays"))
	var targetDisplay objc.ID
	var targetCGID uint32
	for i := range ffi.GetUint(displays, sel("count")) {
		d := ffi.GetIDOfUint(displays, sel("objectAtIndex:"), i)
		cgID := uint32(ffi.GetUint(d, sel("displayID")))
		if DisplayID(strconv.FormatUint(uint64(cgID), 10)) == o.Display {
			targetDisplay = d
			targetCGID = cgID
			break
		}
	}
	if targetDisplay == 0 {
		return 0, 0, 0, 0, false, fmt.Errorf("%w: display %q", ErrNotFound, o.Display)
	}

	empty := ffi.GetID(objc.ID(ffi.GetClass("NSArray")), sel("array"))
	var f objc.ID
	if o.ExcludeSelf {
		pid := int32(os.Getpid())
		excludedApps := ffi.GetID(objc.ID(ffi.GetClass("NSMutableArray")), sel("array"))
		apps := ffi.GetID(content, sel("applications"))
		for i := range ffi.GetUint(apps, sel("count")) {
			app := ffi.GetIDOfUint(apps, sel("objectAtIndex:"), i)
			if int32(ffi.GetInt(app, sel("processID"))) == pid {
				ffi.SendID(excludedApps, sel("addObject:"), app)
			}
		}
		if ffi.GetUint(excludedApps, sel("count")) > 0 {
			f = ffi.GetIDOfIDIDID(ffi.GetID(objc.ID(ffi.GetClass("SCContentFilter")), sel("alloc")), sel("initWithDisplay:excludingApplications:exceptingWindows:"), targetDisplay, excludedApps, empty)
		} else {
			excludedWins := ffi.GetID(objc.ID(ffi.GetClass("NSMutableArray")), sel("array"))
			windows := ffi.GetID(content, sel("windows"))
			for i := range ffi.GetUint(windows, sel("count")) {
				w := ffi.GetIDOfUint(windows, sel("objectAtIndex:"), i)
				owner := ffi.GetID(w, sel("owningApplication"))
				if owner != 0 && int32(ffi.GetInt(owner, sel("processID"))) == pid {
					ffi.SendID(excludedWins, sel("addObject:"), w)
				}
			}
			f = ffi.GetIDOfIDID(ffi.GetID(objc.ID(ffi.GetClass("SCContentFilter")), sel("alloc")), sel("initWithDisplay:excludingWindows:"), targetDisplay, excludedWins)
		}
	} else {
		f = ffi.GetIDOfIDID(ffi.GetID(objc.ID(ffi.GetClass("SCContentFilter")), sel("alloc")), sel("initWithDisplay:excludingWindows:"), targetDisplay, empty)
	}
	if f == 0 {
		return 0, 0, 0, 0, false, errors.New("screencapture: failed to create display content filter")
	}

	rect := ffi.GetRect(f, sel("contentRect"))
	wPts, hPts := rect.Size.Width, rect.Size.Height
	if wPts <= 0 || hPts <= 0 {
		wPts = float64(ffi.GetInt(targetDisplay, sel("width")))
		hPts = float64(ffi.GetInt(targetDisplay, sel("height")))
	}
	sc := float64(ffi.GetFloat32(f, sel("pointPixelScale")))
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
		pixelBuf := ffi.CMSampleBufferGetImageBuffer(sampleBuffer)
		if pixelBuf == 0 {
			return
		}
		pts := cmDuration(ffi.CMSampleBufferGetPresentationTimeStamp(sampleBuffer))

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

func sampleFrameDeliverable(sampleBuffer uintptr) bool {
	if mac.scFrameInfoStatus == 0 {
		return true
	}
	attachments := ffi.CMSampleBufferGetSampleAttachmentsArray(sampleBuffer, false)
	if attachments == 0 || ffi.CFArrayGetCount(attachments) == 0 {
		return true
	}
	dict := ffi.CFArrayGetValueAtIndex(attachments, 0)
	if dict == 0 {
		return true
	}
	val := ffi.CFDictionaryGetValue(dict, uintptr(mac.scFrameInfoStatus))
	if val == 0 {
		return true
	}
	status := ffi.GetInt(objc.ID(val), sel("integerValue"))
	return status == scFrameStatusComplete || status == scFrameStatusStarted
}

func copyBGRAFrame(pixelBuf uintptr, ts time.Duration) (Frame, bool) {
	if ffi.CVPixelBufferLockBaseAddress(pixelBuf, cvPixelBufferReadOnly) != 0 {
		return Frame{}, false
	}
	defer ffi.CVPixelBufferUnlockBaseAddress(pixelBuf, cvPixelBufferReadOnly)

	w := ffi.CVPixelBufferGetWidth(pixelBuf)
	h := ffi.CVPixelBufferGetHeight(pixelBuf)
	rowBytes := int(ffi.CVPixelBufferGetBytesPerRow(pixelBuf))
	address := ffi.CVPixelBufferGetBaseAddress(pixelBuf)
	base := *(*unsafe.Pointer)(unsafe.Pointer(&address))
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
	writer := s.writer
	s.stream, s.delegate, s.queue, s.writer = 0, 0, 0, nil
	s.mu.Unlock()

	if stream != 0 && stopStream {
		stopDone := make(chan struct{})
		withAutoreleasePool(func() {
			block := objcblock.New(func(_ objc.Block, _ objc.ID) {
				close(stopDone)
			})
			ffi.SendBlock(stream, sel("stopCaptureWithCompletionHandler:"), block)
			ffi.BlockRelease(block)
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
			ffi.Send(stream, selRelease)
		}
		if delegate != 0 {
			ffi.Send(delegate, selRelease)
		}
	})
	if queue != 0 {
		ffi.DispatchRelease(queue)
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
	if ffi.GetClass("SCContentSharingPicker") == 0 {
		return 0
	}
	if existing := ffi.GetClass("NsgoScreenCapturePickerObserver"); existing != 0 {
		return existing
	}
	var protocols []*objc.Protocol
	if p := ffi.GetProtocol("SCContentSharingPickerObserver"); p != nil {
		protocols = append(protocols, p)
	}
	cls, err := objcblock.RegisterClass("NsgoScreenCapturePickerObserver", ffi.GetClass("NSObject"), protocols, []objc.MethodDef{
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
		return ffi.GetClass("NsgoScreenCapturePickerObserver")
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
		if ffi.GetBool(objc.ID(ffi.GetClass("NSThread")), sel("isMainThread")) {
			fn()
			return
		}
		q := ffi.GetID(objc.ID(ffi.GetClass("NSOperationQueue")), sel("mainQueue"))
		block := objcblock.New(func(_ objc.Block) {
			withAutoreleasePool(fn)
		})
		ffi.SendBlock(q, sel("addOperationWithBlock:"), block)
		ffi.BlockRelease(block)
	})
}

type macPickerSession struct {
	opts      PickOptions
	onFrame   func(Frame)
	doneFrame func(error)

	mu            sync.Mutex
	stopped       bool
	settled       bool
	observer      objc.ID
	streamSession *macCaptureSession
}

func platformPickFrames(_ *core.Scope, o PickOptions, frame func(Frame), done func(error)) (stop func()) {
	if !loadMacFrameworks() || mac.pickerObserverClass == 0 || ffi.GetClass("SCContentSharingPicker") == 0 {
		done(ErrUnsupported)
		return func() {}
	}
	p := &macPickerSession{
		opts:      o,
		onFrame:   frame,
		doneFrame: done,
	}
	p.start()
	return p.stop
}

func (p *macPickerSession) start() {
	withAutoreleasePool(func() {
		obs := ffi.GetID(objc.ID(mac.pickerObserverClass), sel("new"))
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

			cfg := ffi.GetID(objc.ID(ffi.GetClass("SCContentSharingPickerConfiguration")), sel("new"))
			defer ffi.Send(cfg, selRelease)
			ffi.SendUint(cfg, sel("setAllowedPickerModes:"), macPickerModes(p.opts.Sources))
			ffi.SendBool(cfg, sel("setAllowsChangingSelectedContent:"), false)
			if p.opts.ExcludeSelf {
				bundle := ffi.GetID(objc.ID(ffi.GetClass("NSBundle")), sel("mainBundle"))
				if bundle != 0 {
					bid := ffi.GetID(bundle, sel("bundleIdentifier"))
					if bid != 0 {
						arr := ffi.GetIDOfID(objc.ID(ffi.GetClass("NSArray")), sel("arrayWithObject:"), bid)
						ffi.SendID(cfg, sel("setExcludedBundleIDs:"), arr)
					}
				}
			}

			picker := ffi.GetID(objc.ID(ffi.GetClass("SCContentSharingPicker")), sel("sharedPicker"))
			ffi.SendID(picker, sel("setDefaultConfiguration:"), cfg)
			ffi.SendID(picker, sel("addObserver:"), obs)
			ffi.SendBool(picker, sel("setActive:"), true)
			ffi.Send(picker, sel("present"))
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
		picker := ffi.GetID(objc.ID(ffi.GetClass("SCContentSharingPicker")), sel("sharedPicker"))
		ffi.SendID(picker, sel("removeObserver:"), obs)
		activePickers.mu.Lock()
		empty := len(activePickers.byID) == 0
		activePickers.mu.Unlock()
		if empty {
			ffi.SendBool(picker, sel("setActive:"), false)
		}
		ffi.Send(obs, selRelease)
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

	ffi.Send(filter, selRetain)
	p.detachObserver()

	withAutoreleasePool(func() {
		rect := ffi.GetRect(filter, sel("contentRect"))
		sc := float64(ffi.GetFloat32(filter, sel("pointPixelScale")))
		isWindow := false
		if info := ffi.GetIDOfID(objc.ID(ffi.GetClass("SCShareableContent")), sel("infoForFilter:"), filter); info != 0 {
			if rect.Size.Width <= 0 || rect.Size.Height <= 0 {
				rect = ffi.GetRect(info, sel("contentRect"))
			}
			if sc <= 0 {
				sc = float64(ffi.GetFloat32(info, sel("pointPixelScale")))
			}
			isWindow = ffi.GetInt(info, sel("style")) == scShareableStyleWindow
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
			onFrame:   p.onFrame,
			doneFrame: p.doneFrame,
		}

		p.mu.Lock()
		stoppedNow := p.stopped
		if !stoppedNow {
			p.streamSession = s
		}
		p.mu.Unlock()

		if stoppedNow {
			ffi.Send(filter, selRelease)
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

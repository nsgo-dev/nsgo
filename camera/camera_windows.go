//go:build windows && !nsgoandroidhost && !nsgotui

package camera

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	coinitMultithreaded = 0x0
	rpcEChangedMode     = 0x80010106

	mfVersion     = 0x00020070
	mfStartupFull = 0

	mfSourceReaderFirstVideoStream = 0xFFFFFFFC

	mfSourceReaderFlagError             = 0x00000001
	mfSourceReaderFlagEndOfStream       = 0x00000002
	mfSourceReaderFlagNewStream         = 0x00000004
	mfSourceReaderFlagNativeMediaChange = 0x00000010
	mfSourceReaderFlagCurrentMediaChg   = 0x00000020

	hrAccessDenied               = 0x80070005
	hrNoCaptureDevices           = 0xC00DABE0
	hrVideoDeviceInvalidated     = 0xC00D3EA2
	hrHWFailedStartStreaming     = 0xC00D3704
	hrNoMoreTypes                = 0xC00D36B9
	hrMediaTypeNotFound          = 0xC00D36B8
	hrInvalidMediaType           = 0xC00D36B4
	hrSourceReaderDisconnected   = 0xC00D4A45
	consentStoreWebcam           = `Software\Microsoft\Windows\CurrentVersion\CapabilityAccessManager\ConsentStore\webcam`
	hkeyLocalMachine             = syscall.HKEY_LOCAL_MACHINE
	hkeyCurrentUser              = syscall.HKEY_CURRENT_USER
	keyRead                      = syscall.KEY_READ
	regSZ                        = syscall.REG_SZ
	regExpandSZ                  = syscall.REG_EXPAND_SZ
	maxWindowsCameraDeviceLength = 1024
)

// COM vtable slots verified against mfobjects.h, mfidl.h and mfreadwrite.h.
const (
	// IUnknown
	vtQueryInterface = 0
	vtRelease        = 2

	// IMFAttributes
	vtAttrGetUINT32          = 7
	vtAttrGetUINT64          = 8
	vtAttrGetGUID            = 10
	vtAttrGetAllocatedString = 13
	vtAttrSetUINT32          = 21
	vtAttrSetUINT64          = 22
	vtAttrSetGUID            = 24

	// IMFActivate (inherits IMFAttributes)
	vtActivateObject   = 33
	vtShutdownObject   = 34
	vtDetachObject     = 35
	vtMediaSourceShutd = 12 // IMFMediaSource::Shutdown

	// IMFSourceReader
	vtReaderSetStreamSelection  = 4
	vtReaderGetNativeMediaType  = 5
	vtReaderGetCurrentMediaType = 6
	vtReaderSetCurrentMediaType = 7
	vtReaderReadSample          = 9

	// IMFSample (inherits IMFAttributes)
	vtSampleConvertContiguous = 41

	// IMFMediaBuffer
	vtBufferLock   = 3
	vtBufferUnlock = 4

	// IMF2DBuffer
	vt2DBufferLock2D   = 3
	vt2DBufferUnlock2D = 4
)

var (
	ole32DLL       = syscall.NewLazyDLL("ole32.dll")
	coInitializeEx = ole32DLL.NewProc("CoInitializeEx")
	coUninitialize = ole32DLL.NewProc("CoUninitialize")
	coTaskMemFree  = ole32DLL.NewProc("CoTaskMemFree")

	mfplatDLL          = syscall.NewLazyDLL("mfplat.dll")
	mfStartup          = mfplatDLL.NewProc("MFStartup")
	mfShutdown         = mfplatDLL.NewProc("MFShutdown")
	mfCreateAttributes = mfplatDLL.NewProc("MFCreateAttributes")
	mfCreateMediaType  = mfplatDLL.NewProc("MFCreateMediaType")

	mfDLL               = syscall.NewLazyDLL("mf.dll")
	mfEnumDeviceSources = mfDLL.NewProc("MFEnumDeviceSources")

	mfReadWriteDLL                  = syscall.NewLazyDLL("mfreadwrite.dll")
	mfCreateSourceReaderFromSource  = mfReadWriteDLL.NewProc("MFCreateSourceReaderFromMediaSource")
	kernel32DLL                     = syscall.NewLazyDLL("kernel32.dll")
	getCurrentPackageFamilyNameProc = kernel32DLL.NewProc("GetCurrentPackageFamilyName")
)

type comGUID struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

func parseGUID(s string) comGUID {
	hex := strings.ReplaceAll(s, "-", "")
	word := func(from, to int) uint64 {
		n, err := strconv.ParseUint(hex[from:to], 16, 64)
		if err != nil {
			panic("camera: bad GUID " + s)
		}
		return n
	}
	g := comGUID{a: uint32(word(0, 8)), b: uint16(word(8, 12)), c: uint16(word(12, 16))}
	for i := range g.d {
		g.d[i] = byte(word(16+2*i, 18+2*i))
	}
	return g
}

var (
	iidIMFMediaSource     = parseGUID("279a808d-aec7-40c8-9c6b-a6b492c78a66")
	iidIMF2DBuffer        = parseGUID("7dc9d5f9-9ed9-44ec-9bbf-0600bb589fbb")
	mfAttrSourceType      = parseGUID("c60ac5fe-252a-478f-a0ef-bc8fa5f7cad3")
	mfAttrVidCapGUID      = parseGUID("8ac3587a-4ae7-42d8-99e0-0a6013eef90f")
	mfAttrFriendlyName    = parseGUID("60d0e559-52f8-4fa2-bbce-acdb34a8ec01")
	mfAttrVidCapSymLink   = parseGUID("58f0aad8-22bf-4f8a-bb3d-d2c4978c6e2f")
	mfAttrEnableVideoProc = parseGUID("fb394f3d-ccf1-42ee-bbb3-f9b845d5681d")
	mfMTMajorType         = parseGUID("48eba18e-f8c9-4687-bf11-0a74c9f96a8f")
	mfMTSubtype           = parseGUID("f7e34c9a-42e8-4714-b74b-cb29d72c35e5")
	mfMTFrameSize         = parseGUID("1652c33d-d6b2-4012-b834-72030849a37d")
	mfMTFrameRate         = parseGUID("c459a2e8-3d2c-4e44-b132-fee5156c7bb0")
	mfMTDefaultStride     = parseGUID("644b4e48-1e02-4516-b0eb-c01ca9d49ac6")
	mfMediaTypeVideo      = parseGUID("73646976-0000-0010-8000-00aa00389b71")
	mfVideoFormatNV12     = parseGUID("3231564e-0000-0010-8000-00aa00389b71")
	mfVideoFormatI420     = parseGUID("30323449-0000-0010-8000-00aa00389b71")
	mfVideoFormatRGB32    = parseGUID("00000016-0000-0010-8000-00aa00389b71")
	mfVideoFormatARGB32   = parseGUID("00000015-0000-0010-8000-00aa00389b71")
)

type comObj struct {
	vtbl *[64]uintptr
}

//go:uintptrescapes
func (o *comObj) call(method int, args ...uintptr) uintptr {
	var buf [12]uintptr
	all := append(buf[:0], uintptr(unsafe.Pointer(o)))
	r, _, _ := syscall.SyscallN(o.vtbl[method], append(all, args...)...)
	return r
}

func (o *comObj) query(iid *comGUID) *comObj {
	if o == nil {
		return nil
	}
	var out *comObj
	if failedHR(o.call(vtQueryInterface, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))) {
		return nil
	}
	return out
}

func (o *comObj) release() {
	if o != nil {
		o.call(vtRelease)
	}
}

func failedHR(hr uintptr) bool { return int32(hr) < 0 }

func mfAvailable() bool {
	return ole32DLL.Load() == nil &&
		mfplatDLL.Load() == nil &&
		mfDLL.Load() == nil &&
		mfReadWriteDLL.Load() == nil &&
		mfStartup.Find() == nil &&
		mfCreateAttributes.Find() == nil &&
		mfEnumDeviceSources.Find() == nil &&
		mfCreateSourceReaderFromSource.Find() == nil
}

func windowsCameraDenied() bool {
	machine := regStringValue(hkeyLocalMachine, consentStoreWebcam, "Value")
	user := regStringValue(hkeyCurrentUser, consentStoreWebcam, "Value")
	appKey := windowsPackageFamilyName()
	if appKey == "" {
		appKey = "NonPackaged"
	}
	app := regStringValue(hkeyCurrentUser, consentStoreWebcam+`\`+appKey, "Value")
	for _, v := range []string{machine, user, app} {
		if strings.EqualFold(v, "Deny") {
			return true
		}
	}
	return false
}

func windowsPackageFamilyName() string {
	if getCurrentPackageFamilyNameProc.Find() != nil {
		return ""
	}
	var n uint32
	getCurrentPackageFamilyNameProc.Call(uintptr(unsafe.Pointer(&n)), 0)
	if n == 0 || n > maxWindowsCameraDeviceLength {
		return ""
	}
	buf := make([]uint16, n)
	if r, _, _ := getCurrentPackageFamilyNameProc.Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&buf[0]))); r != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func regStringValue(root syscall.Handle, path, name string) string {
	sub, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	var key syscall.Handle
	if err := syscall.RegOpenKeyEx(root, sub, 0, keyRead, &key); err != nil {
		return ""
	}
	defer syscall.RegCloseKey(key)

	valName, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return ""
	}
	var typ, size uint32
	if err := syscall.RegQueryValueEx(key, valName, nil, &typ, nil, &size); err != nil || size == 0 {
		return ""
	}
	if typ != regSZ && typ != regExpandSZ {
		return ""
	}
	buf := make([]uint16, size/2+1)
	if err := syscall.RegQueryValueEx(key, valName, nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &size); err != nil {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func getAttrString(attr *comObj, key *comGUID) string {
	var ptr *uint16
	var n uint32
	if failedHR(attr.call(vtAttrGetAllocatedString, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(&ptr)), uintptr(unsafe.Pointer(&n)))) || ptr == nil {
		return ""
	}
	defer coTaskMemFree.Call(uintptr(unsafe.Pointer(ptr)))
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(unsafe.Slice(ptr, n))
}

func platformSupported() bool {
	return mfAvailable()
}

func withWindowsMF(fn func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := coInitializeEx.Call(0, coinitMultithreaded)
	coInited := !failedHR(hr)
	if !coInited && uint32(hr) != rpcEChangedMode {
		return fmt.Errorf("camera: CoInitializeEx failed: HRESULT 0x%08x", uint32(hr))
	}
	if coInited {
		defer coUninitialize.Call()
	}

	hr, _, _ = mfStartup.Call(mfVersion, mfStartupFull)
	if failedHR(hr) {
		return fmt.Errorf("camera: MFStartup failed: HRESULT 0x%08x", uint32(hr))
	}
	defer mfShutdown.Call()
	return fn()
}

func enumWindowsActivates() ([]*comObj, []Device, error) {
	var attrs *comObj
	hr, _, _ := mfCreateAttributes.Call(uintptr(unsafe.Pointer(&attrs)), 1)
	if failedHR(hr) || attrs == nil {
		return nil, nil, fmt.Errorf("camera: MFCreateAttributes failed: HRESULT 0x%08x", uint32(hr))
	}
	defer attrs.release()

	if hr := attrs.call(vtAttrSetGUID, uintptr(unsafe.Pointer(&mfAttrSourceType)), uintptr(unsafe.Pointer(&mfAttrVidCapGUID))); failedHR(hr) {
		return nil, nil, fmt.Errorf("camera: SetGUID failed: HRESULT 0x%08x", uint32(hr))
	}

	var raw **comObj
	var count uint32
	hr, _, _ = mfEnumDeviceSources.Call(uintptr(unsafe.Pointer(attrs)), uintptr(unsafe.Pointer(&raw)), uintptr(unsafe.Pointer(&count)))
	if failedHR(hr) {
		if uint32(hr) == hrAccessDenied {
			return nil, nil, ErrDenied
		}
		return nil, nil, fmt.Errorf("camera: MFEnumDeviceSources failed: HRESULT 0x%08x", uint32(hr))
	}
	if raw == nil || count == 0 {
		return nil, nil, nil
	}
	defer coTaskMemFree.Call(uintptr(unsafe.Pointer(raw)))

	slice := unsafe.Slice(raw, count)
	activates := make([]*comObj, count)
	devices := make([]Device, 0, count)
	for i, act := range slice {
		activates[i] = act
		id := getAttrString(act, &mfAttrVidCapSymLink)
		name := getAttrString(act, &mfAttrFriendlyName)
		if id == "" {
			id = fmt.Sprintf("video:%d", i)
		}
		if name == "" {
			name = fmt.Sprintf("Camera %d", i+1)
		}
		devices = append(devices, Device{
			ID:      DeviceID(id),
			Name:    name,
			Facing:  inferFacingFromName(name),
			Default: i == 0,
		})
	}
	return activates, devices, nil
}

func platformDevices(done func([]Device, error)) {
	if !mfAvailable() {
		done(nil, ErrUnsupported)
		return
	}
	if windowsCameraDenied() {
		done(nil, ErrDenied)
		return
	}
	go func() {
		var list []Device
		err := withWindowsMF(func() error {
			acts, devs, err := enumWindowsActivates()
			for _, a := range acts {
				a.release()
			}
			if err != nil {
				return err
			}
			list = devs
			return nil
		})
		done(list, err)
	}()
}

func platformFrames(o Options, frame func(Frame), done func(error)) (stop func()) {
	if !mfAvailable() {
		done(ErrUnsupported)
		return func() {}
	}
	if windowsCameraDenied() {
		done(ErrDenied)
		return func() {}
	}
	var stopped atomic.Bool
	var finishOnce sync.Once
	finish := func(err error) {
		finishOnce.Do(func() {
			if done != nil {
				done(err)
			}
		})
	}
	go func() {
		err := runWindowsCameraStream(o, &stopped, frame)
		if stopped.Load() {
			finish(nil)
			return
		}
		finish(err)
	}()
	return func() {
		stopped.Store(true)
	}
}

func runWindowsCameraStream(o Options, stopped *atomic.Bool, onFrame func(Frame)) error {
	return withWindowsMF(func() error {
		if stopped.Load() {
			return nil
		}
		acts, devs, err := enumWindowsActivates()
		if err != nil {
			for _, a := range acts {
				a.release()
			}
			return err
		}
		chosen, ok := selectDevice(devs, o.Device, o.Facing)
		if !ok {
			for _, a := range acts {
				a.release()
			}
			if o.Device != "" {
				return fmt.Errorf("%w: device %q", ErrNotFound, o.Device)
			}
			return fmt.Errorf("%w: no camera is connected", ErrNotFound)
		}
		var selectedAct *comObj
		for i, d := range devs {
			if d.ID == chosen.ID && selectedAct == nil {
				selectedAct = acts[i]
			} else {
				acts[i].release()
			}
		}
		if selectedAct == nil {
			return ErrNotFound
		}
		defer selectedAct.release()

		var source *comObj
		if hr := selectedAct.call(vtActivateObject, uintptr(unsafe.Pointer(&iidIMFMediaSource)), uintptr(unsafe.Pointer(&source))); failedHR(hr) || source == nil {
			if uint32(hr) == hrAccessDenied {
				return ErrDenied
			}
			return fmt.Errorf("camera: ActivateObject failed: HRESULT 0x%08x", uint32(hr))
		}
		defer func() {
			source.call(vtMediaSourceShutd)
			source.release()
		}()

		var readerAttrs *comObj
		if hr, _, _ := mfCreateAttributes.Call(uintptr(unsafe.Pointer(&readerAttrs)), 1); !failedHR(hr) && readerAttrs != nil {
			defer readerAttrs.release()
			readerAttrs.call(vtAttrSetUINT32, uintptr(unsafe.Pointer(&mfAttrEnableVideoProc)), 1)
		}

		var reader *comObj
		hr, _, _ := mfCreateSourceReaderFromSource.Call(
			uintptr(unsafe.Pointer(source)),
			uintptr(unsafe.Pointer(readerAttrs)),
			uintptr(unsafe.Pointer(&reader)),
		)
		if failedHR(hr) || reader == nil {
			if uint32(hr) == hrAccessDenied {
				return ErrDenied
			}
			return fmt.Errorf("camera: MFCreateSourceReaderFromMediaSource failed: HRESULT 0x%08x", uint32(hr))
		}
		defer reader.release()

		reader.call(vtReaderSetStreamSelection, mfSourceReaderFirstVideoStream, 1)

		activeFmt, width, height, defStride, err := configureWindowsReaderMediaType(reader, o)
		if err != nil {
			return err
		}

		var hasFirstTS bool
		var firstTS int64
		mirrored := chosen.Facing == FacingFront
		for !stopped.Load() {
			var actualStream, streamFlags uint32
			var sampleTS int64
			var sample *comObj
			hr := reader.call(
				vtReaderReadSample,
				mfSourceReaderFirstVideoStream,
				0,
				uintptr(unsafe.Pointer(&actualStream)),
				uintptr(unsafe.Pointer(&streamFlags)),
				uintptr(unsafe.Pointer(&sampleTS)),
				uintptr(unsafe.Pointer(&sample)),
			)
			if stopped.Load() {
				if sample != nil {
					sample.release()
				}
				return nil
			}
			if failedHR(hr) {
				if sample != nil {
					sample.release()
				}
				switch uint32(hr) {
				case hrAccessDenied:
					return ErrDenied
				case hrVideoDeviceInvalidated, hrHWFailedStartStreaming, hrSourceReaderDisconnected, hrNoCaptureDevices:
					return ErrInterrupted
				default:
					return fmt.Errorf("%w: ReadSample HRESULT 0x%08x", ErrInterrupted, uint32(hr))
				}
			}
			if streamFlags&mfSourceReaderFlagError != 0 || streamFlags&mfSourceReaderFlagEndOfStream != 0 {
				if sample != nil {
					sample.release()
				}
				return ErrInterrupted
			}
			if streamFlags&(mfSourceReaderFlagCurrentMediaChg|mfSourceReaderFlagNativeMediaChange) != 0 {
				if f, w, h, s, ok := readCurrentWindowsMediaType(reader); ok {
					activeFmt, width, height, defStride = f, w, h, s
				}
			}
			if sample == nil {
				continue
			}
			var rel time.Duration
			if !hasFirstTS {
				hasFirstTS = true
				firstTS = sampleTS
			} else if sampleTS > firstTS {
				// Media Foundation timestamps are in 100-nanosecond ticks.
				rel = time.Duration(sampleTS-firstTS) * 100
			}
			frame, ok := extractWindowsSample(sample, activeFmt, width, height, defStride, rel, mirrored)
			sample.release()
			if !ok {
				continue
			}
			if o.Format != FormatAny && frame.Format != o.Format {
				frame = convertFrame(frame, o.Format)
			}
			if onFrame != nil && !stopped.Load() {
				onFrame(frame)
			}
		}
		return nil
	})
}

func configureWindowsReaderMediaType(reader *comObj, o Options) (PixelFormat, int, int, int, error) {
	// First select the closest native resolution/FPS if hints were supplied.
	if o.Width > 0 && o.Height > 0 {
		var best *comObj
		bestScore := math.MaxFloat64
		for idx := uint32(0); ; idx++ {
			var mt *comObj
			hr := reader.call(vtReaderGetNativeMediaType, mfSourceReaderFirstVideoStream, uintptr(idx), uintptr(unsafe.Pointer(&mt)))
			if failedHR(hr) || mt == nil {
				break
			}
			var sizeVal uint64
			if !failedHR(mt.call(vtAttrGetUINT64, uintptr(unsafe.Pointer(&mfMTFrameSize)), uintptr(unsafe.Pointer(&sizeVal)))) {
				w := int(uint32(sizeVal >> 32))
				h := int(uint32(sizeVal & 0xffffffff))
				dw := float64(w - o.Width)
				dh := float64(h - o.Height)
				score := dw*dw + dh*dh
				if o.FPS > 0 {
					var rateVal uint64
					if !failedHR(mt.call(vtAttrGetUINT64, uintptr(unsafe.Pointer(&mfMTFrameRate)), uintptr(unsafe.Pointer(&rateVal)))) {
						num := uint32(rateVal >> 32)
						den := uint32(rateVal & 0xffffffff)
						if den > 0 {
							fps := float64(num) / float64(den)
							score += math.Abs(fps-float64(o.FPS)) * 100
						}
					}
				}
				if score < bestScore {
					if best != nil {
						best.release()
					}
					best = mt
					bestScore = score
					continue
				}
			}
			mt.release()
		}
		if best != nil {
			reader.call(vtReaderSetCurrentMediaType, mfSourceReaderFirstVideoStream, 0, uintptr(unsafe.Pointer(best)))
			best.release()
		}
	}

	// Request a decoded output subtype supported by IMFSourceReader video processing.
	candidates := []*comGUID{&mfVideoFormatNV12, &mfVideoFormatRGB32, &mfVideoFormatARGB32}
	switch o.Format {
	case FormatBGRA, FormatRGBA:
		candidates = []*comGUID{&mfVideoFormatRGB32, &mfVideoFormatARGB32, &mfVideoFormatNV12}
	case FormatI420:
		candidates = []*comGUID{&mfVideoFormatI420, &mfVideoFormatNV12, &mfVideoFormatRGB32}
	}
	for _, sub := range candidates {
		var mt *comObj
		if hr, _, _ := mfCreateMediaType.Call(uintptr(unsafe.Pointer(&mt))); failedHR(hr) || mt == nil {
			continue
		}
		mt.call(vtAttrSetGUID, uintptr(unsafe.Pointer(&mfMTMajorType)), uintptr(unsafe.Pointer(&mfMediaTypeVideo)))
		mt.call(vtAttrSetGUID, uintptr(unsafe.Pointer(&mfMTSubtype)), uintptr(unsafe.Pointer(sub)))
		if o.Width > 0 && o.Height > 0 {
			packed := (uint64(uint32(o.Width)) << 32) | uint64(uint32(o.Height))
			mt.call(vtAttrSetUINT64, uintptr(unsafe.Pointer(&mfMTFrameSize)), uintptr(packed))
		}
		if o.FPS > 0 {
			packed := (uint64(uint32(o.FPS)) << 32) | 1
			mt.call(vtAttrSetUINT64, uintptr(unsafe.Pointer(&mfMTFrameRate)), uintptr(packed))
		}
		hr := reader.call(vtReaderSetCurrentMediaType, mfSourceReaderFirstVideoStream, 0, uintptr(unsafe.Pointer(mt)))
		mt.release()
		if !failedHR(hr) {
			break
		}
	}

	f, w, h, stride, ok := readCurrentWindowsMediaType(reader)
	if !ok {
		return FormatAny, 0, 0, 0, errors.New("camera: failed to negotiate Media Foundation video format")
	}
	return f, w, h, stride, nil
}

func readCurrentWindowsMediaType(reader *comObj) (PixelFormat, int, int, int, bool) {
	var mt *comObj
	if failedHR(reader.call(vtReaderGetCurrentMediaType, mfSourceReaderFirstVideoStream, uintptr(unsafe.Pointer(&mt)))) || mt == nil {
		return FormatAny, 0, 0, 0, false
	}
	defer mt.release()

	var sub comGUID
	if failedHR(mt.call(vtAttrGetGUID, uintptr(unsafe.Pointer(&mfMTSubtype)), uintptr(unsafe.Pointer(&sub)))) {
		return FormatAny, 0, 0, 0, false
	}
	var fmtOut PixelFormat
	switch sub {
	case mfVideoFormatNV12:
		fmtOut = FormatNV12
	case mfVideoFormatI420:
		fmtOut = FormatI420
	case mfVideoFormatRGB32, mfVideoFormatARGB32:
		fmtOut = FormatBGRA
	default:
		return FormatAny, 0, 0, 0, false
	}
	var sizeVal uint64
	if failedHR(mt.call(vtAttrGetUINT64, uintptr(unsafe.Pointer(&mfMTFrameSize)), uintptr(unsafe.Pointer(&sizeVal)))) {
		return FormatAny, 0, 0, 0, false
	}
	w := int(uint32(sizeVal >> 32))
	h := int(uint32(sizeVal & 0xffffffff))
	if w <= 0 || h <= 0 {
		return FormatAny, 0, 0, 0, false
	}
	var strideU32 uint32
	defStride := 0
	if !failedHR(mt.call(vtAttrGetUINT32, uintptr(unsafe.Pointer(&mfMTDefaultStride)), uintptr(unsafe.Pointer(&strideU32)))) {
		defStride = int(int32(strideU32))
	}
	return fmtOut, w, h, defStride, true
}

func extractWindowsSample(sample *comObj, format PixelFormat, width, height, defStride int, ts time.Duration, mirrored bool) (Frame, bool) {
	var buf *comObj
	if failedHR(sample.call(vtSampleConvertContiguous, uintptr(unsafe.Pointer(&buf)))) || buf == nil {
		return Frame{}, false
	}
	defer buf.release()

	// Prefer IMF2DBuffer::Lock2D for stride-accurate access.
	var dataPtr *byte
	var pitch int32
	var curLen uint32
	buf2D := buf.query(&iidIMF2DBuffer)
	if buf2D != nil {
		defer buf2D.release()
		if !failedHR(buf2D.call(vt2DBufferLock2D, uintptr(unsafe.Pointer(&dataPtr)), uintptr(unsafe.Pointer(&pitch)))) && dataPtr != nil {
			defer buf2D.call(vt2DBufferUnlock2D)
			return copyWindowsPixels(dataPtr, int(pitch), 0, format, width, height, ts, mirrored)
		}
	}

	var maxLen uint32
	if failedHR(buf.call(vtBufferLock, uintptr(unsafe.Pointer(&dataPtr)), uintptr(unsafe.Pointer(&maxLen)), uintptr(unsafe.Pointer(&curLen)))) || dataPtr == nil {
		return Frame{}, false
	}
	defer buf.call(vtBufferUnlock)

	stride := defStride
	if stride == 0 {
		if format == FormatBGRA {
			stride = width * 4
		} else {
			stride = width
		}
	}
	// IMFMediaBuffer::Lock always returns the lowest address in memory, whereas
	// copyWindowsPixels expects scanline 0 (the top row, at the end of the buffer
	// for bottom-up RGB32 with a negative stride).
	if stride < 0 {
		absStride := -stride
		if height <= 0 || (curLen > 0 && int(curLen) < absStride*height) {
			return Frame{}, false
		}
		dataPtr = (*byte)(unsafe.Add(unsafe.Pointer(dataPtr), (height-1)*absStride))
	}
	return copyWindowsPixels(dataPtr, stride, int(curLen), format, width, height, ts, mirrored)
}

func copyWindowsPixels(base *byte, pitch, curLen int, format PixelFormat, width, height int, ts time.Duration, mirrored bool) (Frame, bool) {
	if base == nil || width <= 0 || height <= 0 {
		return Frame{}, false
	}
	absPitch := pitch
	bottomUp := false
	if absPitch < 0 {
		absPitch = -absPitch
		bottomUp = true
	}
	switch format {
	case FormatBGRA:
		rowBytes := width * 4
		if absPitch < rowBytes {
			return Frame{}, false
		}
		if curLen > 0 && curLen < absPitch*height {
			return Frame{}, false
		}
		dst := make([]byte, rowBytes*height)
		for row := range height {
			var srcPtr unsafe.Pointer
			if bottomUp {
				// Lock2D returns pointer to scanline 0; negative pitch steps upward in memory.
				srcPtr = unsafe.Add(unsafe.Pointer(base), -row*absPitch)
			} else {
				srcPtr = unsafe.Add(unsafe.Pointer(base), row*absPitch)
			}
			srcRow := unsafe.Slice((*byte)(srcPtr), rowBytes)
			dstRow := dst[row*rowBytes : (row+1)*rowBytes]
			copy(dstRow, srcRow)
			// RGB32 leaves the 4th byte undefined; force opaque alpha for BGRA.
			for x := 3; x < rowBytes; x += 4 {
				dstRow[x] = 0xff
			}
		}
		return Frame{
			Data:      dst,
			Format:    FormatBGRA,
			Width:     width,
			Height:    height,
			Stride:    rowBytes,
			Planes:    packedPlanes(rowBytes, height),
			Timestamp: ts,
			Mirrored:  mirrored,
		}, true

	case FormatNV12:
		if absPitch < width {
			return Frame{}, false
		}
		uvH := (height + 1) / 2
		uvW := ((width + 1) / 2) * 2
		if curLen > 0 && curLen < absPitch*(height+uvH) {
			return Frame{}, false
		}
		planes, total := nv12Planes(width, height)
		dst := make([]byte, total)
		for row := range height {
			srcRow := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(base), row*absPitch)), width)
			copy(dst[row*width:(row+1)*width], srcRow)
		}
		uvBase := unsafe.Add(unsafe.Pointer(base), height*absPitch)
		uvOff := planes[1].Offset
		for row := range uvH {
			srcRow := unsafe.Slice((*byte)(unsafe.Add(uvBase, row*absPitch)), uvW)
			copy(dst[uvOff+row*uvW:uvOff+(row+1)*uvW], srcRow)
		}
		return Frame{
			Data:      dst,
			Format:    FormatNV12,
			Width:     width,
			Height:    height,
			Stride:    planes[0].Stride,
			Planes:    planes,
			Timestamp: ts,
			Mirrored:  mirrored,
		}, true

	case FormatI420:
		if absPitch < width {
			return Frame{}, false
		}
		cW := (width + 1) / 2
		cH := (height + 1) / 2
		cPitch := max(absPitch/2, cW)
		if curLen > 0 && curLen < absPitch*height+2*cPitch*cH {
			return Frame{}, false
		}
		planes, total := i420Planes(width, height)
		dst := make([]byte, total)
		for row := range height {
			srcRow := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(base), row*absPitch)), width)
			copy(dst[row*width:(row+1)*width], srcRow)
		}
		uBase := unsafe.Add(unsafe.Pointer(base), height*absPitch)
		uOff := planes[1].Offset
		for row := range cH {
			srcRow := unsafe.Slice((*byte)(unsafe.Add(uBase, row*cPitch)), cW)
			copy(dst[uOff+row*cW:uOff+(row+1)*cW], srcRow)
		}
		vBase := unsafe.Add(uBase, cH*cPitch)
		vOff := planes[2].Offset
		for row := range cH {
			srcRow := unsafe.Slice((*byte)(unsafe.Add(vBase, row*cPitch)), cW)
			copy(dst[vOff+row*cW:vOff+(row+1)*cW], srcRow)
		}
		return Frame{
			Data:      dst,
			Format:    FormatI420,
			Width:     width,
			Height:    height,
			Stride:    planes[0].Stride,
			Planes:    planes,
			Timestamp: ts,
			Mirrored:  mirrored,
		}, true
	}
	return Frame{}, false
}

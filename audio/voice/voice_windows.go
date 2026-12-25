//go:build windows && !nsgotui && !nsgoandroidhost

package voice

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"structs"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	winCoinitMultithreaded = 0
	winSOK                 = 0
	winSFalse              = 1
	winENoInterface        = 0x80004002
	winRPCChangedMode      = 0x80010106
	winClsctxAll           = 0x17

	winFlowRender  = 0 // eRender
	winFlowCapture = 1 // eCapture

	winRoleConsole        = 0 // eConsole
	winRoleCommunications = 2 // eCommunications

	winShareModeShared              = 0
	winStreamFlagsEventCallback     = 0x00040000
	winStreamFlagsSrcDefaultQuality = 0x08000000
	winStreamFlagsAutoConvertPCM    = 0x80000000
	winStreamFlagsDuplex            = winStreamFlagsEventCallback | winStreamFlagsAutoConvertPCM | winStreamFlagsSrcDefaultQuality
	winBufferFlagSilent             = 0x2
	winWaveFormatIEEEFloat          = 3
	winAudioCategoryCommunications  = 3
	winHRAccessDenied               = 0x80070005
	winHRNotFound                   = 0x80070490
	winHRDeviceInvalidated          = 0x88890004
	winHRDeviceInUse                = 0x8889000A
	winHRServiceNotRunning          = 0x88890010
	winHRResourcesInvalidated       = 0x88890026
	winWaitObject0                  = 0
	winConsentStoreMic              = `Software\Microsoft\Windows\CurrentVersion\CapabilityAccessManager\ConsentStore\microphone`
	winDeviceStateActive            = 0x00000001
)

// WASAPI COM vtable slots (mmdeviceapi.h and audioclient.h).
const (
	winEnumGetDefaultEndpoint = 4
	winEnumGetDevice          = 5
	winEnumRegisterNotify     = 6
	winEnumUnregisterNotify   = 7
	winDevActivate            = 3
	winDevGetID               = 5
	winACInitialize           = 3
	winACGetBufferSize        = 4
	winACGetStreamLatency     = 5
	winACGetCurrentPadding    = 6
	winACStart                = 10
	winACStop                 = 11
	winACReset                = 12
	winACSetEventHandle       = 13
	winACGetService           = 14
	winAC2SetClientProperties = 16
	winARCGetBuffer           = 3
	winARCReleaseBuffer       = 4
	winACCGetBuffer           = 3
	winACCReleaseBuffer       = 4
	winACCGetNextPacketSize   = 5
	winAECSetRenderEndpoint   = 3
)

var (
	winOle32                   = syscall.NewLazyDLL("ole32.dll")
	winCoInitializeEx          = winOle32.NewProc("CoInitializeEx")
	winCoUninitialize          = winOle32.NewProc("CoUninitialize")
	winCoCreateInstance        = winOle32.NewProc("CoCreateInstance")
	winCoTaskMemFree           = winOle32.NewProc("CoTaskMemFree")
	winKernel32                = syscall.NewLazyDLL("kernel32.dll")
	winCreateEventW            = winKernel32.NewProc("CreateEventW")
	winSetEvent                = winKernel32.NewProc("SetEvent")
	winResetEvent              = winKernel32.NewProc("ResetEvent")
	winCloseHandle             = winKernel32.NewProc("CloseHandle")
	winWaitForMultipleObjects  = winKernel32.NewProc("WaitForMultipleObjects")
	winGetCurrentPkgFamilyName = winKernel32.NewProc("GetCurrentPackageFamilyName")
	winAvrt                    = syscall.NewLazyDLL("avrt.dll")
	winAvSetMmThreadCharsW     = winAvrt.NewProc("AvSetMmThreadCharacteristicsW")
	winAvRevertMmThreadChars   = winAvrt.NewProc("AvRevertMmThreadCharacteristics")
)

type winGUID struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

func parseWinGUID(s string) winGUID {
	hex := strings.ReplaceAll(s, "-", "")
	word := func(from, to int) uint64 {
		n, err := strconv.ParseUint(hex[from:to], 16, 64)
		if err != nil {
			panic("bad GUID " + s)
		}
		return n
	}
	g := winGUID{a: uint32(word(0, 8)), b: uint16(word(8, 12)), c: uint16(word(12, 16))}
	for i := range g.d {
		g.d[i] = byte(word(16+2*i, 18+2*i))
	}
	return g
}

var (
	winCLSIDMMDeviceEnumerator      = parseWinGUID("BCDE0395-E52F-467C-8E3D-C4579291692E")
	winIIDUnknown                   = parseWinGUID("00000000-0000-0000-C000-000000000046")
	winIIDMMDeviceEnumerator        = parseWinGUID("A95664D2-9614-4F35-A746-DE8DB63617E6")
	winIIDMMNotificationClient      = parseWinGUID("7991EEC9-7E89-4D85-8390-6C703CEC60C0")
	winIIDAudioClient               = parseWinGUID("1CB9AD4C-DBFA-4C32-B178-C2F568A703B2")
	winIIDAudioClient2              = parseWinGUID("726778CD-F60A-4EDA-82DE-E47610CD78AA")
	winIIDAudioRenderClient         = parseWinGUID("F294ACFC-3146-4483-A7BF-ADDCA7C260E2")
	winIIDAudioCaptureClient        = parseWinGUID("C8ADBD64-E71E-48A0-A4DE-185C395CD317")
	winIIDAcousticEchoCancelControl = parseWinGUID("F4AE25B5-AAA3-437D-B6B3-DBBE2D0E9549")
)

type winCOMObj struct{ vtbl *[32]uintptr }

//go:uintptrescapes
func (o *winCOMObj) call(method int, args ...uintptr) uintptr {
	var buf [10]uintptr
	all := append(buf[:0], uintptr(unsafe.Pointer(o)))
	r, _, _ := syscall.SyscallN(o.vtbl[method], append(all, args...)...)
	return r
}

func (o *winCOMObj) release() {
	if o != nil {
		o.call(2)
	}
}

func winFailed(hr uintptr) bool { return int32(hr) < 0 }

func winIsDeviceLost(hr uintptr) bool {
	code := uint32(hr)
	return code == winHRDeviceInvalidated || code == winHRServiceNotRunning || code == winHRResourcesInvalidated
}

func mapWinError(op string, hr uintptr) error {
	code := uint32(hr)
	switch code {
	case winHRAccessDenied:
		return ErrDenied
	case winHRDeviceInUse:
		return ErrBusy
	case winHRNotFound:
		return fmt.Errorf("%w: %s (HRESULT 0x%08x)", ErrNoDevice, op, code)
	default:
		return fmt.Errorf("%w: %s (HRESULT 0x%08x)", ErrUnavailable, op, code)
	}
}

type winWaveFormatEx struct {
	_              structs.HostLayout
	formatTag      uint16
	channels       uint16
	samplesPerSec  uint32
	avgBytesPerSec uint32
	blockAlign     uint16
	bitsPerSample  uint16
	cbSize         uint16
}

type winAudioClientProps struct {
	_          structs.HostLayout
	cbSize     uint32
	bIsOffload int32
	eCategory  int32
	options    uint32
}

func winMicDenied() bool {
	machine := winRegString(syscall.HKEY_LOCAL_MACHINE, winConsentStoreMic, "Value")
	user := winRegString(syscall.HKEY_CURRENT_USER, winConsentStoreMic, "Value")
	pkg := winPackageFamilyName()
	if pkg == "" {
		pkg = "NonPackaged"
	}
	app := winRegString(syscall.HKEY_CURRENT_USER, winConsentStoreMic+`\`+pkg, "Value")
	for _, v := range []string{machine, user, app} {
		if strings.EqualFold(v, "Deny") {
			return true
		}
	}
	return false
}

func winPackageFamilyName() string {
	if winGetCurrentPkgFamilyName.Find() != nil {
		return ""
	}
	var n uint32
	winGetCurrentPkgFamilyName.Call(uintptr(unsafe.Pointer(&n)), 0)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n)
	if r, _, _ := winGetCurrentPkgFamilyName.Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&buf[0]))); r != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func winRegString(root syscall.Handle, path, name string) string {
	sub, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	var key syscall.Handle
	if err := syscall.RegOpenKeyEx(root, sub, 0, syscall.KEY_READ, &key); err != nil {
		return ""
	}
	defer syscall.RegCloseKey(key)
	valName, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return ""
	}
	var typ, n uint32
	if err := syscall.RegQueryValueEx(key, valName, nil, &typ, nil, &n); err != nil || n == 0 || (typ != syscall.REG_SZ && typ != syscall.REG_EXPAND_SZ) {
		return ""
	}
	buf := make([]uint16, n/2+1)
	if err := syscall.RegQueryValueEx(key, valName, nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &n); err != nil {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func winUTF16ToString(ptr *uint16) string {
	if ptr == nil {
		return ""
	}
	var n int
	for *(*uint16)(unsafe.Add(unsafe.Pointer(ptr), uintptr(n)*2)) != 0 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(ptr, n))
}

func platformSupported() bool {
	return winOle32.Load() == nil
}

type winCmdKind uint8

const (
	winCmdStart winCmdKind = iota + 1
	winCmdPause
	winCmdClose
)

type winCmd struct {
	kind  winCmdKind
	reply chan error
}

type winVoiceSession struct {
	cfg           Config
	fmtMu         sync.RWMutex
	fmt           Format
	onInterrupt   func(error)
	onRouteChange func(driver.AudioRouteChange)

	wakeEvent    uintptr
	captureEvent uintptr
	renderEvent  uintptr

	cmdMu  sync.Mutex
	cmdCh  chan winCmd
	done   chan struct{}
	closed atomic.Bool
	active atomic.Bool
	muted  atomic.Bool

	routeSwitched atomic.Bool
	stats         voiceStats
	chunker       *frameChunker
	silenceBuf    []float32

	// Worker-owned COM state.
	enum            *winCOMObj
	notifier        *winVoiceNotifier
	capClient       *winCOMObj
	capStream       *winCOMObj
	renClient       *winCOMObj
	renStream       *winCOMObj
	renBufferFrames uint32
	needsReopen     bool
}

func platformOpen(cfg Config, onInterrupt func(error), onRouteChange func(driver.AudioRouteChange)) (voiceBackend, error) {
	if err := winOle32.Load(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if winMicDenied() {
		return nil, ErrDenied
	}

	wakeEv, _, _ := winCreateEventW.Call(0, 0, 0, 0)
	capEv, _, _ := winCreateEventW.Call(0, 0, 0, 0)
	renEv, _, _ := winCreateEventW.Call(0, 0, 0, 0)
	if wakeEv == 0 || capEv == 0 || renEv == 0 {
		for _, h := range []uintptr{wakeEv, capEv, renEv} {
			if h != 0 {
				winCloseHandle.Call(h)
			}
		}
		return nil, fmt.Errorf("%w: CreateEventW failed", ErrUnavailable)
	}

	frameSize := frameSizeFor(cfg.SampleRate, cfg.FrameDuration)
	s := &winVoiceSession{
		cfg:           cfg,
		onInterrupt:   onInterrupt,
		onRouteChange: onRouteChange,
		wakeEvent:     wakeEv,
		captureEvent:  capEv,
		renderEvent:   renEv,
		cmdCh:         make(chan winCmd, 8),
		done:          make(chan struct{}),
		chunker:       newFrameChunker(frameSize, cfg.Channels),
		silenceBuf:    make([]float32, frameSize*cfg.Channels),
	}

	ready := make(chan error, 1)
	go s.runWorker(ready)
	if err := <-ready; err != nil {
		<-s.done
		return nil, err
	}
	return s, nil
}

func (s *winVoiceSession) runWorker(ready chan<- error) {
	defer close(s.done)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer func() {
		winCloseHandle.Call(s.wakeEvent)
		winCloseHandle.Call(s.captureEvent)
		winCloseHandle.Call(s.renderEvent)
	}()

	hr, _, _ := winCoInitializeEx.Call(0, winCoinitMultithreaded)
	comInit := hr == winSOK || hr == winSFalse
	if !comInit && uint32(hr) != winRPCChangedMode {
		ready <- mapWinError("CoInitializeEx", hr)
		return
	}
	if comInit {
		defer winCoUninitialize.Call()
	}

	var mmcss uintptr
	if winAvSetMmThreadCharsW.Find() == nil {
		if name, err := syscall.UTF16PtrFromString("Pro Audio"); err == nil {
			var taskIdx uint32
			mmcss, _, _ = winAvSetMmThreadCharsW.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&taskIdx)))
			if mmcss != 0 {
				defer winAvRevertMmThreadChars.Call(mmcss)
			}
		}
	}

	var enum *winCOMObj
	hr, _, _ = winCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&winCLSIDMMDeviceEnumerator)),
		0,
		winClsctxAll,
		uintptr(unsafe.Pointer(&winIIDMMDeviceEnumerator)),
		uintptr(unsafe.Pointer(&enum)),
	)
	if winFailed(hr) || enum == nil {
		ready <- mapWinError("CoCreateInstance(MMDeviceEnumerator)", hr)
		return
	}
	s.enum = enum
	defer func() {
		s.closeStreams()
		if s.notifier != nil {
			s.enum.call(winEnumUnregisterNotify, s.notifier.ptr())
			s.notifier.closeAndRelease()
			s.notifier = nil
		}
		s.enum.release()
		s.enum = nil
	}()

	s.notifier = newWinVoiceNotifier(s)
	_ = s.enum.call(winEnumRegisterNotify, s.notifier.ptr())

	if err := s.openStreams(); err != nil {
		ready <- err
		return
	}
	ready <- nil

	handles := [3]uintptr{s.wakeEvent, s.renderEvent, s.captureEvent}
	for {
		var count uintptr = 1
		if s.active.Load() {
			count = 3
		}
		wait, _, _ := winWaitForMultipleObjects.Call(count, uintptr(unsafe.Pointer(&handles[0])), 0, 100)
		if s.handleCommands() {
			return
		}
		if s.routeSwitched.Swap(false) {
			if s.active.Load() {
				s.handleInterrupt(ErrInterrupted)
			}
			continue
		}
		if !s.active.Load() {
			continue
		}
		switch wait {
		case winWaitObject0 + 1:
			if err := s.pumpRender(); err != nil {
				s.handleInterrupt(err)
			}
		case winWaitObject0 + 2:
			if err := s.pumpCapture(); err != nil {
				s.handleInterrupt(err)
			}
		default:
			// Also drain on timeout/wake so neither direction stalls.
			if err := s.pumpRender(); err != nil {
				s.handleInterrupt(err)
				continue
			}
			if err := s.pumpCapture(); err != nil {
				s.handleInterrupt(err)
			}
		}
	}
}

func (s *winVoiceSession) openEndpoint(flow uint32, deviceID string) (*winCOMObj, string, error) {
	var dev *winCOMObj
	var hr uintptr
	if deviceID != "" {
		utf16, err := syscall.UTF16PtrFromString(deviceID)
		if err != nil {
			return nil, "", ErrNoDevice
		}
		hr = s.enum.call(winEnumGetDevice, uintptr(unsafe.Pointer(utf16)), uintptr(unsafe.Pointer(&dev)))
		if winFailed(hr) || dev == nil {
			return nil, "", ErrNoDevice
		}
	} else {
		hr = s.enum.call(winEnumGetDefaultEndpoint, uintptr(flow), winRoleCommunications, uintptr(unsafe.Pointer(&dev)))
		if winFailed(hr) || dev == nil {
			hr = s.enum.call(winEnumGetDefaultEndpoint, uintptr(flow), winRoleConsole, uintptr(unsafe.Pointer(&dev)))
		}
		if winFailed(hr) || dev == nil {
			return nil, "", mapWinError("GetDefaultAudioEndpoint", hr)
		}
	}
	var actualID string
	var idPtr *uint16
	if hr := dev.call(winDevGetID, uintptr(unsafe.Pointer(&idPtr))); !winFailed(hr) && idPtr != nil {
		actualID = winUTF16ToString(idPtr)
		winCoTaskMemFree.Call(uintptr(unsafe.Pointer(idPtr)))
	}
	return dev, actualID, nil
}

func (s *winVoiceSession) activateClient(dev *winCOMObj) (*winCOMObj, bool, error) {
	var client *winCOMObj
	hr := dev.call(winDevActivate, uintptr(unsafe.Pointer(&winIIDAudioClient2)), winClsctxAll, 0, uintptr(unsafe.Pointer(&client)))
	if !winFailed(hr) && client != nil {
		props := winAudioClientProps{
			cbSize:    uint32(unsafe.Sizeof(winAudioClientProps{})),
			eCategory: winAudioCategoryCommunications,
		}
		_ = client.call(winAC2SetClientProperties, uintptr(unsafe.Pointer(&props)))
		return client, true, nil
	}
	hr = dev.call(winDevActivate, uintptr(unsafe.Pointer(&winIIDAudioClient)), winClsctxAll, 0, uintptr(unsafe.Pointer(&client)))
	if winFailed(hr) || client == nil {
		return nil, false, mapWinError("IMMDevice::Activate(IAudioClient)", hr)
	}
	return client, false, nil
}

func (s *winVoiceSession) openStreams() error {
	s.closeStreams()

	capDev, _, err := s.openEndpoint(winFlowCapture, s.cfg.InputDevice)
	if err != nil {
		return err
	}
	defer capDev.release()

	renDev, renID, err := s.openEndpoint(winFlowRender, s.cfg.OutputDevice)
	if err != nil {
		return err
	}
	defer renDev.release()

	capClient, _, err := s.activateClient(capDev)
	if err != nil {
		return err
	}
	renClient, _, err := s.activateClient(renDev)
	if err != nil {
		capClient.release()
		return err
	}

	blockAlign := uint16(s.cfg.Channels * 4)
	wfx := winWaveFormatEx{
		formatTag:      winWaveFormatIEEEFloat,
		channels:       uint16(s.cfg.Channels),
		samplesPerSec:  uint32(s.cfg.SampleRate),
		avgBytesPerSec: uint32(s.cfg.SampleRate) * uint32(blockAlign),
		blockAlign:     blockAlign,
		bitsPerSample:  32,
	}
	bufHns := max(int64(s.cfg.FrameDuration/100)*2, 400_000) // at least 40 ms shared buffer

	if hr := winCallACInitialize(capClient, winShareModeShared, winStreamFlagsDuplex, bufHns, 0, &wfx); winFailed(hr) {
		capClient.release()
		renClient.release()
		return mapWinError("capture IAudioClient::Initialize", hr)
	}
	if hr := winCallACInitialize(renClient, winShareModeShared, winStreamFlagsDuplex, bufHns, 0, &wfx); winFailed(hr) {
		capClient.release()
		renClient.release()
		return mapWinError("render IAudioClient::Initialize", hr)
	}

	if hr := capClient.call(winACSetEventHandle, s.captureEvent); winFailed(hr) {
		capClient.release()
		renClient.release()
		return mapWinError("capture SetEventHandle", hr)
	}
	if hr := renClient.call(winACSetEventHandle, s.renderEvent); winFailed(hr) {
		capClient.release()
		renClient.release()
		return mapWinError("render SetEventHandle", hr)
	}

	var capStream, renStream *winCOMObj
	if hr := capClient.call(winACGetService, uintptr(unsafe.Pointer(&winIIDAudioCaptureClient)), uintptr(unsafe.Pointer(&capStream))); winFailed(hr) || capStream == nil {
		capClient.release()
		renClient.release()
		return mapWinError("GetService(IAudioCaptureClient)", hr)
	}
	if hr := renClient.call(winACGetService, uintptr(unsafe.Pointer(&winIIDAudioRenderClient)), uintptr(unsafe.Pointer(&renStream))); winFailed(hr) || renStream == nil {
		capStream.release()
		capClient.release()
		renClient.release()
		return mapWinError("GetService(IAudioRenderClient)", hr)
	}

	var renBufFrames uint32
	_ = renClient.call(winACGetBufferSize, uintptr(unsafe.Pointer(&renBufFrames)))
	var streamLatHns int64
	_ = renClient.call(winACGetStreamLatency, uintptr(unsafe.Pointer(&streamLatHns)))

	// Attempt OS AEC via IAcousticEchoCancellationControl (Windows 11 22H2+ Communications APO).
	// If unavailable, fall back cleanly to synchronized raw duplex and report Processing{}.
	aecActive := false
	req := s.cfg.requestedProcessing()
	if req.EchoCancellation {
		var aecCtrl *winCOMObj
		hr := capClient.call(winACGetService, uintptr(unsafe.Pointer(&winIIDAcousticEchoCancelControl)), uintptr(unsafe.Pointer(&aecCtrl)))
		if !winFailed(hr) && aecCtrl != nil {
			var endpointPtr uintptr
			var utf16 []uint16
			if renID != "" {
				if p, err := syscall.UTF16FromString(renID); err == nil {
					utf16 = p
					endpointPtr = uintptr(unsafe.Pointer(&utf16[0]))
				}
			}
			if hr := aecCtrl.call(winAECSetRenderEndpoint, endpointPtr); !winFailed(hr) {
				aecActive = true
			}
			runtime.KeepAlive(utf16)
			aecCtrl.release()
		}
	}

	s.capClient = capClient
	s.capStream = capStream
	s.renClient = renClient
	s.renStream = renStream
	s.renBufferFrames = renBufFrames
	s.needsReopen = false

	frameSize := frameSizeFor(s.cfg.SampleRate, s.cfg.FrameDuration)
	backendName := "wasapi-raw"
	if aecActive {
		backendName = "wasapi-aec"
	}
	s.fmtMu.Lock()
	s.fmt = Format{
		SampleRate: s.cfg.SampleRate,
		Channels:   s.cfg.Channels,
		FrameSize:  frameSize,
		Processing: Processing{
			EchoCancellation: aecActive,
		},
		Backend: backendName,
	}
	s.fmtMu.Unlock()
	lat := time.Duration(streamLatHns) * 100 * time.Nanosecond
	if renBufFrames > 0 && s.cfg.SampleRate > 0 {
		lat += time.Duration(renBufFrames) * time.Second / time.Duration(s.cfg.SampleRate)
	}
	s.stats.latencyNanos.Store(int64(lat))
	return nil
}

func (s *winVoiceSession) closeStreams() {
	if s.capClient != nil {
		s.capClient.call(winACStop)
	}
	if s.renClient != nil {
		s.renClient.call(winACStop)
	}
	if s.capStream != nil {
		s.capStream.release()
		s.capStream = nil
	}
	if s.renStream != nil {
		s.renStream.release()
		s.renStream = nil
	}
	if s.capClient != nil {
		s.capClient.release()
		s.capClient = nil
	}
	if s.renClient != nil {
		s.renClient.release()
		s.renClient = nil
	}
}

func (s *winVoiceSession) handleCommands() (exit bool) {
	for {
		select {
		case cmd := <-s.cmdCh:
			switch cmd.kind {
			case winCmdStart:
				cmd.reply <- s.startWorker()
			case winCmdPause:
				s.pauseWorker()
				cmd.reply <- nil
			case winCmdClose:
				s.pauseWorker()
				cmd.reply <- nil
				return true
			}
		default:
			return false
		}
	}
}

func (s *winVoiceSession) startWorker() error {
	if s.active.Load() {
		return nil
	}
	if s.needsReopen || s.capClient == nil || s.renClient == nil {
		if err := s.openStreams(); err != nil {
			return err
		}
	}
	s.chunker.reset()
	winResetEvent.Call(s.captureEvent)
	winResetEvent.Call(s.renderEvent)
	// Prime the render buffer before starting so playback begins smoothly without an immediate underrun.
	if err := s.pumpRender(); err != nil {
		return err
	}
	if hr := s.renClient.call(winACStart); winFailed(hr) {
		return mapWinError("render IAudioClient::Start", hr)
	}
	if hr := s.capClient.call(winACStart); winFailed(hr) {
		s.renClient.call(winACStop)
		s.renClient.call(winACReset)
		return mapWinError("capture IAudioClient::Start", hr)
	}
	s.active.Store(true)
	return nil
}

func (s *winVoiceSession) pauseWorker() {
	if !s.active.Swap(false) {
		return
	}
	if s.capClient != nil {
		s.capClient.call(winACStop)
		s.capClient.call(winACReset)
	}
	if s.renClient != nil {
		s.renClient.call(winACStop)
		s.renClient.call(winACReset)
	}
	s.chunker.reset()
}

func (s *winVoiceSession) handleInterrupt(err error) {
	wasActive := s.active.Load()
	s.pauseWorker()
	s.closeStreams()
	s.needsReopen = true
	if wasActive && s.onInterrupt != nil {
		go s.onInterrupt(err)
	}
}

func (s *winVoiceSession) pumpRender() error {
	if s.renClient == nil || s.renStream == nil || s.renBufferFrames == 0 {
		return nil
	}
	var padding uint32
	if hr := s.renClient.call(winACGetCurrentPadding, uintptr(unsafe.Pointer(&padding))); winFailed(hr) {
		if winIsDeviceLost(hr) {
			return ErrInterrupted
		}
		return mapWinError("render GetCurrentPadding", hr)
	}
	if padding >= s.renBufferFrames {
		return nil
	}
	avail := s.renBufferFrames - padding
	var dataPtr *float32
	if hr := s.renStream.call(winARCGetBuffer, uintptr(avail), uintptr(unsafe.Pointer(&dataPtr))); winFailed(hr) {
		if winIsDeviceLost(hr) {
			return ErrInterrupted
		}
		return mapWinError("IAudioRenderClient::GetBuffer", hr)
	}
	if dataPtr == nil {
		s.renStream.call(winARCReleaseBuffer, 0, 0)
		return nil
	}
	buf := unsafe.Slice(dataPtr, int(avail)*s.cfg.Channels)
	renderInto(s.cfg.OnRender, buf, int(avail), s.cfg.Channels, &s.stats)
	if hr := s.renStream.call(winARCReleaseBuffer, uintptr(avail), 0); winFailed(hr) {
		if winIsDeviceLost(hr) {
			return ErrInterrupted
		}
		return mapWinError("IAudioRenderClient::ReleaseBuffer", hr)
	}
	return nil
}

func (s *winVoiceSession) pumpCapture() error {
	if s.capStream == nil {
		return nil
	}
	ch := s.cfg.Channels
	for {
		var pktFrames uint32
		if hr := s.capStream.call(winACCGetNextPacketSize, uintptr(unsafe.Pointer(&pktFrames))); winFailed(hr) {
			if winIsDeviceLost(hr) {
				return ErrInterrupted
			}
			return mapWinError("GetNextPacketSize", hr)
		}
		if pktFrames == 0 {
			return nil
		}
		var dataPtr *float32
		var numFrames uint32
		var flags uint32
		if hr := s.capStream.call(winACCGetBuffer, uintptr(unsafe.Pointer(&dataPtr)), uintptr(unsafe.Pointer(&numFrames)), uintptr(unsafe.Pointer(&flags)), 0, 0); winFailed(hr) {
			if winIsDeviceLost(hr) {
				return ErrInterrupted
			}
			return mapWinError("IAudioCaptureClient::GetBuffer", hr)
		}
		if numFrames > 0 {
			samples := int(numFrames) * ch
			userMuted := s.muted.Load()
			packetSilent := userMuted || (flags&winBufferFlagSilent != 0) || dataPtr == nil
			var src []float32
			if packetSilent {
				if len(s.silenceBuf) < samples {
					s.silenceBuf = make([]float32, samples)
				}
				src = s.silenceBuf[:samples]
			} else {
				src = unsafe.Slice(dataPtr, samples)
			}
			s.chunker.push(src, func(block []float32) {
				deliverCapture(s.cfg.OnCapture, block, len(block)/ch, ch, userMuted, &s.stats)
			})
		}
		if hr := s.capStream.call(winACCReleaseBuffer, uintptr(numFrames)); winFailed(hr) {
			if winIsDeviceLost(hr) {
				return ErrInterrupted
			}
			return mapWinError("IAudioCaptureClient::ReleaseBuffer", hr)
		}
	}
}

func (s *winVoiceSession) sendCmd(kind winCmdKind) error {
	s.cmdMu.Lock()
	defer s.cmdMu.Unlock()
	if s.closed.Load() {
		return ErrClosed
	}
	reply := make(chan error, 1)
	select {
	case s.cmdCh <- winCmd{kind: kind, reply: reply}:
		winSetEvent.Call(s.wakeEvent)
	case <-s.done:
		return ErrClosed
	}
	select {
	case err := <-reply:
		return err
	case <-s.done:
		return ErrClosed
	}
}

func (s *winVoiceSession) Start() error { return s.sendCmd(winCmdStart) }
func (s *winVoiceSession) Pause()       { _ = s.sendCmd(winCmdPause) }

func (s *winVoiceSession) Close() {
	s.cmdMu.Lock()
	if s.closed.Swap(true) {
		s.cmdMu.Unlock()
		return
	}
	reply := make(chan error, 1)
	select {
	case s.cmdCh <- winCmd{kind: winCmdClose, reply: reply}:
		winSetEvent.Call(s.wakeEvent)
		select {
		case <-reply:
		case <-s.done:
		}
	case <-s.done:
	}
	s.cmdMu.Unlock()
	<-s.done
}

func (s *winVoiceSession) Format() Format {
	s.fmtMu.RLock()
	defer s.fmtMu.RUnlock()
	return s.fmt
}
func (s *winVoiceSession) SetMuted(muted bool)              { s.muted.Store(muted) }
func (s *winVoiceSession) Muted() bool                      { return s.muted.Load() }
func (s *winVoiceSession) SetOutputRoute(OutputRoute) error { return ErrRouteUnsupported }
func (s *winVoiceSession) Stats() Stats                     { return s.stats.snapshot() }

// winVoiceNotifier implements IMMNotificationClient for route changes and device removal.
type winVoiceNotifier struct {
	vtbl   *[8]uintptr
	refs   atomic.Int32
	closed atomic.Bool
	owner  *winVoiceSession
}

var (
	winNotifyVtblOnce sync.Once
	winNotifyVtbl     [8]uintptr
	winNotifiersMu    sync.Mutex
	winNotifiers      = map[*winVoiceNotifier]struct{}{}
)

func initWinNotifyVtbl() {
	winNotifyVtblOnce.Do(func() {
		winNotifyVtbl = [8]uintptr{
			syscall.NewCallback(winNotifyQI),
			syscall.NewCallback(winNotifyAddRef),
			syscall.NewCallback(winNotifyRelease),
			syscall.NewCallback(winNotifyStateChanged),
			syscall.NewCallback(winNotifyDeviceAdded),
			syscall.NewCallback(winNotifyDeviceRemoved),
			syscall.NewCallback(winNotifyDefaultChanged),
			winNotifyPropertyChangedSlot(),
		}
	})
}

func newWinVoiceNotifier(owner *winVoiceSession) *winVoiceNotifier {
	initWinNotifyVtbl()
	n := &winVoiceNotifier{vtbl: &winNotifyVtbl, owner: owner}
	n.refs.Store(1)
	winNotifiersMu.Lock()
	winNotifiers[n] = struct{}{}
	winNotifiersMu.Unlock()
	return n
}

func (n *winVoiceNotifier) ptr() uintptr { return uintptr(unsafe.Pointer(n)) }

func (n *winVoiceNotifier) closeAndRelease() {
	n.closed.Store(true)
	winNotifyRelease(n)
}

func winNotifyQI(n *winVoiceNotifier, iid *winGUID, out *unsafe.Pointer) uintptr {
	if iid == nil || out == nil {
		return winENoInterface
	}
	if *iid == winIIDUnknown || *iid == winIIDMMNotificationClient {
		*out = unsafe.Pointer(n)
		winNotifyAddRef(n)
		return winSOK
	}
	*out = nil
	return winENoInterface
}

func winNotifyAddRef(n *winVoiceNotifier) uintptr {
	return uintptr(n.refs.Add(1))
}

func winNotifyRelease(n *winVoiceNotifier) uintptr {
	r := n.refs.Add(-1)
	if r <= 0 {
		winNotifiersMu.Lock()
		delete(winNotifiers, n)
		winNotifiersMu.Unlock()
		return 0
	}
	return uintptr(r)
}

func winNotifyStateChanged(n *winVoiceNotifier, _ *uint16, state uint32) uintptr {
	if !n.closed.Load() && n.owner != nil {
		if state != winDeviceStateActive {
			if n.owner.onRouteChange != nil {
				go n.owner.onRouteChange(driver.AudioRouteDeviceUnavailable)
			}
		} else if n.owner.onRouteChange != nil {
			go n.owner.onRouteChange(driver.AudioRouteNewDevice)
		}
	}
	return winSOK
}

func winNotifyDeviceAdded(n *winVoiceNotifier, _ *uint16) uintptr {
	if !n.closed.Load() && n.owner != nil && n.owner.onRouteChange != nil {
		go n.owner.onRouteChange(driver.AudioRouteNewDevice)
	}
	return winSOK
}

func winNotifyDeviceRemoved(n *winVoiceNotifier, _ *uint16) uintptr {
	if !n.closed.Load() && n.owner != nil && n.owner.onRouteChange != nil {
		go n.owner.onRouteChange(driver.AudioRouteDeviceUnavailable)
	}
	return winSOK
}

func winNotifyDefaultChanged(n *winVoiceNotifier, flow, role uint32, _ *uint16) uintptr {
	if n.closed.Load() || n.owner == nil {
		return winSOK
	}
	if (flow == winFlowRender || flow == winFlowCapture) && (role == winRoleCommunications || role == winRoleConsole) {
		if n.owner.onRouteChange != nil {
			go n.owner.onRouteChange(driver.AudioRouteNewDevice)
		}
		if (flow == winFlowRender && n.owner.cfg.OutputDevice == "") || (flow == winFlowCapture && n.owner.cfg.InputDevice == "") {
			n.owner.routeSwitched.Store(true)
			winSetEvent.Call(n.owner.wakeEvent)
		}
	}
	return winSOK
}

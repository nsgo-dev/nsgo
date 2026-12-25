//go:build windows && (amd64 || arm64) && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"encoding/binary"
	"math"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var (
	winMmdevapi = syscall.NewLazyDLL("mmdevapi.dll")

	procActivateAudioInterfaceAsync = winMmdevapi.NewProc("ActivateAudioInterfaceAsync")
	procCoCreateInstance            = winOle32.NewProc("CoCreateInstance")
	procCoTaskMemFree               = winOle32.NewProc("CoTaskMemFree")
	procGetCurrentProcessId         = winKernel32.NewProc("GetCurrentProcessId")
	procCreateEventW                = winKernel32.NewProc("CreateEventW")
	procSetEvent                    = winKernel32.NewProc("SetEvent")
	procWaitForMultipleObjects      = winKernel32.NewProc("WaitForMultipleObjects")

	clsidMMDeviceEnumerator      = parseWinGUID("BCDE0395-E52F-467C-8E3D-C4579291692E")
	iidIMMDeviceEnumerator       = parseWinGUID("A95664D2-9614-4F35-A746-DE8DB63617E6")
	iidIAudioClient              = parseWinGUID("1CB9AD4C-DBFA-4C32-B178-C2F568A703B2")
	iidIAudioCaptureClient       = parseWinGUID("C8ADBD64-E71E-48A0-A4DE-185C395CD317")
	iidActivateAudioCompletion   = parseWinGUID("41D949AB-9862-444A-80F6-C261334DA5EB")
	ksdataformatSubTypeIEEEFloat = parseWinGUID("00000003-0000-0010-8000-00AA00389B71")
	ksdataformatSubTypePCM       = parseWinGUID("00000001-0000-0010-8000-00AA00389B71")
)

const (
	winClsctxAll = 23
	winERender   = 0
	winEConsole  = 0

	mmEnumGetDefaultAudioEndpoint = 4
	mmDeviceActivate              = 3

	acInitialize     = 3
	acGetMixFormat   = 8
	acStart          = 10
	acStop           = 11
	acSetEventHandle = 13
	acGetService     = 14

	ccGetBuffer         = 3
	ccReleaseBuffer     = 4
	ccGetNextPacketSize = 5

	activateOpGetResult = 3

	audclntShareModeShared           = 0
	audclntStreamFlagsLoopback       = 0x00020000
	audclntStreamFlagsEventCallback  = 0x00040000
	audclntStreamFlagsAutoConvertPCM = 0x80000000
	audclntStreamFlagsSRCDefault     = 0x08000000
	audclntBufferFlagsSilent         = 0x2

	audioActivationTypeProcessLoopback       = 1
	processLoopbackExcludeTargetTree         = 1
	winVTBlob                                = 65
	winWaitObject0                           = 0
	winWaveFormatPCM                         = 1
	winWaveFormatIEEEFloat                   = 3
	winWaveFormatExtensible                  = 0xFFFE
	winAudioSampleRate                       = 48000
	winAudioChannels                         = 2
	winAudioBufferHns                  int64 = 1_000_000 // 100 ms in 100 ns units
)

type winWaveFormatEx struct {
	formatTag      uint16
	channels       uint16
	samplesPerSec  uint32
	avgBytesPerSec uint32
	blockAlign     uint16
	bitsPerSample  uint16
	cbSize         uint16
}

type winAudioClientActivationParams struct {
	activationType uint32
	targetPID      uint32
	loopbackMode   uint32
}

type winPropVariantBlob struct {
	vt        uint16
	reserved1 uint16
	reserved2 uint16
	reserved3 uint16
	cbSize    uint32
	pad       uint32
	pBlobData uintptr
}

func platformAudioSupported() bool {
	return winWGCSupported()
}

func startWinSystemAudio(excludeSelf bool, onAudio func(AudioFrame), stopCh <-chan struct{}) <-chan struct{} {
	done := make(chan struct{})
	if onAudio == nil {
		close(done)
		return done
	}
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if !ensureWinMTA() {
			return
		}
		started := false
		if excludeSelf {
			if c := openWinProcessLoopbackClient(stopCh); c != nil {
				wf := winWaveFormatEx{
					formatTag:      winWaveFormatIEEEFloat,
					channels:       winAudioChannels,
					samplesPerSec:  winAudioSampleRate,
					avgBytesPerSec: winAudioSampleRate * winAudioChannels * 4,
					blockAlign:     winAudioChannels * 4,
					bitsPerSample:  32,
				}
				flags := uintptr(audclntStreamFlagsLoopback | audclntStreamFlagsEventCallback | audclntStreamFlagsAutoConvertPCM | audclntStreamFlagsSRCDefault)
				started = runWinWASAPILoop(c, &wf, flags, onAudio, stopCh)
				c.release()
			}
		}
		if !started {
			select {
			case <-stopCh:
				return
			default:
			}
			c, fmtPtr := openWinDefaultLoopbackClient()
			if c == nil || fmtPtr == nil {
				return
			}
			defer c.release()
			defer procCoTaskMemFree.Call(uintptr(fmtPtr))
			runWinWASAPILoop(c, (*winWaveFormatEx)(fmtPtr), audclntStreamFlagsLoopback|audclntStreamFlagsEventCallback, onAudio, stopCh)
		}
	}()
	return done
}

func openWinProcessLoopbackClient(stopCh <-chan struct{}) *winCOM {
	if err := procActivateAudioInterfaceAsync.Find(); err != nil {
		return nil
	}
	pid, _, _ := procGetCurrentProcessId.Call()
	params := winAudioClientActivationParams{
		activationType: audioActivationTypeProcessLoopback,
		targetPID:      uint32(pid),
		loopbackMode:   processLoopbackExcludeTargetTree,
	}
	prop := winPropVariantBlob{
		vt:        winVTBlob,
		cbSize:    uint32(unsafe.Sizeof(params)),
		pBlobData: uintptr(unsafe.Pointer(&params)),
	}
	activatedCh := make(chan struct{}, 1)
	handler := newWinEventHandler(&iidActivateAudioCompletion, func() {
		select {
		case activatedCh <- struct{}{}:
		default:
		}
	})
	defer handler.release()

	devPath, err := syscall.UTF16PtrFromString("VAD\\Process_Loopback")
	if err != nil {
		return nil
	}
	defer func() {
		runtime.KeepAlive(devPath)
		runtime.KeepAlive(&params)
		runtime.KeepAlive(&prop)
	}()
	var op *winCOM
	hr, _, _ := procActivateAudioInterfaceAsync.Call(
		uintptr(unsafe.Pointer(devPath)),
		uintptr(unsafe.Pointer(&iidIAudioClient)),
		uintptr(unsafe.Pointer(&prop)),
		handler.ptr(),
		uintptr(unsafe.Pointer(&op)),
	)
	if winFailed(hr) || op == nil {
		return nil
	}
	defer op.release()

	select {
	case <-activatedCh:
	case <-stopCh:
		return nil
	case <-time.After(3 * time.Second):
		return nil
	}

	var resultHR int32
	var unk *winCOM
	if hr := op.call(activateOpGetResult, uintptr(unsafe.Pointer(&resultHR)), uintptr(unsafe.Pointer(&unk))); winFailed(hr) || winFailed(uintptr(resultHR)) || unk == nil {
		return nil
	}
	defer unk.release()
	return unk.query(&iidIAudioClient)
}

func openWinDefaultLoopbackClient() (*winCOM, unsafe.Pointer) {
	var enumerator *winCOM
	if hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)),
		0,
		winClsctxAll,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)),
		uintptr(unsafe.Pointer(&enumerator)),
	); winFailed(hr) || enumerator == nil {
		return nil, nil
	}
	defer enumerator.release()

	var device *winCOM
	if hr := enumerator.call(mmEnumGetDefaultAudioEndpoint, winERender, winEConsole, uintptr(unsafe.Pointer(&device))); winFailed(hr) || device == nil {
		return nil, nil
	}
	defer device.release()

	var client *winCOM
	if hr := device.call(mmDeviceActivate, uintptr(unsafe.Pointer(&iidIAudioClient)), winClsctxAll, 0, uintptr(unsafe.Pointer(&client))); winFailed(hr) || client == nil {
		return nil, nil
	}
	var format unsafe.Pointer
	if hr := client.call(acGetMixFormat, uintptr(unsafe.Pointer(&format))); winFailed(hr) || format == nil {
		client.release()
		return nil, nil
	}
	return client, format
}

func decodeWinPCMSamples(raw []byte, total int, isFloat bool) []float32 {
	out := make([]float32, total)
	if isFloat {
		for i := range total {
			out[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
		}
		return out
	}
	for i := range total {
		out[i] = float32(int16(binary.LittleEndian.Uint16(raw[i*2:]))) / 32768
	}
	return out
}

func winAudioWaveFormat(wfx *winWaveFormatEx) (sampleRate, channels int, isFloat, ok bool) {
	if wfx == nil {
		return 0, 0, false, false
	}
	ch := int(wfx.channels)
	rate := int(wfx.samplesPerSec)
	bits := int(wfx.bitsPerSample)
	if ch <= 0 || rate <= 0 || bits <= 0 {
		return 0, 0, false, false
	}
	isFloat = wfx.formatTag == winWaveFormatIEEEFloat && bits == 32
	isInt16 := wfx.formatTag == winWaveFormatPCM && bits == 16
	if wfx.formatTag == winWaveFormatExtensible {
		if wfx.cbSize < 22 {
			return 0, 0, false, false
		}
		sub := *(*winGUID)(unsafe.Add(unsafe.Pointer(wfx), 24))
		isFloat = sub == ksdataformatSubTypeIEEEFloat && bits == 32
		isInt16 = sub == ksdataformatSubTypePCM && bits == 16
	}
	if !isFloat && !isInt16 {
		return 0, 0, false, false
	}
	return rate, ch, isFloat, true
}

func runWinWASAPILoop(client *winCOM, wfx *winWaveFormatEx, streamFlags uintptr, onAudio func(AudioFrame), stopCh <-chan struct{}) bool {
	sampleRate, ch, isFloat, ok := winAudioWaveFormat(wfx)
	if !ok {
		return false
	}

	audioEvent, _, _ := procCreateEventW.Call(0, 0, 0, 0)
	if audioEvent == 0 {
		return false
	}
	defer procCloseHandle.Call(audioEvent)

	stopEvent, _, _ := procCreateEventW.Call(0, 1, 0, 0)
	if stopEvent == 0 {
		return false
	}
	defer procCloseHandle.Call(stopEvent)

	if hr := client.call(acInitialize, audclntShareModeShared, streamFlags, uintptr(winAudioBufferHns), 0, uintptr(unsafe.Pointer(wfx)), 0); winFailed(hr) {
		return false
	}
	if hr := client.call(acSetEventHandle, audioEvent); winFailed(hr) {
		return false
	}
	var capture *winCOM
	if hr := client.call(acGetService, uintptr(unsafe.Pointer(&iidIAudioCaptureClient)), uintptr(unsafe.Pointer(&capture))); winFailed(hr) || capture == nil {
		return false
	}
	defer capture.release()
	if hr := client.call(acStart); winFailed(hr) {
		return false
	}
	defer client.call(acStop)

	watcherDone := make(chan struct{})
	go func() {
		select {
		case <-stopCh:
			procSetEvent.Call(stopEvent)
		case <-watcherDone:
		}
	}()
	defer close(watcherDone)

	var startTime time.Time
	handles := [2]uintptr{stopEvent, audioEvent}
	for {
		r, _, _ := procWaitForMultipleObjects.Call(2, uintptr(unsafe.Pointer(&handles[0])), 0, 100)
		if r == winWaitObject0 {
			return true
		}
		for {
			var packetFrames uint32
			if hr := capture.call(ccGetNextPacketSize, uintptr(unsafe.Pointer(&packetFrames))); winFailed(hr) || packetFrames == 0 {
				break
			}
			var (
				data      *byte
				numFrames uint32
				flags     uint32
				devPos    uint64
				qpcPos    uint64
			)
			if hr := capture.call(ccGetBuffer, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&numFrames)), uintptr(unsafe.Pointer(&flags)), uintptr(unsafe.Pointer(&devPos)), uintptr(unsafe.Pointer(&qpcPos))); winFailed(hr) {
				return true
			}
			if numFrames > 0 {
				total := int(numFrames) * ch
				var out []float32
				if flags&audclntBufferFlagsSilent == 0 && data != nil {
					if isFloat {
						out = decodeWinPCMSamples(unsafe.Slice(data, total*4), total, true)
					} else {
						out = decodeWinPCMSamples(unsafe.Slice(data, total*2), total, false)
					}
				} else {
					out = make([]float32, total)
				}
				now := time.Now()
				var ts time.Duration
				if startTime.IsZero() {
					startTime = now
				} else {
					ts = now.Sub(startTime)
				}
				onAudio(AudioFrame{
					Samples:    out,
					SampleRate: sampleRate,
					Channels:   ch,
					Timestamp:  ts,
				})
			}
			capture.call(ccReleaseBuffer, uintptr(numFrames))
		}
	}
}

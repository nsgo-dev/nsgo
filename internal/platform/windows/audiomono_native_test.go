//go:build windows

package windows

import (
	"runtime"
	"slices"
	"testing"
	"time"
	"unsafe"
)

var (
	mfCreateSample       = mfplat.NewProc("MFCreateSample")
	mfCreateMemoryBuffer = mfplat.NewProc("MFCreateMemoryBuffer")
)

// IMFTransform's methods the tests call, and IMFSample's and IMFMediaBuffer's.
const (
	mftGetOutputStreamInfo    = 7
	mftGetOutputAvailableType = 14
	mftSetInputType           = 15
	mftSetOutputType          = 16
	mftGetInputStatus         = 19
	mftProcessMessage         = 23
	mftProcessInput           = 24
	mftProcessOutput          = 25
	mfSampleAddBuffer         = 42
	mfBufferSetLength         = 6
	mfAttributesSetUINT32     = 21
)

// testAudioType is an uncompressed audio type of channels at 48 kHz, of floats or 16-bit integers.
func testAudioType(t *testing.T, sub guid, bits, channels uint32) *comObject {
	t.Helper()
	var mt *comObject
	if hr, _, _ := mfCreateMediaType.Call(uintptr(unsafe.Pointer(&mt))); failed(hr) || mt == nil {
		t.Fatalf("MFCreateMediaType: %#x", hr)
	}
	mt.call(mfSetGUID, uintptr(unsafe.Pointer(&mfMajorType)), uintptr(unsafe.Pointer(&mfAudioType)))
	mt.call(mfSetGUID, uintptr(unsafe.Pointer(&mfSubtype)), uintptr(unsafe.Pointer(&sub)))
	mt.call(mfAttributesSetUINT32, uintptr(unsafe.Pointer(&mfAudioChannels)), uintptr(channels))
	mt.call(mfAttributesSetUINT32, uintptr(unsafe.Pointer(&mfAudioBits)), uintptr(bits))
	mt.call(mfAttributesSetUINT32, uintptr(unsafe.Pointer(&mfAudioRate)), 48000)
	return mt
}

// testSample is a sample of one buffer holding data.
func testSample[T float32 | int16](t *testing.T, data []T) *comObject {
	t.Helper()
	size := len(data) * int(unsafe.Sizeof(data[0]))
	var sample, buffer *comObject
	if hr, _, _ := mfCreateSample.Call(uintptr(unsafe.Pointer(&sample))); failed(hr) || sample == nil {
		t.Fatalf("MFCreateSample: %#x", hr)
	}
	if hr, _, _ := mfCreateMemoryBuffer.Call(uintptr(size), uintptr(unsafe.Pointer(&buffer))); failed(hr) || buffer == nil {
		t.Fatalf("MFCreateMemoryBuffer: %#x", hr)
	}
	defer buffer.release()
	var p *byte
	buffer.call(mfBufferLock, uintptr(unsafe.Pointer(&p)), 0, 0)
	copy(unsafe.Slice((*T)(unsafe.Pointer(p)), len(data)), data)
	buffer.call(mfBufferUnlock)
	buffer.call(mfBufferSetLength, uintptr(size))
	sample.call(mfSampleAddBuffer, buffer.ptr())
	return sample
}

// sampleData reads a sample's samples.
func sampleData[T float32 | int16](t *testing.T, sample *comObject) []T {
	t.Helper()
	var buffer *comObject
	if failed(sample.call(mfSampleBuffer, uintptr(unsafe.Pointer(&buffer)))) || buffer == nil {
		t.Fatal("the sample has no buffer")
	}
	defer buffer.release()
	var p *byte
	var size uint32
	buffer.call(mfBufferLock, uintptr(unsafe.Pointer(&p)), 0, uintptr(unsafe.Pointer(&size)))
	defer buffer.call(mfBufferUnlock)
	var zero T
	return slices.Clone(unsafe.Slice((*T)(unsafe.Pointer(p)), int(size)/int(unsafe.Sizeof(zero))))
}

// throughTransform passes in through mft as Media Foundation would and returns what comes out.
func throughTransform[T float32 | int16](t *testing.T, mft *comObject, in []T) []T {
	t.Helper()
	sample := testSample(t, in)
	defer sample.release()
	if hr := mft.call(mftProcessInput, 0, sample.ptr(), 0); failed(hr) {
		t.Fatalf("ProcessInput: %#x", hr)
	}
	if hr := mft.call(mftProcessInput, 0, sample.ptr(), 0); hr != mfNotAccepting {
		t.Fatalf("a second ProcessInput before an output = %#x, want MF_E_NOTACCEPTING", hr)
	}
	out := []mftOutputBuffer{{}}
	var status uint32
	if hr := mft.call(mftProcessOutput, 0, 1, uintptr(unsafe.Pointer(&out[0])), uintptr(unsafe.Pointer(&status))); failed(hr) || out[0].sample == nil {
		t.Fatalf("ProcessOutput: %#x", hr)
	}
	defer out[0].sample.release()
	if out[0].sample != sample {
		t.Fatal("the transform did not hand on the sample it took")
	}
	if hr := mft.call(mftProcessOutput, 0, 1, uintptr(unsafe.Pointer(&out[0])), uintptr(unsafe.Pointer(&status))); hr != mfTransformNeedMoreInput {
		t.Fatalf("ProcessOutput with no input = %#x, want MF_E_TRANSFORM_NEED_MORE_INPUT", hr)
	}
	return sampleData[T](t, sample)
}

// setTypes negotiates mt on both of mft's streams, as a topology does: the input, then the output it offers.
func setTypes(t *testing.T, mft, mt *comObject) {
	t.Helper()
	if hr := mft.call(mftSetInputType, 0, mt.ptr(), 0); failed(hr) {
		t.Fatalf("SetInputType: %#x", hr)
	}
	var offered *comObject
	if hr := mft.call(mftGetOutputAvailableType, 0, 0, uintptr(unsafe.Pointer(&offered))); failed(hr) || offered == nil {
		t.Fatalf("GetOutputAvailableType: %#x", hr)
	}
	defer offered.release()
	if hr := mft.call(mftSetOutputType, 0, offered.ptr(), 0); failed(hr) {
		t.Fatalf("SetOutputType: %#x", hr)
	}
}

func TestWindowsMonoTransformMixesPlayersDown(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := initCOM(); err != nil {
		t.Fatal(err)
	}
	if err := mfStarted(); err != nil {
		t.Skip(err)
	}
	tr := newMonoTransform(true)
	mft := (*comObject)(unsafe.Pointer(tr))
	if got := mft.query(&iidMFTransform); got == nil {
		t.Fatal("the transform is no IMFTransform")
	} else {
		got.release()
	}
	var info mftOutputInfo
	if mft.call(mftGetOutputStreamInfo, 0, uintptr(unsafe.Pointer(&info))); info.flags&mftOutputProvidesSamples == 0 {
		t.Fatalf("output stream flags %#x do not provide samples", info.flags)
	}

	// A compressed or 24-bit type is refused, so the engine plays it without the effect.
	mp3 := testAudioType(t, parseGUID("00000055-0000-0010-8000-00aa00389b71"), 0, 2)
	defer mp3.release()
	if hr := mft.call(mftSetInputType, 0, mp3.ptr(), 0); hr != mfInvalidMediaType {
		t.Fatalf("SetInputType(MP3) = %#x, want MF_E_INVALIDMEDIATYPE", hr)
	}
	pcm24 := testAudioType(t, mfPCMFormat, 24, 2)
	defer pcm24.release()
	if hr := mft.call(mftSetInputType, 0, pcm24.ptr(), mftSetTypeTestOnly); hr != mfInvalidMediaType {
		t.Fatalf("SetInputType(24-bit PCM) = %#x, want MF_E_INVALIDMEDIATYPE", hr)
	}

	stereo := testAudioType(t, mfFloatFormat, 32, 2)
	defer stereo.release()
	setTypes(t, mft, stereo)
	mono := testAudioType(t, mfFloatFormat, 32, 1)
	defer mono.release()
	if hr := mft.call(mftSetOutputType, 0, mono.ptr(), 0); hr != mfInvalidMediaType {
		t.Fatalf("SetOutputType of another channel count = %#x, want MF_E_INVALIDMEDIATYPE", hr)
	}
	var status uint32
	if mft.call(mftGetInputStatus, 0, uintptr(unsafe.Pointer(&status))); status != mftInputAcceptData {
		t.Fatalf("input status %d, want it to accept data", status)
	}

	// Each frame's channels take their average: a left-only voice plays in both ears.
	if got, want := throughTransform(t, mft, []float32{1, 0, 0.5, -0.5, 0.25, 0.75}), []float32{0.5, 0.5, 0, 0, 0.5, 0.5}; !slices.Equal(got, want) {
		t.Fatalf("mono stereo floats = %v, want %v", got, want)
	}
	// Mono off passes the samples through untouched, from the next buffer.
	tr.mono.Store(false)
	if got, want := throughTransform(t, mft, []float32{1, 0, 0.5, -0.5}), []float32{1, 0, 0.5, -0.5}; !slices.Equal(got, want) {
		t.Fatalf("stereo floats = %v, want %v", got, want)
	}

	// A flush drops a sample taken but not handed on.
	tr.mono.Store(true)
	held := testSample(t, []float32{1, 0})
	mft.call(mftProcessInput, 0, held.ptr(), 0)
	mft.call(mftProcessMessage, mftMessageFlush, 0)
	held.release()
	if mft.call(mftGetInputStatus, 0, uintptr(unsafe.Pointer(&status))); status != mftInputAcceptData {
		t.Fatal("the flush kept the sample")
	}

	// 16-bit integers of three channels mix the same way.
	ints := testAudioType(t, mfPCMFormat, 16, 3)
	defer ints.release()
	setTypes(t, mft, ints)
	if got, want := throughTransform(t, mft, []int16{3000, 0, 0, -300, 600, 900}), []int16{1000, 1000, 1000, 400, 400, 400}; !slices.Equal(got, want) {
		t.Fatalf("mono 16-bit samples = %v, want %v", got, want)
	}

	if refs := tr.release(); refs != 0 {
		t.Fatalf("%d references left", refs)
	}
	monoTransformsMu.Lock()
	_, kept := monoTransforms[tr]
	monoTransformsMu.Unlock()
	if kept {
		t.Fatal("the released transform stays registered")
	}
}

// TestWindowsMediaEngineTakesTheMonoTransform inserts the transform into a
// player's Media Engine as the player does and loads a WAV, which on a
// machine with an audio endpoint negotiates PCM through it.
func TestWindowsMediaEngineTakesTheMonoTransform(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := initCOM(); err != nil {
		t.Fatal(err)
	}
	if err := mfStarted(); err != nil {
		t.Skip(err)
	}
	events := make(chan uint32, 64)
	notify := newNotify(&iidMediaEngineNotify, func(event, _, _ uintptr) {
		select {
		case events <- uint32(event):
		default:
		}
	})
	defer notify.release()
	var attributes *comObject
	if hr, _, _ := mfCreateAttributes.Call(uintptr(unsafe.Pointer(&attributes)), 1); failed(hr) {
		t.Fatal(hresultError("attributes", hr))
	}
	defer attributes.release()
	attributes.call(attributesSetUnknown, uintptr(unsafe.Pointer(&mfMediaEngineCallback)), notify.ptr())
	media, err := createMediaEngine(mfMediaAudioOnly, attributes)
	if err != nil {
		t.Skip(err)
	}
	defer func() {
		media.call(meShutdown)
		media.release()
	}()
	p := &winAudioPlayer{a: &windowAudio{mono: true}, media: media}
	p.insertDownmix()
	if p.downmix == nil {
		t.Fatal("the engine refused the mono transform")
	}
	defer p.downmix.release()
	if !p.downmix.mono.Load() {
		t.Fatal("the transform did not start in the surface's mono output")
	}
	p.setMono(false)
	if p.downmix.mono.Load() {
		t.Fatal("setMono(false) left the transform mixing down")
	}
	if err := setAudioSource(media, "file:///nsgo-audio.wav", audioTestWAV(time.Second)); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(10 * time.Second)
	for {
		select {
		case e := <-events:
			switch e {
			case mediaLoadedMetadata, mediaCanPlay:
				p.downmix.mu.Lock()
				negotiated := p.downmix.in != nil && p.downmix.out != nil
				p.downmix.mu.Unlock()
				t.Logf("after loading, the transform negotiated its types: %v", negotiated)
				return
			case mediaError:
				t.Skip("the engine could not load the WAV here, as on a machine with no audio endpoint")
			}
		case <-deadline:
			t.Skip("the engine did not load the WAV in time")
		}
	}
}

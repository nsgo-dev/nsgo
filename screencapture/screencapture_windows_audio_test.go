//go:build windows && (amd64 || arm64) && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"encoding/binary"
	"math"
	"testing"
	"unsafe"
)

func TestWinAudioGUIDsAndLayout(t *testing.T) {
	if want := parseWinGUID("41d949ab-9862-444a-80f6-c261334da5eb"); iidActivateAudioCompletion != want {
		t.Fatalf("iidActivateAudioCompletion = %+v, want %+v", iidActivateAudioCompletion, want)
	}
	if want := parseWinGUID("c8adbd64-e71e-48a0-a4de-185c395cd317"); iidIAudioCaptureClient != want {
		t.Fatalf("iidIAudioCaptureClient = %+v, want %+v", iidIAudioCaptureClient, want)
	}
	if got := unsafe.Sizeof(winAudioClientActivationParams{}); got != 12 {
		t.Fatalf("sizeof(winAudioClientActivationParams) = %d, want 12", got)
	}
	if got := unsafe.Sizeof(winPropVariantBlob{}); got != 24 {
		t.Fatalf("sizeof(winPropVariantBlob) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(winPropVariantBlob{}.pBlobData); got != 16 {
		t.Fatalf("offsetof(winPropVariantBlob.pBlobData) = %d, want 16", got)
	}
}

func TestWinDecodePCMSamples(t *testing.T) {
	want := []float32{0.25, -0.5, 0.75, -1}
	fraw := make([]byte, len(want)*4)
	for i, v := range want {
		binary.LittleEndian.PutUint32(fraw[i*4:], math.Float32bits(v))
	}
	fgot := decodeWinPCMSamples(fraw, len(want), true)
	for i := range want {
		if fgot[i] != want[i] {
			t.Fatalf("float sample[%d] = %v, want %v", i, fgot[i], want[i])
		}
	}

	iraw := make([]byte, 8)
	for i, v := range []int16{16384, -16384, 0, -32768} {
		binary.LittleEndian.PutUint16(iraw[i*2:], uint16(v))
	}
	igot := decodeWinPCMSamples(iraw, 4, false)
	iwant := []float32{0.5, -0.5, 0, -1}
	for i := range iwant {
		if igot[i] != iwant[i] {
			t.Fatalf("int16 sample[%d] = %v, want %v", i, igot[i], iwant[i])
		}
	}
}

func TestWinAudioWaveFormatValidation(t *testing.T) {
	if _, _, _, ok := winAudioWaveFormat(&winWaveFormatEx{
		formatTag:     winWaveFormatExtensible,
		channels:      2,
		samplesPerSec: 48000,
		bitsPerSample: 32,
		cbSize:        0,
	}); ok {
		t.Fatal("accepted truncated WAVEFORMATEXTENSIBLE with cbSize=0")
	}

	var ext [40]byte
	wfx := (*winWaveFormatEx)(unsafe.Pointer(&ext[0]))
	wfx.formatTag = winWaveFormatExtensible
	wfx.channels = 2
	wfx.samplesPerSec = 48000
	wfx.bitsPerSample = 32
	wfx.cbSize = 22
	*(*winGUID)(unsafe.Add(unsafe.Pointer(wfx), 24)) = ksdataformatSubTypeIEEEFloat
	rate, ch, isFloat, ok := winAudioWaveFormat(wfx)
	if !ok || !isFloat || rate != 48000 || ch != 2 {
		t.Fatalf("winAudioWaveFormat(extensible float) = (%d, %d, %t, %t)", rate, ch, isFloat, ok)
	}
}

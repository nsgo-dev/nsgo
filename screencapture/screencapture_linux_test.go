//go:build linux && !android && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"encoding/binary"
	"errors"
	"math"
	"path/filepath"
	"testing"
)

func TestLinuxPortalOptionMapping(t *testing.T) {
	if got := linuxPortalSourceTypes(SourceAny); got != (linuxSourceMonitor | linuxSourceWindow) {
		t.Fatalf("SourceAny = %d, want %d", got, linuxSourceMonitor|linuxSourceWindow)
	}
	if got := linuxPortalSourceTypes(SourceDisplay); got != linuxSourceMonitor {
		t.Fatalf("SourceDisplay = %d, want %d", got, linuxSourceMonitor)
	}
	if got := linuxPortalSourceTypes(SourceWindow); got != linuxSourceWindow {
		t.Fatalf("SourceWindow = %d, want %d", got, linuxSourceWindow)
	}

	if mode, ok := linuxPortalCursorMode(true, linuxCursorHidden|linuxCursorEmbedded); !ok || mode != linuxCursorEmbedded {
		t.Fatalf("cursor true = (%d, %t), want (%d, true)", mode, ok, linuxCursorEmbedded)
	}
	if mode, ok := linuxPortalCursorMode(false, linuxCursorHidden|linuxCursorEmbedded); !ok || mode != linuxCursorHidden {
		t.Fatalf("cursor false = (%d, %t), want (%d, true)", mode, ok, linuxCursorHidden)
	}
	if _, ok := linuxPortalCursorMode(true, linuxCursorHidden); ok {
		t.Fatal("cursor true when only hidden available returned ok=true")
	}
}

func TestLinuxAudioHelpers(t *testing.T) {
	if got := linuxMonitorDeviceName("alsa_output.pci"); got != "alsa_output.pci.monitor" {
		t.Fatalf("monitor = %q", got)
	}
	if got := linuxMonitorDeviceName(""); got != "" {
		t.Fatalf("empty monitor = %q", got)
	}
	raw := make([]byte, 16)
	want := []float32{0.25, -0.5, 0.75, -1.0}
	for i, v := range want {
		binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(v))
	}
	samples, ok := decodeLinuxPCMF32LE(raw, 2)
	if !ok || len(samples) != len(want) {
		t.Fatalf("decode = (%v, %t)", samples, ok)
	}
	for i := range want {
		if samples[i] != want[i] {
			t.Fatalf("sample[%d] = %v, want %v", i, samples[i], want[i])
		}
	}
}

func TestLinuxEnumeratedAPIsReportErrUnsupported(t *testing.T) {
	var gotErr error
	Displays(nil, func(_ []Display, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Displays on Linux err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Windows(nil, func(_ []Window, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Windows on Linux err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Frames(nil, Options{Display: "DP-1"}, func(Frame) {}, func(err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Frames on Linux err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Record(nil, filepath.Join(t.TempDir(), "out.mp4"), Options{Display: "DP-1"}, func(_ Recording, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Record on Linux err = %v, want ErrUnsupported", gotErr)
	}
}

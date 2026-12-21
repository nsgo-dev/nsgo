//go:build windows && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestWinGUIDAndHelpers(t *testing.T) {
	if got := uint64(packWinSizeInt32(winSizeInt32{Width: 1920, Height: 1080})); uint32(got) != 1920 || uint32(got>>32) != 1080 {
		t.Fatalf("packWinSizeInt32(1920,1080) = %#x", got)
	}
	if err := winHRError("test", winEAccessDen); !errors.Is(err, ErrDenied) {
		t.Fatalf("winHRError(E_ACCESSDENIED) = %v, want ErrDenied", err)
	}
	var dev [32]uint16
	copy(dev[:], []uint16{'\\', '\\', '.', '\\', 'D', 'I', 'S', 'P', 'L', 'A', 'Y', '1'})
	if got := winMonitorID(0x1234, dev); got != `\\.\DISPLAY1` {
		t.Fatalf("winMonitorID = %q, want \\\\.\\DISPLAY1", got)
	}
	if got := winMonitorID(0x1234, [32]uint16{}); got != "1234" {
		t.Fatalf("winMonitorID empty fallback = %q, want 1234", got)
	}
	if want := parseWinGUID("51a947f7-79cf-5a3e-a3a5-1289cfa6dfe8"); iidWinFrameArrived != want {
		t.Fatalf("iidWinFrameArrived = %+v, want %+v", iidWinFrameArrived, want)
	}
	if want := parseWinGUID("e9c610c0-a68c-5bd9-8021-8589346eeee2"); iidWinItemClosed != want {
		t.Fatalf("iidWinItemClosed = %+v, want %+v", iidWinItemClosed, want)
	}
}

func TestWinRecordUnsupported(t *testing.T) {
	var gotErr error
	Record(nil, filepath.Join(t.TempDir(), "out.mp4"), Options{Display: `\\.\DISPLAY1`}, func(_ Recording, err error) {
		gotErr = err
	})
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Record on Windows err = %v, want ErrUnsupported", gotErr)
	}
}

func TestWinEnumerateDisplays(t *testing.T) {
	if !ensureWinMTA() {
		t.Fatal("ensureWinMTA() = false")
	}
	displays := enumerateWinDisplays()
	for _, d := range displays {
		if d.display.ID == "" {
			t.Fatalf("display has empty ID: %+v", d.display)
		}
		if d.display.Scale <= 0 {
			t.Fatalf("display %q has non-positive scale %v", d.display.ID, d.display.Scale)
		}
	}
}

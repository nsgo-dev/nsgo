//go:build js && wasm && !nsgominiprogram && !nsgoharmony

package screencapture

import (
	"errors"
	"testing"
)

func TestBuildWebDisplayMediaConstraints(t *testing.T) {
	c := buildWebDisplayMediaConstraints(PickOptions{
		Sources:     SourceDisplay,
		Width:       1280,
		Height:      720,
		FPS:         30,
		Cursor:      true,
		ExcludeSelf: true,
	})
	if c["audio"] != false {
		t.Fatalf("audio = %v, want false", c["audio"])
	}
	if c["selfBrowserSurface"] != "exclude" {
		t.Fatalf("selfBrowserSurface = %v, want exclude", c["selfBrowserSurface"])
	}
	video, ok := c["video"].(map[string]any)
	if !ok {
		t.Fatalf("video constraints = %T", c["video"])
	}
	if video["displaySurface"] != "monitor" {
		t.Fatalf("displaySurface = %v, want monitor", video["displaySurface"])
	}
	if video["cursor"] != "always" {
		t.Fatalf("cursor = %v, want always", video["cursor"])
	}

	cWin := buildWebDisplayMediaConstraints(PickOptions{Sources: SourceWindow, Audio: true})
	if cWin["audio"] != true {
		t.Fatalf("audio = %v, want true", cWin["audio"])
	}
	videoWin := cWin["video"].(map[string]any)
	if videoWin["displaySurface"] != "window" {
		t.Fatalf("window displaySurface = %v, want window", videoWin["displaySurface"])
	}
	if videoWin["cursor"] != "never" {
		t.Fatalf("default cursor = %v, want never", videoWin["cursor"])
	}
}

func TestWebEnumeratedAPIsReportErrUnsupported(t *testing.T) {
	var gotErr error
	Displays(nil, func(_ []Display, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Displays on Web err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Windows(nil, func(_ []Window, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Windows on Web err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Frames(nil, Options{Display: "1"}, func(Frame) {}, func(err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Frames on Web err = %v, want ErrUnsupported", gotErr)
	}
}

//go:build darwin && !ios

package apple

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/videoalpha/clips"
)

func TestMacPictureInPictureRetainsRetiringSourceView(t *testing.T) {
	dir := t.TempDir()
	first, second := filepath.Join(dir, "first.mov"), filepath.Join(dir, "second.mov")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, clips.PiP, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var controllerClass objc.Class
	onMain(func() {
		loadAVKit()
		loadAVFoundation()
		registerPiPDelegate()
		controllerClass = RegisterClass("NsgoTestMacRetiringPiPController", Class("NSObject"), nil, []objc.MethodDef{
			{Cmd: sel("stopPictureInPicture"), Fn: func(objc.ID, objc.SEL) {}},
			{Cmd: sel("setDelegate:"), Fn: func(objc.ID, objc.SEL, objc.ID) {}},
			{Cmd: sel("isPictureInPicturePossible"), Fn: func(objc.ID, objc.SEL) bool { return false }},
		})
	})
	for _, change := range []string{"controls", "source"} {
		t.Run(change, func(t *testing.T) {
			onMain(func() {
				holder := ffi.GetIDOfRect(ffi.GetID(objc.ID(Class("NSView")), sel("alloc")), sel("initWithFrame:"), Rect(0, 0, 320, 180))
				defer ffi.Send(holder, sel("release"))
				v := NewVideo(holder)
				v.Dispatch = func(driver.Event) {}
				defer v.Close()
				config := driver.VideoConfig{Source: first, Controls: true, Muted: true, Paused: true, Rate: 1, ProgressInterval: time.Second}
				v.Configure(&config)
				old := ffi.GetID(v.shown, sel("retain"))
				defer ffi.Send(old, sel("release"))
				p := &PictureInPicture{controller: ffi.GetID(objc.ID(controllerClass), sel("new")), state: driver.PictureInPictureState{Supported: true, Active: true}}
				p.delegate = ffi.GetID(objc.ID(pipDelegateClass), sel("new"))
				pipDelegates.Store(p.delegate, p)
				v.pip = p
				if change == "controls" {
					config.Controls = false
				} else {
					config.Source = second
				}
				v.Configure(&config)
				if !p.closing || p.controller == 0 || ffi.GetID(old, sel("superview")) != holder {
					t.Error("retiring PiP source left its inline view before AVKit stopped")
				}
				if v.shown == old || v.shown == 0 {
					t.Error("new source reused the retiring native view")
				}
				ffi.SendID(p.delegate, sel("pictureInPictureControllerDidStopPictureInPicture:"), p.controller)
				if p.controller != 0 || ffi.GetID(old, sel("superview")) != 0 {
					t.Error("stopped PiP retained its retired native view")
				}
			})
		})
	}
}

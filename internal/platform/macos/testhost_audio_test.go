//go:build darwin && !ios && nsgotest

package macos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Observing audio makes no sound and shows no UI, so an offscreen test of an app that does goes on. One that would be heard is still refused.
func TestOffscreenAcceptsObservingAudio(t *testing.T) {
	audio := func(c driver.AudioCommand) *driver.MountBatch {
		return &driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemAudio, Payload: &driver.AudioRequest{Command: c}}}}
	}
	accept := offscreenGuard(t.Errorf)
	if !accept(audio(driver.AudioObserve)) {
		t.Error("observing audio is refused")
	}
	if !accept(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemFrame}}}) {
		t.Error("the batches after it are refused")
	}
	for _, c := range []driver.AudioCommand{driver.AudioLoad, driver.AudioPlay, driver.AudioOpen, driver.AudioSetOutputDevice} {
		refused := false
		if offscreenGuard(func(string, ...any) { refused = true })(audio(c)) || !refused {
			t.Errorf("audio command %v is accepted", c)
		}
	}
}

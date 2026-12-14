//go:build ios

package apple

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/audiosession"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// watchPlatformEvents reports iOS's current secondary-audio silence hint when observation begins.
func (a *Audio) watchPlatformEvents() {
	a.report(0, driver.AudioEvent{Phase: driver.AudioOtherAudio, OtherAudio: audiosession.OtherAudioPlaying()})
}

func applyPlayerOutputDevice(objc.ID, string) {}
func (*Audio) applyEngineOutputDevice(string) {}
func (*Audio) setOutputDevice(string)         {}

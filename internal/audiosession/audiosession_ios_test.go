//go:build ios

package audiosession

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// sessionCategory reads the session's category, loading AVFAudio first.
func sessionCategory() string {
	constant("AVAudioSessionCategoryAmbient")
	shared := ffi.GetID(objc.ID(ffi.GetClass("AVAudioSession")), sel("sharedInstance"))
	return ffi.GoString(ffi.GetID(shared, sel("category")))
}

// A Playback hold sets the session's Playback category, which the Ring/Silent switch does not silence, and releasing it gives back the category from before.
func TestPlaybackHoldSetsTheCategory(t *testing.T) {
	old := deactivateAfter
	deactivateAfter = time.Millisecond
	t.Cleanup(func() { deactivateAfter = old })
	before := sessionCategory()
	release, err := Hold(Playback)
	if err != nil {
		t.Fatal(err)
	}
	if got := sessionCategory(); got != "AVAudioSessionCategoryPlayback" {
		release()
		t.Fatalf("held at %q, want AVAudioSessionCategoryPlayback", got)
	}
	release()
	waitFor(t, func() bool { return holders.applied == 0 })
	if got := sessionCategory(); got != before {
		t.Fatalf("released to %q, want %q", got, before)
	}
}

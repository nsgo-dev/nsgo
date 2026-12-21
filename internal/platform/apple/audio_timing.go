//go:build darwin

package apple

import (
	"math"
	"runtime"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// scheduledAudioTime translates the Go clock's remaining interval to AVAudioTime's hardware host clock. Nil plays at the next opportunity.
func scheduledAudioTime(start time.Time) objc.ID {
	if start.IsZero() {
		return 0
	}
	class := objc.ID(Class("AVAudioTime"))
	delay := time.Until(start)
	if delay <= 0 {
		return 0
	}
	now := ffi.MachAbsoluteTime()
	offset := uint64(ffi.GetUintOfFloat(class, sel("hostTimeForSeconds:"), delay.Seconds()))
	return ffi.GetIDOfUint(class, sel("timeWithHostTime:"), uint(now+offset))
}

func (a *Audio) outputLatency() time.Duration {
	node := ffi.GetID(a.audioEngine(), sel("outputNode"))
	seconds := ffi.GetFloat(node, sel("presentationLatency"))
	if seconds <= 0 && runtime.GOOS == "ios" {
		// The session can describe the route before this engine starts.
		session := ffi.GetID(objc.ID(Class("AVAudioSession")), sel("sharedInstance"))
		seconds = ffi.GetFloat(session, sel("outputLatency"))
	}
	if seconds > 0 && seconds < float64(math.MaxInt64)/float64(time.Second) {
		return time.Duration(seconds * float64(time.Second))
	}
	return 0
}

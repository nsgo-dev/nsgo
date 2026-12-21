//go:build ios

package audiosession

import (
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

type bufferPreference struct{ seconds float64 }

var buffers struct {
	before float64
	active map[*bufferPreference]bool
}

// HoldOutput keeps a PCM output's session active at level (Ambient when zero). Positive hints are preferences for the shared I/O buffer. The shortest requested duration wins and the preference from before the first request returns when they all end.
func HoldOutput(level Level, hint time.Duration) (func(), error) {
	if level == 0 {
		level = Ambient
	}
	var release func()
	var err error
	withPool(func() { release, err = Hold(level) })
	if err != nil {
		return release, err
	}
	if hint <= 0 {
		return func() { withPool(release) }, nil
	}
	p := &bufferPreference{seconds: hint.Seconds()}
	preferBuffer(p, true)
	return sync.OnceFunc(func() {
		preferBuffer(p, false)
		withPool(release)
	}), nil
}

func preferBuffer(p *bufferPreference, add bool) {
	holders.Lock()
	defer holders.Unlock()
	withPool(func() {
		shared := ffi.GetID(objc.ID(ffi.GetClass("AVAudioSession")), sel("sharedInstance"))
		if add {
			if len(buffers.active) == 0 {
				buffers.before = ffi.GetFloat(shared, sel("preferredIOBufferDuration"))
				buffers.active = make(map[*bufferPreference]bool)
			}
			buffers.active[p] = true
		} else {
			delete(buffers.active, p)
		}
		var wanted float64
		for current := range buffers.active {
			if wanted == 0 || current.seconds < wanted {
				wanted = current.seconds
			}
		}
		if wanted == 0 {
			wanted = buffers.before
		}
		if ffi.GetFloat(shared, sel("preferredIOBufferDuration")) != wanted {
			ffi.SendFloatID(shared, sel("setPreferredIOBufferDuration:error:"), wanted, objc.ID(0))
		}
	})
}

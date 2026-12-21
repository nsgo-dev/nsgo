//go:build darwin && !ios

package macos

import (
	"math"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

const (
	cgEventSourceStateCombinedSession = 0
	cgAnyInputEventType               = math.MaxUint32 // kCGAnyInputEventType, ~0
)

// cgSecondsSinceLastEvent is CGEventSourceSecondsSinceLastEventType, nil where CoreGraphics did not load.
var (
	cgSecondsSinceLastEventOnce sync.Once
	cgSecondsSinceLastEventVal  func(int32, uint32) float64
)

func cgSecondsSinceLastEvent() func(int32, uint32) float64 {
	cgSecondsSinceLastEventOnce.Do(func() {
		cgSecondsSinceLastEventVal = func() func(int32, uint32) float64 {
			if !ffi.LoadCoreGraphics() {
				return nil
			}
			return ffi.CGEventSourceSecondsSinceLastEventType
		}()
	})
	return cgSecondsSinceLastEventVal
}

// idleTime is the time since the login session's last input of any kind, in any app, which needs no permission.
func idleTime() (time.Duration, bool) {
	fn := cgSecondsSinceLastEvent()
	if fn == nil {
		return 0, false
	}
	s := fn(cgEventSourceStateCombinedSession, cgAnyInputEventType)
	if math.IsNaN(s) || s < 0 {
		return 0, false
	}
	return time.Duration(s * float64(time.Second)), true
}

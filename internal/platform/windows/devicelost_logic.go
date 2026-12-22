package windows

import (
	"errors"
	"strconv"
	"time"
)

const (
	// deviceLostBaseDelay is the initial timer-backed retry delay after
	// consecutive D3D/D2D device-loss failures within deviceLostResetWindow.
	deviceLostBaseDelay = 50 * time.Millisecond
	// deviceLostMaxDelay caps exponential retry backoff so persistent device
	// failures stay bounded instead of spinning WM_PAINT.
	deviceLostMaxDelay = 2 * time.Second
	// deviceLostResetWindow is the quiet interval after which a new device loss
	// restarts from immediate retry (strictly larger than deviceLostMaxDelay).
	deviceLostResetWindow = 10 * time.Second

	// Transient recoverable DXGI/COM HRESULTs worth retrying with bounded
	// backoff without tearing down the shared D3D/D2D graphics device.
	dxgiHRErrNotCurrentlyAvailable uint32 = 0x887A0022
	dxgiHRErrModeChangeInProgress  uint32 = 0x887A0025
)

// swapRetryDelays is the per-window bounded retry schedule after recoverable
// transient swap-chain setup/resize/draw/present failures (~2.9 s total budget
// covering a ~2 s Windows GPU TDR).
var swapRetryDelays = [...]time.Duration{
	0,
	50 * time.Millisecond,
	100 * time.Millisecond,
	250 * time.Millisecond,
	500 * time.Millisecond,
	1000 * time.Millisecond,
	1000 * time.Millisecond,
}

// swapFailureKind classifies a swap-chain setup, draw, or present failure.
type swapFailureKind uint8

const (
	swapFailurePermanent swapFailureKind = iota
	swapFailureTransient
	swapFailureDeviceLost
)

// hrError wraps a Win32/COM HRESULT so callers can inspect the underlying code
// while keeping the formatted error text unchanged.
type hrError struct {
	what string
	hr   uint32
}

func (e hrError) Error() string {
	return e.what + ": HRESULT 0x" + strconv.FormatUint(uint64(e.hr), 16)
}

// errHR extracts the HRESULT from an hrError, or 0 if err carries none.
func errHR(err error) uint32 {
	if he, ok := errors.AsType[hrError](err); ok {
		return he.hr
	}
	return 0
}

// isDeviceLostHR reports whether a COM/DXGI/D2D HRESULT (including sign-extended
// 64-bit uintptr values) indicates D3D/D2D device loss or target recreation.
func isDeviceLostHR(hr uintptr) bool {
	return d3dIsDeviceLostHR(uint32(hr))
}

// isDeviceLostErr reports whether err carries a D3D/D2D device-loss HRESULT.
func isDeviceLostErr(err error) bool {
	return d3dIsDeviceLostHR(errHR(err))
}

// isTransientRecoverableHR reports whether a COM/DXGI HRESULT is a transient
// swap-chain or resource failure worth retrying with bounded backoff without
// tearing down the graphics device.
func isTransientRecoverableHR(hr uintptr) bool {
	switch uint32(hr) {
	case winHRErrOutOfMemory, dxgiHRErrNotCurrentlyAvailable, dxgiHRErrModeChangeInProgress:
		return true
	default:
		return false
	}
}

// isTransientRecoverableErr reports whether err carries a transient recoverable HRESULT.
func isTransientRecoverableErr(err error) bool {
	return isTransientRecoverableHR(uintptr(errHR(err)))
}

// classifySwapHR classifies a swap-chain setup, draw, or present HRESULT.
func classifySwapHR(hr uintptr) swapFailureKind {
	if isDeviceLostHR(hr) {
		return swapFailureDeviceLost
	}
	if isTransientRecoverableHR(hr) {
		return swapFailureTransient
	}
	return swapFailurePermanent
}

// classifySwapErr classifies an error returned from swap-chain setup or draw.
func classifySwapErr(err error) swapFailureKind {
	return classifySwapHR(uintptr(errHR(err)))
}

// swapRetryState tracks per-window bounded retry attempts for recoverable
// transient swap-chain setup, resize, draw, and present failures.
type swapRetryState struct {
	attempts int
	armed    bool
	pending  bool
}

// nextDelay consumes one retry slot from swapRetryDelays and returns the delay
// before the next retry, or (0, false) once the bounded retry budget is spent.
func (s *swapRetryState) nextDelay() (time.Duration, bool) {
	if s.attempts >= len(swapRetryDelays) {
		s.armed = false
		s.pending = false
		return 0, false
	}
	delay := swapRetryDelays[s.attempts]
	s.attempts++
	s.armed = true
	s.pending = delay > 0
	return delay, true
}

// exhausted reports whether all bounded retry slots have been consumed.
func (s *swapRetryState) exhausted() bool {
	return s.attempts >= len(swapRetryDelays)
}

// disarm clears armed/pending flags when a scheduled retry fires, keeping the
// consecutive attempt counter intact until the retry succeeds or resets.
func (s *swapRetryState) disarm() {
	s.armed = false
	s.pending = false
}

// reset clears all retry state on successful paint, permanent error, hide,
// minimize, destroy, or fresh damage after a non-armed state.
func (s *swapRetryState) reset() {
	*s = swapRetryState{}
}

// deviceLostBackoff tracks process-wide consecutive D3D/D2D device-loss
// recoveries on the main thread. A single transient loss recovers immediately;
// consecutive losses within deviceLostResetWindow throttle via bounded
// exponential backoff until a frame paints cleanly or the quiet window elapses.
type deviceLostBackoff struct {
	consecutive int
	lastLost    time.Time
	pending     bool
	timerHwnd   uintptr
	delay       time.Duration
}

// recordLoss records a device-loss recovery at now and returns the delay before
// the next retry: 0 for the first loss (immediate redraw), then exponential
// backoff starting at deviceLostBaseDelay and capped at deviceLostMaxDelay.
func (b *deviceLostBackoff) recordLoss(now time.Time) time.Duration {
	if !b.lastLost.IsZero() && now.Sub(b.lastLost) > deviceLostResetWindow {
		b.consecutive = 0
	}
	b.lastLost = now
	b.consecutive++
	if b.consecutive <= 1 {
		b.delay = 0
		return 0
	}
	shift := min(b.consecutive-2, 16)
	d := deviceLostBaseDelay << shift
	if d <= 0 || d > deviceLostMaxDelay {
		d = deviceLostMaxDelay
	}
	b.delay = d
	return d
}

// reset clears all consecutive failure and timer state after a successful paint
// or full window teardown.
func (b *deviceLostBackoff) reset() {
	*b = deviceLostBackoff{}
}

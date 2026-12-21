//go:build darwin && !nsgowatch

package attest

import (
	"bytes"
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestAppleDeviceCheckHelpers(t *testing.T) {
	if !loadDeviceCheck() {
		t.Skip("DeviceCheck.framework unavailable in this host environment")
	}

	// Smoke-test platformSupported without crashing.
	_ = platformSupported()

	withAutoreleasePool(func() {
		ns := newNSString("attest-key-123")
		defer ffi.Send(ns, sel("release"))
		if got := goString(ns); got != "attest-key-123" {
			t.Fatalf("goString = %q, want attest-key-123", got)
		}

		want := []byte{0x01, 0x02, 0x03, 0xff, 0x00, 0x42}
		nd := newNSData(want)
		defer ffi.Send(nd, sel("release"))
		if got := goBytes(nd); !bytes.Equal(got, want) {
			t.Fatalf("goBytes = %x, want %x", got, want)
		}
	})

	for _, tc := range []struct {
		code int
		want error
	}{
		{dcErrorUnknownSystemFailure, ErrUnavailable},
		{dcErrorFeatureUnsupported, ErrUnsupported},
		{dcErrorInvalidInput, ErrInvalidInput},
		{dcErrorInvalidKey, ErrInvalidKey},
		{dcErrorServerUnavailable, ErrUnavailable},
	} {
		if err := mapDCError(dcErrorDomain, tc.code, "detail"); !errors.Is(err, tc.want) {
			t.Errorf("mapDCError(%d) = %v, want %v", tc.code, err, tc.want)
		}
	}

	// IntegrityToken is Android-only and always returns ErrUnsupported on Apple.
	var intErr error
	platformIntegrityToken("hash", func(_ string, err error) { intErr = err })
	if !errors.Is(intErr, ErrUnsupported) {
		t.Fatalf("platformIntegrityToken on Apple = %v, want ErrUnsupported", intErr)
	}
}

func TestAppleAutoreleasePoolLocksOSThreadStress(t *testing.T) {
	if !loadDeviceCheck() {
		t.Skip("DeviceCheck.framework unavailable in this host environment")
	}
	if !ffi.LoadSystem() {
		t.Skip("libSystem unavailable")
	}

	prev := runtime.GOMAXPROCS(max(runtime.GOMAXPROCS(0), 4))
	defer runtime.GOMAXPROCS(prev)

	var mu sync.Mutex
	var wg sync.WaitGroup
	var threadMismatches atomic.Int64

	for worker := range 8 {
		wg.Go(func() {
			for i := range 32 {
				withAutoreleasePool(func() {
					before := ffi.PthreadSelf()
					ns := newNSString("attest-stress")
					ffi.Send(ns, sel("release"))
					_ = isObjCSupported(appAttestService())

					mu.Lock()
					runtime.Gosched()
					mu.Unlock()
					if (worker+i)%4 == 0 {
						time.Sleep(time.Millisecond)
					}

					if ffi.PthreadSelf() != before {
						threadMismatches.Add(1)
					}
				})
				_ = platformSupported()
			}
		})
	}
	wg.Wait()

	if got := threadMismatches.Load(); got != 0 {
		t.Fatalf("goroutine migrated OS thread inside attest withAutoreleasePool %d times", got)
	}
}

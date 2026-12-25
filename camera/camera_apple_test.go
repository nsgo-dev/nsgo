//go:build darwin && !(ios && nsgowatch) && !nsgoandroidhost && !nsgotui

package camera

import (
	"errors"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

func TestAppleCMTimeDuration(t *testing.T) {
	ct := cmTime{Value: 3000, Timescale: 600, Flags: 1}
	if got := ct.duration(); got != 5*time.Second {
		t.Fatalf("cmTime.duration() = %v, want 5s", got)
	}
	invalid := cmTime{Value: 100, Timescale: 600, Flags: 0}
	if got := invalid.duration(); got != 0 {
		t.Fatalf("invalid cmTime.duration() = %v, want 0", got)
	}
}

func TestApplePlatformSupportedAndFrameworkLoad(t *testing.T) {
	if isAppleTV() {
		if Supported(nil) {
			t.Fatal("Supported(nil) = true on tvOS, want false")
		}
		return
	}
	if !Supported(nil) {
		t.Fatal("Supported(nil) = false on macOS/iOS, want true")
	}
}

func TestAppleUndeclaredUsageReturnsDenied(t *testing.T) {
	if isAppleTV() {
		t.Skip("tvOS has no camera")
	}
	if privacy.DeclaresUsage("NSCameraUsageDescription") {
		if privacy.Status(driver.PermissionCamera) != driver.PermissionGranted {
			// Devices must return ErrDenied immediately without triggering a TCC prompt.
			doneCh := make(chan error, 1)
			Devices(nil, func(_ []Device, err error) {
				doneCh <- err
			})
			select {
			case err := <-doneCh:
				if !errors.Is(err, ErrDenied) {
					t.Fatalf("Devices(nil) without camera permission = %v, want ErrDenied", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("Devices(nil) timed out")
			}
		}
		t.Skip("responsible process declares NSCameraUsageDescription")
	}
	// Without NSCameraUsageDescription, Devices and Frames must return ErrDenied
	// cleanly instead of aborting via TCC.
	doneCh := make(chan error, 1)
	Devices(nil, func(_ []Device, err error) {
		doneCh <- err
	})
	select {
	case err := <-doneCh:
		if !errors.Is(err, ErrDenied) {
			t.Fatalf("Devices(nil) without NSCameraUsageDescription = %v, want ErrDenied", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Devices(nil) timed out")
	}

	frameErrCh := make(chan error, 1)
	stop := Frames(nil, Options{}, func(Frame) {}, func(err error) {
		frameErrCh <- err
	})
	defer stop()
	select {
	case err := <-frameErrCh:
		if !errors.Is(err, ErrDenied) {
			t.Fatalf("Frames(nil) without NSCameraUsageDescription = %v, want ErrDenied", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Frames(nil) timed out")
	}
}

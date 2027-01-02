//go:build darwin

package apple

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCameraWatchProbesLazilyAndNotifiesOnChange(t *testing.T) {
	probes, lists, observed := 0, 0, 0
	connected := true
	devices := []driver.CameraDevice{{ID: "back", Name: "Back Camera"}}
	var trigger func()

	w := &CameraWatch{
		Probe: func() bool {
			probes++
			return connected
		},
		List: func() []driver.CameraDevice {
			lists++
			return devices
		},
		Observe: func(fn func()) func() {
			observed++
			trigger = fn
			return func() {}
		},
	}

	if w.Started() {
		t.Fatal("CameraWatch started before first read")
	}

	changes := 0
	stop := w.OnChange(func() { changes++ })
	if w.Started() {
		t.Fatal("OnChange started probing before first read")
	}

	for range 4 {
		if !w.Available() {
			t.Fatal("Available = false, want true")
		}
		if got := w.Devices(); !slices.Equal(got, devices) {
			t.Fatalf("Devices = %+v, want %+v", got, devices)
		}
	}
	if !w.Started() || probes != 1 || lists != 1 || observed != 1 {
		t.Fatalf("after 4 reads: started=%v probes=%d lists=%d observed=%d, want true,1,1,1",
			w.Started(), probes, lists, observed)
	}

	// Unchanged device notification (e.g. microphone) emits no change.
	trigger()
	if changes != 0 || probes != 2 {
		t.Fatalf("unchanged trigger: changes=%d probes=%d, want 0,2", changes, probes)
	}

	// New camera added notifies listener and updates Devices.
	devices = append(slices.Clone(devices), driver.CameraDevice{ID: "front", Name: "Front Camera"})
	trigger()
	if changes != 1 || !slices.Equal(w.Devices(), devices) {
		t.Fatalf("device added: changes=%d devices=%+v, want 1 and %+v", changes, w.Devices(), devices)
	}

	// Unsubscribed listener no longer receives notifications.
	stop()
	connected, devices = false, nil
	trigger()
	if w.Available() || len(w.Devices()) != 0 || changes != 1 {
		t.Fatalf("after unsubscribe + disconnect: avail=%v devices=%+v changes=%d, want false,empty,1",
			w.Available(), w.Devices(), changes)
	}
}

//go:build darwin && !(ios && nsgowatch) && !nsgoandroidhost && !nsgotui

package ble

import (
	"errors"
	"testing"
)

func TestDarwinCoreBluetoothLoadsAndGuardsUsageDescription(t *testing.T) {
	if !loadAppleBLE() {
		t.Fatal("loadAppleBLE() = false on macOS/iOS")
	}
	env := darwinCBEnv{}
	if !env.supported() {
		t.Fatal("darwinCBEnv.supported() = false")
	}
	// Reading CBManager.authorization must succeed without creating a manager or prompting.
	auth := env.authorization()
	if auth < cbAuthNotDetermined || auth > cbAuthAllowedAlways {
		t.Fatalf("CBManager.authorization = %d, out of known range", auth)
	}
	// A go test binary has no Info.plist NSBluetoothAlwaysUsageDescription key,
	// so ensureManager must refuse cleanly with ErrDenied instead of crashing.
	if !env.declaresBluetoothUsage() {
		b := newAppleBackend(env)
		defer b.close()
		if _, err := b.ensureManager(); !errors.Is(err, ErrDenied) {
			t.Fatalf("ensureManager without Info.plist key = %v, want ErrDenied", err)
		}
	}
}

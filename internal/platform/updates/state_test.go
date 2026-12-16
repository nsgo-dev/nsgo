package updates

import (
	"context"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

func TestUpdateCapabilityNeedsNoNetwork(t *testing.T) {
	old := imageload.HTTP
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		t.Fatal("capability or disabled check accessed the network")
		return nil, nil
	}
	t.Cleanup(func() { imageload.HTTP = old })
	for _, test := range []struct {
		name     string
		config   Config
		appStore bool
		want     driver.UpdateManaged
	}{
		{"development", Config{Development: true, Manifest: "https://example.invalid/nsgo-update.yaml"}, false, driver.UpdateManagedDevelopment},
		{"none", Config{Channel: "none"}, false, driver.UpdateManagedChannel},
		{"store", Config{Channel: "store"}, false, driver.UpdateManagedChannel},
		{"ios_store", Config{Channel: "store"}, true, driver.UpdateManagedPage},
		{"ios_none", Config{Channel: "none"}, true, driver.UpdateManagedChannel},
		{"direct", Config{Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml"}, false, driver.UpdateManagedSelf},
		{"unowned", Config{Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml", PageOnly: true}, false, driver.UpdateManagedPage},
		{"Flatpak", Config{Store: "Flatpak"}, false, driver.UpdateManagedStore},
		{"Snap", Config{Store: "Snap"}, false, driver.UpdateManagedStore},
		{"Nix", Config{Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml", ManifestKey: "key", Store: "Nix"}, false, driver.UpdateManagedStore},
		{"declined", Config{Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml", Declined: true}, false, driver.UpdateManagedChannel},
		{"Play", Config{Store: "com.android.vending"}, false, driver.UpdateManagedStore},
		{"TestFlight", Config{Store: "TestFlight"}, true, driver.UpdateManagedStore},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := test.config.State(test.appStore)
			if got.Managed != test.want || got.Store != test.config.Store {
				t.Fatalf("capability=%+v", got)
			}
			if got.Managed == driver.UpdateManagedSelf || got.Managed == driver.UpdateManagedPage {
				return
			}
			if !test.appStore {
				return
			}
			answer := FindInAppStore(t.Context(), test.config, "")
			if answer.Err != "" || answer.Managed != test.want || answer.Store != test.config.Store {
				t.Fatalf("disabled answer=%+v", answer)
			}
		})
	}
}

func TestGooglePlayNativeUpdateEligibility(t *testing.T) {
	for _, test := range []struct {
		name   string
		config Config
		want   bool
	}{
		{"Play store", Config{Store: "com.android.vending", Channel: "store"}, true},
		{"Play installer overrides direct", Config{Store: "com.android.vending", Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml"}, true},
		{"other store", Config{Store: "com.example.store", Channel: "store"}, false},
		{"side load", Config{Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml"}, false},
		{"development", Config{Store: "com.android.vending", Development: true}, false},
		{"disabled", Config{Store: "com.android.vending", Channel: "none"}, false},
		{"Steam", Config{Store: "com.android.vending", Channel: "steam"}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := test.config.PlayUpdates(); got != test.want {
				t.Fatalf("Play native eligibility = %v, want %v", got, test.want)
			}
			if test.config.Store != "" && test.config.Checks(false) {
				t.Fatal("store install enabled the direct appcast or daily schedule")
			}
		})
	}
}

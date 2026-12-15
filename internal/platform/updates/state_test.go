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
		{"development", Config{Development: true, Feed: "https://example.invalid/appcast"}, false, driver.UpdateManagedDevelopment},
		{"none", Config{Channel: "none"}, false, driver.UpdateManagedChannel},
		{"store", Config{Channel: "store"}, false, driver.UpdateManagedChannel},
		{"ios_store", Config{Channel: "store"}, true, driver.UpdateManagedPage},
		{"ios_none", Config{Channel: "none"}, true, driver.UpdateManagedChannel},
		{"direct", Config{Channel: "direct", Feed: "https://example.invalid/appcast"}, false, driver.UpdateManagedSelf},
		{"unowned", Config{Channel: "direct", Feed: "https://example.invalid/appcast", PageOnly: true}, false, driver.UpdateManagedPage},
		{"Flatpak", Config{Store: "Flatpak"}, false, driver.UpdateManagedStore},
		{"Snap", Config{Store: "Snap"}, false, driver.UpdateManagedStore},
		{"Nix", Config{Channel: "direct", Feed: "https://example.invalid/appcast", Key: "key", Store: "Nix"}, false, driver.UpdateManagedStore},
		{"declined", Config{Channel: "direct", Feed: "https://example.invalid/appcast", Declined: true}, false, driver.UpdateManagedChannel},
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
			var answer driver.Update
			if test.appStore {
				answer = FindInAppStore(t.Context(), test.config, "")
			} else {
				answer = Find(t.Context(), test.config, driver.UpdateRequest{})
			}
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
		{"Play installer overrides direct", Config{Store: "com.android.vending", Channel: "direct", Feed: "https://example.invalid/feed"}, true},
		{"other store", Config{Store: "com.example.store", Channel: "store"}, false},
		{"side load", Config{Channel: "direct", Feed: "https://example.invalid/feed"}, false},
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

//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestOneTimeCodePurposeFollowsKeyboard checks a numeric one-time code is a PIN and an alphanumeric one, which GTK's digits-only PIN cannot type, is free form.
func TestOneTimeCodePurposeFollowsKeyboard(t *testing.T) {
	for _, c := range []struct {
		keyboard driver.KeyboardType
		want     int32
	}{{driver.KeyboardNumber, purposePIN}, {driver.KeyboardDefault, purposeFreeForm}} {
		got, _ := inputPurpose(&driver.InputConfig{AutoComplete: driver.AutoCompleteOneTimeCode, KeyboardType: c.keyboard})
		if got != c.want {
			t.Errorf("keyboard %v: purpose %d, want %d", c.keyboard, got, c.want)
		}
	}
}

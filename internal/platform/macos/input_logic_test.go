package macos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestContinuousSpellCheckingEnabled(t *testing.T) {
	cases := []struct {
		name string
		cfg  driver.InputConfig
		want bool
	}{
		{name: "default input enables spell checking", cfg: driver.InputConfig{}, want: true},
		{name: "NoAutoCorrect disables spell checking", cfg: driver.InputConfig{NoAutoCorrect: true}, want: false},
		{name: "HideCaret disables spell checking even when NoAutoCorrect is false", cfg: driver.InputConfig{HideCaret: true}, want: false},
		{name: "HideCaret and NoAutoCorrect disables spell checking", cfg: driver.InputConfig{HideCaret: true, NoAutoCorrect: true}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := continuousSpellCheckingEnabled(tc.cfg); got != tc.want {
				t.Fatalf("continuousSpellCheckingEnabled(%+v) = %v, want %v", tc.cfg, got, tc.want)
			}
		})
	}
}

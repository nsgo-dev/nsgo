package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestInputShowsNothing(t *testing.T) {
	transparent := driver.RGBA(0xffffff, 0)
	opaque := driver.RGB(0x111111)

	for _, tc := range []struct {
		name string
		cfg  driver.InputConfig
		want bool
	}{
		{"visible single line", driver.InputConfig{Style: driver.TextStyle{Color: opaque}}, false},
		{"visible multiline", driver.InputConfig{Multiline: true, Style: driver.TextStyle{Color: opaque}}, false},
		{"hidden caret but visible text", driver.InputConfig{HideCaret: true, Style: driver.TextStyle{Color: opaque}}, false},
		{"transparent text but visible caret", driver.InputConfig{Style: driver.TextStyle{Color: transparent}}, false},
		{"invisible text sink", driver.InputConfig{HideCaret: true, Style: driver.TextStyle{Color: transparent}}, true},
		{"invisible multiline text sink", driver.InputConfig{Multiline: true, HideCaret: true, Style: driver.TextStyle{Color: transparent}}, true},
		{"sink with visible placeholder", driver.InputConfig{HideCaret: true, Placeholder: "Type", Style: driver.TextStyle{Color: transparent}}, false},
		{"sink with transparent placeholder", driver.InputConfig{HideCaret: true, Placeholder: "Type", PlaceholderColor: transparent, Style: driver.TextStyle{Color: transparent}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := inputShowsNothing(&tc.cfg); got != tc.want {
				t.Errorf("inputShowsNothing(%+v) = %v, want %v", tc.cfg, got, tc.want)
			}
		})
	}
}

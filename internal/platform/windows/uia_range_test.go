//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestUIARangeWithoutAValue checks that a range with no current value, such as an indeterminate progress bar, offers no RangeValue pattern, whose value is always a number, unless its control steps.
func TestUIARangeWithoutAValue(t *testing.T) {
	steps := &[]driver.AccessibilityAction{{Name: driver.ActionIncrement}, {Name: driver.ActionDecrement}}
	for _, c := range []struct {
		name  string
		props driver.ViewProps
		want  bool
	}{
		{"indeterminate", driver.ViewProps{Role: driver.RoleProgressBar, Value: driver.AccessibilityValue{Max: 1, NoNow: true}}, false},
		{"at 0", driver.ViewProps{Role: driver.RoleProgressBar, Value: driver.AccessibilityValue{Max: 1}}, true},
		{"empty number field", driver.ViewProps{Role: driver.RoleSpinButton, Actions: steps, Value: driver.AccessibilityValue{Max: 1, NoNow: true}}, true},
	} {
		v := &view{id: 1, kind: driver.KindView, style: &driver.ViewStyle{Opacity: 1}, props: &c.props}
		w := &window{root: 1, views: []*view{nil, v}}
		if got := w.element(1, 0).pattern(iidRangeValueProvider) != nil; got != c.want {
			t.Errorf("%s: offers RangeValue %v, want %v", c.name, got, c.want)
		}
	}
}

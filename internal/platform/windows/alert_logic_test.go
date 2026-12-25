package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAlertMetricsFollowFontScale(t *testing.T) {
	for _, c := range []struct {
		scale, title, message, button float32
	}{
		{0, 20, 14, 32},
		{1, 20, 14, 32},
		{1.5, 30, 21, 48},
		{0.5, 10, 7, 32},
	} {
		title, message, button := alertMetrics(c.scale)
		if float32(title.Size) != c.title || title.Weight != driver.FontWeightSemibold || float32(message.Size) != c.message || button != c.button {
			t.Errorf("alertMetrics(%v) = %v, %v, %v; want title %v, message %v, buttons %v",
				c.scale, title, message, button, c.title, c.message, c.button)
		}
	}
}

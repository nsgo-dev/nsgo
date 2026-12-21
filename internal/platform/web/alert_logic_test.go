package web

import "testing"

func TestAlertPxFollowsFontScale(t *testing.T) {
	for _, c := range []struct {
		n, scale float32
		want     string
	}{
		{14, 0, "14px"},
		{14, 1, "14px"},
		{17, 1.5, "25.5px"},
		{14, 2, "28px"},
	} {
		if got := alertPx(c.n, c.scale); got != c.want {
			t.Errorf("alertPx(%v, %v) = %q, want %q", c.n, c.scale, got, c.want)
		}
	}
}

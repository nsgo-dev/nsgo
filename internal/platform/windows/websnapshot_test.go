//go:build windows

package windows

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCSSContentSize(t *testing.T) {
	size, err := cssContentSize(`{"cssContentSize":{"x":0,"y":0,"width":400,"height":4000},"contentSize":{"width":800,"height":8000}}`)
	if err != nil || size.Width != 400 || size.Height != 4000 {
		t.Errorf("cssContentSize = %v, %v; want 400x4000 CSS pixels", size, err)
	}
	if _, err := cssContentSize(`{"cssContentSize":{"width":0,"height":0}}`); err == nil {
		t.Error("an empty page measured")
	}
}

func TestSnapshotCaptureParams(t *testing.T) {
	const metrics = `{"cssVisualViewport":{"pageX":10,"pageY":25,"clientWidth":200,"clientHeight":150},"cssContentSize":{"x":0,"y":0,"width":200,"height":4000}}`
	cases := []struct {
		name string
		opts driver.WebSnapshot
		want string
	}{
		{"viewport zero width", driver.WebSnapshot{}, `{"format":"png"}`},
		{"viewport negative width", driver.WebSnapshot{Width: -50}, `{"format":"png"}`},
		{"viewport wider than page", driver.WebSnapshot{Width: 500}, `{"format":"png"}`},
		{"viewport equal to page", driver.WebSnapshot{Width: 200}, `{"format":"png"}`},
		{"viewport NaN width", driver.WebSnapshot{Width: driver.Points(math.NaN())}, `{"format":"png"}`},
		{"viewport half width", driver.WebSnapshot{Width: 100}, `{"format":"png","clip":{"x":10,"y":25,"width":200,"height":150,"scale":0.5}}`},
		{"full page zero width", driver.WebSnapshot{FullPage: true}, `{"format":"png","captureBeyondViewport":true,"clip":{"x":0,"y":0,"width":200,"height":4000,"scale":1}}`},
		{"full page negative width", driver.WebSnapshot{FullPage: true, Width: -50}, `{"format":"png","captureBeyondViewport":true,"clip":{"x":0,"y":0,"width":200,"height":4000,"scale":1}}`},
		{"full page wider than page", driver.WebSnapshot{FullPage: true, Width: 500}, `{"format":"png","captureBeyondViewport":true,"clip":{"x":0,"y":0,"width":200,"height":4000,"scale":1}}`},
		{"full page half width", driver.WebSnapshot{FullPage: true, Width: 100}, `{"format":"png","captureBeyondViewport":true,"clip":{"x":0,"y":0,"width":200,"height":4000,"scale":0.5}}`},
	}
	for _, c := range cases {
		got, err := snapshotCaptureParams(metrics, c.opts)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

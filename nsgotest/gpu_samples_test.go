package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// The swapchain a backend is configured with has the sample count the Device reports, so pipelines matched to Device.SurfaceSampleCount match the attachment.
func TestGPUViewSurfaceSampleCountMatchesBackend(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless software GPU")
	}
	for _, tc := range []struct {
		requested int
		want      int
	}{
		{requested: 0, want: 1},
		{requested: 1, want: 1},
		{requested: 2, want: 1},
		{requested: 4, want: 4},
		{requested: 8, want: 1},
	} {
		var dev *gpu.Device
		app := StartApp(t, func(cx *core.Scope) {
			cx.SetMainView(func(cx *core.Scope) core.Node {
				return gpu.View(cx, gpu.ViewProps{
					SampleCount: tc.requested,
					OnReady:     func(d *gpu.Device) { dev = d },
					TestID:      "viewport",
					Style:       core.Style{Width: core.Pt(16), Height: core.Pt(16)},
				})
			})
		})
		if dev == nil {
			t.Fatalf("SampleCount %d: OnReady did not run", tc.requested)
		}
		if got := dev.SurfaceSampleCount(); got != tc.want {
			t.Errorf("SampleCount %d: SurfaceSampleCount() = %d, want %d", tc.requested, got, tc.want)
		}
		if got := app.gpuViews[app.Find("id:viewport").ID].cfg.SampleCount; got != tc.want {
			t.Errorf("SampleCount %d: backend swapchain samples = %d, want %d", tc.requested, got, tc.want)
		}
	}
}

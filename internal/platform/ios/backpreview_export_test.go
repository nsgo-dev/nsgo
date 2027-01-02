//go:build ios && !tvos && nsgotest

package ios

import (
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// BackPreviewProbeForTest describes the surface's edge back-preview recognizer
// and active gesture state on the main thread.
type BackPreviewProbeForTest struct {
	HasRecognizer bool
	Enabled       bool
	Edges         uint
	Active        bool
	Settling      bool
	Progress      float64
}

// BackPreviewStateForTest reads the surface's back-preview state on the main thread.
func BackPreviewStateForTest() BackPreviewProbeForTest {
	var out BackPreviewProbeForTest
	onMainSync(func() {
		if runner == nil {
			return
		}
		bp := &runner.backPreview
		out.Active = bp.active
		out.Settling = bp.settling.Active
		out.Progress = bp.progress
		if bp.recognizer != 0 {
			out.HasRecognizer = true
			out.Enabled = objc.Send[bool](bp.recognizer, sel("isEnabled"))
			out.Edges = backPreviewEdge(runner.rtl)
		}
	})
	return out
}

// LayerVisualForTest captures a mounted view's live CALayer translation X,
// opacity, shadowOpacity, and UIView hidden state.
type LayerVisualForTest struct {
	Mounted       bool
	Hidden        bool
	TranslateX    float64
	Opacity       float32
	ShadowOpacity float32
}

// ReadLayerVisualForTest inspects view id's CALayer on the main thread.
func ReadLayerVisualForTest(id driver.NodeID) LayerVisualForTest {
	var out LayerVisualForTest
	onMainSync(func() {
		if runner == nil || int(id) >= len(runner.views) || runner.views[id] == nil {
			return
		}
		v := runner.views[id]
		if v.native == 0 {
			return
		}
		out.Mounted = v.native.Send(selSuperview) != 0
		out.Hidden = objc.Send[bool](v.native, sel("isHidden"))
		layer := v.native.Send(selLayer)
		if layer != 0 {
			m := apple.PointerMatrix(layer)
			out.TranslateX = m[12]
			out.Opacity = objc.Send[float32](layer, sel("opacity"))
			out.ShadowOpacity = objc.Send[float32](layer, sel("shadowOpacity"))
		}
	})
	return out
}

// NativeDragHoldSampleForTest sends a real simulator HID finger drag from
// start to end, holds the finger down while calling sample, pauses briefly so
// release velocity settles near zero, and then lifts the finger.
func NativeDragHoldSampleForTest(start, end driver.Point, sample func()) error {
	if err := loadHID(); err != nil {
		return err
	}
	var w objc.ID
	onMainSync(func() {
		if runner != nil {
			w = runner.window
		}
	})
	if w == 0 {
		return nil
	}
	touch(w, start, down)
	time.Sleep(32 * time.Millisecond)
	const steps = 16
	for i := 1; i <= steps; i++ {
		f := driver.Points(i) / driver.Points(steps)
		touch(w, driver.Point{
			X: start.X + (end.X-start.X)*f,
			Y: start.Y + (end.Y-start.Y)*f,
		}, move)
		time.Sleep(14 * time.Millisecond)
	}
	// Hold steady so velocity drops near zero before sampling and lifting.
	time.Sleep(120 * time.Millisecond)
	if sample != nil {
		sample()
	}
	touch(w, end, up)
	return nil
}

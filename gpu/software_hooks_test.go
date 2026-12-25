package gpu_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

func TestSoftwareRendererFrameHookQueries(t *testing.T) {
	for _, tc := range []struct {
		name      string
		pipelined bool
	}{
		{"synchronous", false},
		{"pipelined", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gpu.NewSoftwareRenderer(2, 2, gpu.FormatUndefined)
			if tc.pipelined {
				r.SetPipelined(true)
			}
			f := r.Device().BeginFrame(time.Unix(0, 1))
			pass := f.BeginRenderPass(gpu.RenderPassDesc{})
			pass.ClearColor(core.RGB(0xff0000))
			pass.End()
			fence := f.Fence()

			type snapshot struct {
				frames   int
				pixel    color.RGBA
				err      error
				signaled bool
			}
			observe := func() snapshot {
				return snapshot{r.FrameCount(), r.Image().RGBAAt(0, 0), r.LastError(), fence.Signaled()}
			}
			var before, after, concurrent snapshot
			reader := make(chan snapshot, 1)
			r.SetFrameHooks(func(uint64, int) {
				// The independent reader can see either side of the clear.
				go func() { reader <- observe() }()
				before = observe()
			}, func(uint64, int) {
				after = observe()
				concurrent = <-reader
			})

			done := make(chan struct{})
			go func() {
				f.Submit()
				fence.Wait()
				r.Close()
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				t.Fatal("frame did not complete while observers queried the renderer")
			}
			if fence == nil || !fence.Signaled() {
				t.Fatal("frame completed without signaling its fence")
			}
			wantBefore := snapshot{frames: 1}
			wantAfter := snapshot{frames: 1, pixel: color.RGBA{R: 255, A: 255}}
			if before != wantBefore || after != wantAfter {
				t.Errorf("hook snapshots = %+v, %+v; want %+v, %+v", before, after, wantBefore, wantAfter)
			}
			if concurrent != wantBefore && concurrent != wantAfter {
				t.Errorf("concurrent snapshot = %+v; want %+v or %+v", concurrent, wantBefore, wantAfter)
			}
		})
	}
}

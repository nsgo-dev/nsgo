package gpu_test

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func timingLabels(timings []gpu.PassTiming) []string {
	out := make([]string, len(timings))
	for i, pt := range timings {
		out[i] = pt.Label
	}
	return out
}

func TestSoftwareRendererPassTimingsTransitions(t *testing.T) {
	for _, mode := range []struct {
		name      string
		pipelined bool
		wait      func(*gpu.SoftwareRenderer, *gpu.FrameFence)
	}{
		{"synchronous", false, func(*gpu.SoftwareRenderer, *gpu.FrameFence) {}},
		{"pipelined-fence", true, func(_ *gpu.SoftwareRenderer, fence *gpu.FrameFence) {
			if !fence.WaitTimeout(3 * time.Second) {
				t.Fatal("timed out waiting for frame fence")
			}
		}},
		{"pipelined-waitidle", true, func(r *gpu.SoftwareRenderer, _ *gpu.FrameFence) {
			r.WaitIdle()
		}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			r := gpu.NewSoftwareRenderer(2, 2, gpu.FormatUndefined)
			defer r.Close()
			if mode.pipelined {
				r.SetPipelined(true)
			}
			dev := r.Device()
			q, err := dev.CreateTimestampQuery(nil, "queried")
			if err != nil {
				t.Fatalf("CreateTimestampQuery: %v", err)
			}
			defer func() { _ = q.Close() }()

			submit := func(descs ...gpu.RenderPassDesc) (*gpu.Frame, *gpu.FrameFence) {
				f := dev.BeginFrame(time.Unix(0, 1))
				for _, desc := range descs {
					p := f.BeginRenderPass(desc)
					p.ClearColor(core.RGB(0x112233))
					p.End()
				}
				fence := f.Fence()
				f.Submit()
				mode.wait(r, fence)
				return f, fence
			}

			// Timed frame -> retains an independent snapshot.
			f1, _ := submit(gpu.RenderPassDesc{TimingLabel: "first"})
			snap1 := r.PassTimings()
			if !slices.Equal(timingLabels(snap1), []string{"first"}) {
				t.Fatalf("after first frame: PassTimings = %+v, want [first]", snap1)
			}
			if snap1[0].PassIndex != 0 || snap1[0].Duration < 0 {
				t.Fatalf("after first frame: unexpected timing entry %+v", snap1[0])
			}
			if !slices.Equal(timingLabels(f1.PassTimings()), []string{"first"}) {
				t.Fatalf("after first frame: Frame.PassTimings = %+v, want [first]", f1.PassTimings())
			}
			savedFirst := snap1[0]

			// An ops-only flush (ReadSurface) must not clobber the last frame's timings.
			readDone := false
			dev.ReadSurface(func(rgba []byte, err error) {
				if err != nil || len(rgba) != 16 {
					t.Errorf("ReadSurface: len=%d err=%v", len(rgba), err)
				}
				readDone = true
			})
			if mode.pipelined {
				r.WaitIdle()
			}
			if !readDone {
				t.Fatal("ReadSurface did not complete")
			}
			if !slices.Equal(timingLabels(r.PassTimings()), []string{"first"}) {
				t.Fatalf("after ReadSurface: PassTimings = %+v, want [first]", r.PassTimings())
			}

			// Timed -> untimed must clear PassTimings.
			submit(gpu.RenderPassDesc{})
			if got := r.PassTimings(); len(got) != 0 {
				t.Fatalf("after untimed frame: PassTimings = %+v, want empty", got)
			}
			if snap1[0] != savedFirst {
				t.Fatalf("older snapshot mutated after untimed frame: got %+v, want %+v", snap1[0], savedFirst)
			}

			// Untimed -> timed with multiple passes and a TimestampQuery.
			submit(
				gpu.RenderPassDesc{TimingLabel: "shadow"},
				gpu.RenderPassDesc{},
				gpu.RenderPassDesc{TimestampQuery: q},
			)
			snap2 := r.PassTimings()
			if !slices.Equal(timingLabels(snap2), []string{"shadow", "queried"}) {
				t.Fatalf("after multi-pass frame: PassTimings = %+v, want [shadow queried]", snap2)
			}
			if snap2[0].PassIndex != 0 || snap2[1].PassIndex != 2 || snap2[0].Duration < 0 || snap2[1].Duration < 0 {
				t.Fatalf("after multi-pass frame: unexpected entries %+v", snap2)
			}
			qTimings := q.Timings()
			if len(qTimings) != 1 || qTimings[0] != snap2[1] || q.LastDuration() != snap2[1].Duration {
				t.Fatalf("TimestampQuery timings = %+v (last=%v), want [%+v]", qTimings, q.LastDuration(), snap2[1])
			}

			// Mutating a returned snapshot must not affect subsequent reads.
			snap2[0].Label = "mutated"
			if got := r.PassTimings(); !slices.Equal(timingLabels(got), []string{"shadow", "queried"}) {
				t.Fatalf("mutating returned slice affected device: got %+v", got)
			}

			// Timed -> differently labeled timed frame replaces the previous snapshot.
			submit(gpu.RenderPassDesc{TimingLabel: "final"})
			snap3 := r.PassTimings()
			if !slices.Equal(timingLabels(snap3), []string{"final"}) || snap3[0].PassIndex != 0 || snap3[0].Duration < 0 {
				t.Fatalf("after final frame: PassTimings = %+v, want [final]", snap3)
			}
			if snap1[0] != savedFirst {
				t.Fatalf("earliest snapshot mutated after final frame: got %+v, want %+v", snap1[0], savedFirst)
			}
		})
	}
}

func TestSoftwareRendererPassTimingsPipelinedPublication(t *testing.T) {
	r := gpu.NewSoftwareRenderer(2, 2, gpu.FormatUndefined)
	defer r.Close()
	dev := r.Device()

	draw := func(label string) *gpu.FrameFence {
		f := dev.BeginFrame(time.Now())
		p := f.BeginRenderPass(gpu.RenderPassDesc{TimingLabel: label})
		p.End()
		fence := f.Fence()
		f.Submit()
		return fence
	}

	// Synchronous timed -> untimed clears the stale measurement.
	draw("first")
	if got := r.PassTimings(); !slices.Equal(timingLabels(got), []string{"first"}) {
		t.Fatalf("after first: PassTimings = %+v, want [first]", got)
	}
	draw("")
	if got := r.PassTimings(); len(got) != 0 {
		t.Fatalf("after untimed: PassTimings = %+v, want empty", got)
	}

	// Pipelined submission paused in beforePass must not publish early, and must
	// publish to afterFrame, the completion fence, and WaitIdle.
	r.SetPipelined(true)
	entered, release := make(chan struct{}), make(chan struct{})
	var beforeSnap, afterSnap []gpu.PassTiming
	var afterSignaled bool
	var fence *gpu.FrameFence
	r.SetFrameHooks(
		func(uint64, int) {
			beforeSnap = r.PassTimings()
			close(entered)
			<-release
		},
		func(uint64, int) {
			afterSnap = r.PassTimings()
			if fence != nil {
				afterSignaled = fence.Signaled()
			}
		},
	)

	fence = draw("next")
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("worker did not enter beforePass hook")
	}
	// While paused before passes run, timings are still empty (previous frame).
	if got := r.PassTimings(); len(got) != 0 {
		t.Fatalf("while paused in beforePass: PassTimings = %+v, want empty", got)
	}
	close(release)
	if !fence.WaitTimeout(3 * time.Second) {
		t.Fatal("timed out waiting for pipelined frame fence")
	}
	if got := r.PassTimings(); !slices.Equal(timingLabels(got), []string{"next"}) {
		t.Fatalf("after fence.Wait: PassTimings = %+v, want [next]", got)
	}
	r.WaitIdle()
	if got := r.PassTimings(); !slices.Equal(timingLabels(got), []string{"next"}) {
		t.Fatalf("after WaitIdle: PassTimings = %+v, want [next]", got)
	}
	if len(beforeSnap) != 0 {
		t.Errorf("beforePass observed %+v, want empty", beforeSnap)
	}
	if !slices.Equal(timingLabels(afterSnap), []string{"next"}) {
		t.Errorf("afterFrame observed %+v, want [next]", afterSnap)
	}
	if afterSignaled {
		t.Errorf("fence was already signaled inside afterFrame")
	}

	// While a subsequent untimed frame pauses in beforePass, "next" stays visible
	// until the untimed frame completes and clears PassTimings.
	entered2, release2 := make(chan struct{}), make(chan struct{})
	r.SetFrameHooks(func(uint64, int) {
		close(entered2)
		<-release2
	}, nil)
	fence2 := draw("")
	select {
	case <-entered2:
	case <-time.After(3 * time.Second):
		t.Fatal("worker did not enter second beforePass hook")
	}
	if got := r.PassTimings(); !slices.Equal(timingLabels(got), []string{"next"}) {
		t.Fatalf("while untimed frame paused in beforePass: PassTimings = %+v, want [next]", got)
	}
	close(release2)
	if !fence2.WaitTimeout(3 * time.Second) {
		t.Fatal("timed out waiting for untimed pipelined frame fence")
	}
	if got := r.PassTimings(); len(got) != 0 {
		t.Fatalf("after untimed fence.Wait: PassTimings = %+v, want empty", got)
	}
}

func TestSoftwareRendererPassTimingsConcurrentReaders(t *testing.T) {
	r := gpu.NewSoftwareRenderer(2, 2, gpu.FormatUndefined)
	defer r.Close()
	r.SetPipelined(true)
	dev := r.Device()

	q, err := dev.CreateTimestampQuery(nil, "q")
	if err != nil {
		t.Fatalf("CreateTimestampQuery: %v", err)
	}
	defer func() { _ = q.Close() }()

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			var retained [][]gpu.PassTiming
			for {
				select {
				case <-stop:
					for _, snap := range retained {
						for _, pt := range snap {
							if pt.Label != "mutated" {
								t.Errorf("retained snapshot unexpectedly changed: %+v", snap)
								return
							}
						}
					}
					return
				default:
					snap := r.PassTimings()
					for i := range snap {
						if snap[i].Label != "alpha" && snap[i].Label != "beta" && snap[i].Label != "q" {
							t.Errorf("unexpected timing label %q", snap[i].Label)
							return
						}
						if snap[i].Duration < 0 {
							t.Errorf("negative duration %v", snap[i].Duration)
							return
						}
						snap[i].Label = "mutated"
					}
					if len(snap) > 0 && len(retained) < 32 {
						retained = append(retained, snap)
					}
					_ = q.Timings()
					_ = q.LastDuration()
				}
			}
		})
	}

	labels := []string{"alpha", "", "beta", ""}
	for i := range 60 {
		f := dev.BeginFrame(time.Unix(0, int64(i+1)))
		desc := gpu.RenderPassDesc{TimingLabel: labels[i%len(labels)]}
		if i%4 == 0 {
			desc.TimestampQuery = q
		}
		p := f.BeginRenderPass(desc)
		p.ClearColor(core.RGB(0x010203))
		p.End()
		f.Submit()
	}
	r.WaitIdle()
	close(stop)
	wg.Wait()

	// Last submitted frame (i = 59) has labels[3] == "", so PassTimings must be empty.
	if got := r.PassTimings(); len(got) != 0 {
		t.Fatalf("final PassTimings = %+v, want empty", got)
	}
	if len(q.Timings()) != 15 {
		t.Fatalf("TimestampQuery recorded %d timings, want 15", len(q.Timings()))
	}
}

func TestHeadlessViewUntimedFrameClearsPassTimings(t *testing.T) {
	var (
		callbackCount int
		seenByFrame   [][]string
		frameNum      int
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return gpu.View(cx, gpu.ViewProps{
			TestID: "timed-view-clear",
			Style:  core.Style{Width: core.Pt(16), Height: core.Pt(16)},
			OnPassTimings: func(timings []gpu.PassTiming) {
				callbackCount++
			},
			OnFrame: func(frame *gpu.Frame) {
				frameNum++
				seenByFrame = append(seenByFrame, timingLabels(frame.PassTimings()))
				label := ""
				switch frameNum {
				case 1:
					label = "first"
				case 2:
					label = ""
				case 3:
					label = "third"
				}
				p := frame.BeginRenderPass(gpu.RenderPassDesc{TimingLabel: label})
				p.End()
				frame.Submit()
			},
		})
	}, nsgotest.Size(16, 16), nsgotest.ManualFrames())

	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)

	if len(seenByFrame) < 4 {
		t.Fatalf("recorded %d frames, want at least 4", len(seenByFrame))
	}
	if len(seenByFrame[0]) != 0 {
		t.Errorf("frame 1 saw %v, want empty", seenByFrame[0])
	}
	if !slices.Equal(seenByFrame[1], []string{"first"}) {
		t.Errorf("frame 2 saw %v, want [first]", seenByFrame[1])
	}
	if len(seenByFrame[2]) != 0 {
		t.Errorf("frame 3 saw %v after untimed frame 2, want empty", seenByFrame[2])
	}
	if !slices.Equal(seenByFrame[3], []string{"third"}) {
		t.Errorf("frame 4 saw %v, want [third]", seenByFrame[3])
	}
	// OnPassTimings should fire only for timed frames (1 and 3), not untimed frames.
	if callbackCount != 2 {
		t.Errorf("OnPassTimings fired %d times, want 2", callbackCount)
	}
}

package nsgotest

import (
	"image"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A long measurement must not keep every pixel buffer until Advance returns.
func TestMeasureDrainsPixelFramesDuringAdvance(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := Start(t, func(*core.Scope) core.Node { return core.Image{TestID: "stream"} }, Measure())
		v := a.FindMounted("stream")
		tg := &target{a: a}
		const frames = 3600
		var peak int
		go func() {
			for i := 1; i <= frames; i++ {
				p := image.NewRGBA(image.Rect(0, 0, 1, 1))
				p.Pix[0] = byte(i)
				cfg := &driver.ImageConfig{Source: driver.ImageSource{Pixels: p, Version: uint64(i)}}
				tg.observe(0, &driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemImage, ID: v.ID, Payload: cfg}}})
				tg.mu.Lock()
				peak = max(peak, len(tg.updates))
				tg.mu.Unlock()
				time.Sleep(time.Second / 60)
			}
		}()
		start := time.Now()
		tg.advance(time.Minute, true)
		synctest.Wait()
		if elapsed := time.Since(start); elapsed != time.Minute {
			t.Fatalf("Advance took %v, want one minute", elapsed)
		}
		if peak >= 60 {
			t.Fatalf("queued %d frames, want less than a second of pixels", peak)
		}
		if src := v.Image.Source; src.Version != frames || src.Pixels.Pix[0] != frames%256 {
			t.Fatalf("last frame = %d, want %d", src.Version, frames)
		}
	})
}

func TestMeasureKeepsOtherAppsCommitChecks(t *testing.T) {
	for _, measured := range []bool{true, false, true, false} {
		t.Run(map[bool]string{true: "measured", false: "normal"}[measured], func(t *testing.T) {
			t.Parallel()
			a := &App{Clock: core.NewManualClock(time.Unix(0, 0))}
			if measured {
				Measure()(a)
			}
			o := a.targetOptions(&target{a: a})
			if o.CheckCommits != (!automationBuild && !measured) {
				t.Errorf("measured=%t: commit checks=%t", measured, o.CheckCommits)
			}
			if (o.Clock == nil) != measured {
				t.Errorf("measured=%t: system clock=%t", measured, o.Clock == nil)
			}
			// Opening a measurement must not change a subsequent app.
			next := (&App{Clock: a.Clock}).targetOptions(&target{})
			if next.CheckCommits != !automationBuild {
				t.Error("a measurement disabled the next app's commit checks")
			}
		})
	}
}

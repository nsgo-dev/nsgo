package gpu_test

import (
	"bytes"
	"errors"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// Bound the whole operation, including the wait or close inside a callback.
func runPipelinedReadback(t *testing.T, run func(*gpu.SoftwareRenderer)) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		r := gpu.NewSoftwareRenderer(2, 2, gpu.FormatUndefined)
		defer r.Close()
		r.SetPipelined(true)
		run(r)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("pipelined readback blocked submission or shutdown")
	}
}

func readbackGoroutine() string {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	return string(bytes.Fields(buf[:n])[1])
}

func TestPipelinedReadbackReentrantDrain(t *testing.T) {
	for _, tc := range []struct {
		name  string
		drain func(*gpu.SoftwareRenderer)
	}{
		{"wait", (*gpu.SoftwareRenderer).WaitIdle},
		{"disable", func(r *gpu.SoftwareRenderer) { r.SetPipelined(false) }},
		{"close", (*gpu.SoftwareRenderer).Close},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runPipelinedReadback(t, func(r *gpu.SoftwareRenderer) {
				dev := r.Device()
				buf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageCopySrc, Data: []byte{1, 2, 3, 4}})
				if err != nil {
					t.Error(err)
					return
				}
				owner := readbackGoroutine()
				var calls []string
				dev.ReadSurface(func(pixels []byte, err error) {
					if readbackGoroutine() != owner || err != nil || len(pixels) != 16 {
						t.Errorf("surface read on goroutine %s, want %s: %v, %v", readbackGoroutine(), owner, pixels, err)
						return
					}
					calls = append(calls, "surface")
					dev.ReadBuffer(buf, 1, 2, func(data []byte, err error) {
						if readbackGoroutine() != owner || err != nil || !bytes.Equal(data, []byte{2, 3}) {
							t.Errorf("nested read on goroutine %s, want %s: %v, %v", readbackGoroutine(), owner, data, err)
							return
						}
						calls = append(calls, "buffer")
						r.Close()
					})
					r.WaitIdle()
					calls = append(calls, "returned")
				})
				// The worker must reach this later fence without running our callback.
				f := dev.BeginFrame(time.Unix(0, 1))
				f.BeginRenderPass(gpu.RenderPassDesc{}).End()
				f.Submit()
				if !f.Fence().WaitTimeout(time.Second) || len(calls) != 0 {
					t.Errorf("before drain: fence signaled=%t, callbacks=%v", f.Fence().Signaled(), calls)
				}
				tc.drain(r)
				r.WaitIdle()
				if !slices.Equal(calls, []string{"surface", "buffer", "returned"}) {
					t.Errorf("callback order = %v", calls)
				}
			})
		})
	}
}

func TestPipelinedReadbackErrors(t *testing.T) {
	runPipelinedReadback(t, func(r *gpu.SoftwareRenderer) {
		dev := r.Device()
		tex, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: 1, Height: 1, Format: gpu.FormatRGBA8Unorm, Usage: gpu.TextureCopySrc | gpu.TextureCopyDst})
		if err != nil {
			t.Error(err)
			return
		}
		owner := readbackGoroutine()
		var calls []string
		check := func(name string, err, want error) {
			if readbackGoroutine() != owner || !errors.Is(err, want) {
				t.Errorf("%s on goroutine %s: %v, want %s: %v", name, readbackGoroutine(), err, owner, want)
				return
			}
			calls = append(calls, name)
		}
		dev.ReadTexture(nil, gpu.TextureRegion{}, func(_ []byte, err error) { check("validation", err, gpu.ErrInvalidDescriptor) })
		if !slices.Equal(calls, []string{"validation"}) {
			t.Errorf("validation did not complete inline: %v", calls)
		}
		calls = nil
		dev.ReadTexture(tex, gpu.TextureRegion{MipLevel: 1}, func(_ []byte, err error) { check("region", err, gpu.ErrFailed) })
		badImage := core.ImageSource{Data: []byte("bad image")}
		dev.CreateTextureFromSource(nil, badImage, gpu.TextureDesc{}, func(_ *gpu.Texture, err error) { check("decode", err, core.ImageDecode) })
		// An earlier operation fails before the request in the same submission.
		badUpload := func() {
			dev.WriteTexture(tex, gpu.TextureCopy{MipLevel: 1}, []byte{1, 2, 3, 4}, gpu.DataLayout{BytesPerRow: 4, RowsPerImage: 1})
		}
		badUpload()
		dev.ReadSurface(func(_ []byte, err error) { check("upload", err, gpu.ErrFailed) })
		badUpload()
		dev.CreateTextureFromSource(nil, badImage, gpu.TextureDesc{}, func(_ *gpu.Texture, err error) { check("skipped", err, gpu.ErrFailed) })
		dev.ReadTexture(tex, gpu.TextureRegion{}, func(_ []byte, err error) { check("next", err, nil) })
		if len(calls) != 0 {
			t.Errorf("callbacks before WaitIdle: %v", calls)
		}
		r.WaitIdle()
		r.Close()
		if !slices.Equal(calls, []string{"region", "decode", "upload", "skipped", "next"}) || r.LastError() == nil {
			t.Errorf("callbacks = %v, LastError = %v", calls, r.LastError())
		}
	})
}

func TestPipelinedReadbackConcurrentSubmission(t *testing.T) {
	runPipelinedReadback(t, func(r *gpu.SoftwareRenderer) {
		dev := r.Device()
		var seen [96]atomic.Int32
		dev.ReadSurface(func(_ []byte, err error) {
			if err != nil {
				t.Error(err)
			}
			// Submit more than a worker queue's worth while delivery is in
			// progress. The worker must not wait for this callback to return.
			submitted := make(chan struct{})
			go func() {
				defer close(submitted)
				for i := range seen {
					dev.ReadSurface(func(data []byte, err error) {
						if err != nil || len(data) != 16 {
							t.Errorf("read %d: %v, %v", i, data, err)
						}
						seen[i].Add(1)
					})
				}
			}()
			<-submitted
			r.Close()
		})
		r.WaitIdle()
		for i := range seen {
			if n := seen[i].Load(); n != 1 {
				t.Errorf("read %d delivered %d times", i, n)
				return
			}
		}
	})
}

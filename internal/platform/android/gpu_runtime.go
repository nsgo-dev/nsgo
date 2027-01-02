//go:build android || nsgoandroidhost

package android

import (
	"context"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// SubmitGPU implements engine.Platform: compiles any shaderir pipelines in frame to GLSL ES 3.00 and streams compact binary extGPUFrame payloads over the pipe to GpuView.java on the shared GL thread without triggering a UI view-tree commit.
func (s *surface) SubmitGPU(frame driver.GPUFrame) {
	// A runtime that negotiated featGPUFrameDone completes the frame (gpu.FrameFence) once the GPU has finished it, so the fence bounds the frames in flight; otherwise, or when nothing reaches the runtime, the frame completes once this returns, its data being serialized onto the pipe.
	complete := frame.OnComplete
	frame.OnComplete = nil
	defer func() {
		if complete != nil {
			complete()
		}
	}()
	var directOps []driver.GPUResourceOp
	var fetchOps []driver.GPUResourceOp
	for _, op := range frame.Ops {
		if op.Kind == driver.GPUOpCreateTextureFromSource && op.TextureSource != nil {
			ts := op.TextureSource
			if len(ts.Source.Data) == 0 {
				if driver.HasSchemePrefix(ts.Source.URI, "asset") {
					var assetErr error
					if _, err := driver.ParseAssetURI(ts.Source.URI); err != nil {
						assetErr = err
					} else if check := driver.ImageSourceCheck(ts.Source); check != nil {
						assetErr = check(ts.Source.URI)
					}
					if assetErr != nil {
						if ts.RequestID != 0 {
							s.dispatchTo(frame.SurfaceID, driver.Event{
								Kind: driver.EventGPU,
								ID:   frame.ViewID,
								Data: &driver.GPUEvent{
									Kind:       driver.GPUEventTextureSource,
									Generation: frame.Generation,
									RequestID:  ts.RequestID,
									TextureID:  op.ID,
									ErrorCode:  driver.GPUErrorFailed,
									ImageError: driver.ImageNetwork,
									Message:    assetErr.Error(),
								},
							})
						}
						continue
					}
				} else {
					fetchOps = append(fetchOps, op)
					continue
				}
			}
		}
		directOps = append(directOps, op)
	}
	for _, op := range fetchOps {
		go s.fetchAndSubmitTextureSource(frame.SurfaceID, frame.ViewID, frame.Generation, op)
	}
	if len(directOps) == 0 && len(frame.Copies) == 0 && len(frame.Passes) == 0 && !frame.Present {
		return
	}
	frame.Ops = directOps
	frame, refused := s.gpuDrawBases.lower(frame)
	if refused {
		s.reportGPUError(frame.SurfaceID, frame.ViewID, frame.Generation, driver.GPUErrorUnsupported, driver.GPUDrawBaseRefused)
	}
	if s.sendGPUFrame(frame, complete) {
		complete = nil
	}
}

// sendGPUFrame sends frame in chunks. Given complete and a runtime that negotiated featGPUFrameDone, the last chunk carries a done token and sendGPUFrame reports whether the runtime took complete, to run once it answers the token.
func (s *surface) sendGPUFrame(frame driver.GPUFrame, complete func()) bool {
	features := s.protocolFeatures.Load()
	preciseMode := s.gpuDrawBases.preciseOf(frame.SurfaceID, frame.ViewID)
	chunks := splitGPUFrames(frame)
	for i, chunk := range chunks {
		var done uint64
		if i == len(chunks)-1 && complete != nil && features&featGPUFrameDone != 0 {
			done = s.gpuFrames.add(complete)
		}
		var payload writer
		if err := encodeGPUFrameWithPrecise(&payload, chunk, done, features, preciseMode); err != nil {
			s.gpuFrames.take(done)
			s.gpuDrawBases.lost(frame)
			logging.Errorf("nsgo: gpu: %v", err)
			s.reportGPUError(frame.SurfaceID, frame.ViewID, frame.Generation, gpuEncodeErrorCode(err), err.Error())
			return false
		}
		if err := s.sendExtended(extGPUFrame, func(w *writer) {
			w.buf = append(w.buf, payload.buf...)
		}); err != nil {
			// A frame that never reached the runtime is answered by no one; the caller completes it.
			s.gpuFrames.take(done)
			s.gpuDrawBases.lost(frame)
			logging.Errorf("nsgo: gpu: %v", err)
			s.reportGPUError(frame.SurfaceID, frame.ViewID, frame.Generation, driver.GPUErrorFailed, err.Error())
			return false
		}
		if done != 0 {
			return true
		}
	}
	return false
}

// gpuViewDrawBases is the driver.GPUDrawBases of each GPU view that has a pipeline which needs one, along with each view's OpenGL ES precise-math support from GPUEventDeviceReady.
type gpuViewDrawBases struct {
	mu      sync.Mutex
	views   map[gpuViewKey]*gpuViewDrawBase
	precise map[gpuViewKey]gpuPreciseMode
}

type gpuViewKey struct {
	surface uint32
	view    driver.NodeID
}

type gpuViewDrawBase struct {
	driver.GPUDrawBases
	generation uint32 // whose device's objects it counts on
}

func (d *gpuViewDrawBases) lower(frame driver.GPUFrame) (lowered driver.GPUFrame, refused bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	key := gpuViewKey{frame.SurfaceID, frame.ViewID}
	v := d.views[key]
	if v == nil || v.generation != frame.Generation {
		v = &gpuViewDrawBase{generation: frame.Generation, ES: true, NoIndirectFirstInstance: true}
	}
	lowered, refused = v.Lower(frame)
	switch {
	case v.Idle():
		delete(d.views, key)
	case d.views == nil:
		d.views = map[gpuViewKey]*gpuViewDrawBase{key: v}
	default:
		d.views[key] = v
	}
	return lowered, refused
}

func (d *gpuViewDrawBases) setPrecise(surface uint32, view driver.NodeID, mode gpuPreciseMode) {
	d.mu.Lock()
	defer d.mu.Unlock()
	key := gpuViewKey{surface, view}
	if mode == gpuPreciseNone {
		delete(d.precise, key)
		return
	}
	if d.precise == nil {
		d.precise = map[gpuViewKey]gpuPreciseMode{}
	}
	d.precise[key] = mode
}

func (d *gpuViewDrawBases) preciseOf(surface uint32, view driver.NodeID) gpuPreciseMode {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.precise[gpuViewKey{surface, view}]
}

func (d *gpuViewDrawBases) forget(surface uint32, view driver.NodeID) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.views, gpuViewKey{surface, view})
}

// mounted forgets the views b makes or deletes.
func (d *gpuViewDrawBases) mounted(surface uint32, b *driver.MountBatch) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.views) == 0 && len(d.precise) == 0 {
		return
	}
	for i := range b.Items {
		if k := b.Items[i].Kind; k == driver.ItemCreate || k == driver.ItemDelete {
			key := gpuViewKey{surface, b.Items[i].ID}
			delete(d.views, key)
			delete(d.precise, key)
		}
	}
}

func (d *gpuViewDrawBases) closeSurface(surface uint32) {
	d.mu.Lock()
	defer d.mu.Unlock()
	maps.DeleteFunc(d.views, func(k gpuViewKey, _ *gpuViewDrawBase) bool { return k.surface == surface })
	maps.DeleteFunc(d.precise, func(k gpuViewKey, _ gpuPreciseMode) bool { return k.surface == surface })
}

// lost forgets what a frame that never reached the runtime left there.
func (d *gpuViewDrawBases) lost(frame driver.GPUFrame) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if v := d.views[gpuViewKey{frame.SurfaceID, frame.ViewID}]; v != nil && v.generation == frame.Generation {
		v.Lost()
	}
}

// gpuFrameDones holds, by done token, the completions of GPU frames the runtime has yet to answer in msgGPUFrameDone.
type gpuFrameDones struct {
	mu      sync.Mutex
	last    uint64
	pending map[uint64]func()
	// closed is set once the runtime is gone, after which add returns 0, so frames complete as they are submitted.
	closed bool
}

// add keeps complete and returns its token, never 0, or 0 once the runtime is gone.
func (d *gpuFrameDones) add(complete func()) uint64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return 0
	}
	if d.pending == nil {
		d.pending = map[uint64]func(){}
	}
	d.last++
	d.pending[d.last] = complete
	return d.last
}

// take removes and returns the completion kept for token, or nil.
func (d *gpuFrameDones) take(token uint64) func() {
	if token == 0 {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	complete := d.pending[token]
	delete(d.pending, token)
	return complete
}

// complete runs the completion of the frame the runtime answered, on the pipe's reader.
func (d *gpuFrameDones) complete(token uint64) {
	if complete := d.take(token); complete != nil {
		complete()
	}
}

// completeAll runs every completion left, in submission order, once the runtime is gone.
func (d *gpuFrameDones) completeAll() {
	d.mu.Lock()
	d.closed = true
	tokens := slices.Sorted(maps.Keys(d.pending))
	completes := make([]func(), 0, len(tokens))
	for _, t := range tokens {
		completes = append(completes, d.pending[t])
	}
	d.pending = nil
	d.mu.Unlock()
	for _, complete := range completes {
		complete()
	}
}

func (s *surface) fetchAndSubmitTextureSource(surfaceID uint32, viewID driver.NodeID, gen uint32, op driver.GPUResourceOp) {
	ts := *op.TextureSource
	data, err := imageload.Load(context.Background(), ts.Source, nil)
	if err != nil {
		if ts.RequestID == 0 {
			return
		}
		imgErr := driver.ImageNetwork
		if strings.HasPrefix(ts.Source.URI, "data:") {
			imgErr = driver.ImageDecode
		}
		s.dispatchTo(surfaceID, driver.Event{
			Kind: driver.EventGPU,
			ID:   viewID,
			Data: &driver.GPUEvent{
				Kind:       driver.GPUEventTextureSource,
				Generation: gen,
				RequestID:  ts.RequestID,
				TextureID:  op.ID,
				ErrorCode:  driver.GPUErrorFailed,
				ImageError: imgErr,
				Message:    err.Error(),
			},
		})
		return
	}
	ts.Source = driver.ImageSource{Data: data}
	op.TextureSource = &ts
	s.sendGPUFrame(driver.GPUFrame{
		SurfaceID:  surfaceID,
		ViewID:     viewID,
		Generation: gen,
		Ops:        []driver.GPUResourceOp{op},
	}, nil)
}

func (s *surface) reportGPUError(surfaceID uint32, viewID driver.NodeID, gen uint32, code driver.GPUErrorCode, msg string) {
	ev := driver.Event{
		Kind: driver.EventGPU,
		ID:   viewID,
		Data: &driver.GPUEvent{
			Kind:       driver.GPUEventError,
			Generation: gen,
			ErrorCode:  code,
			Message:    msg,
		},
	}
	go s.dispatchTo(surfaceID, ev)
}

// gpuEvent delivers a msgGPUEvent from GpuView.java to its owning surface.
func (s *surface) gpuEvent(r *reader) {
	surfID, ev, preciseMode := readGPUEventWithPrecise(r, s.protocolFeatures.Load())
	if ge, ok := ev.Data.(*driver.GPUEvent); ok && ge.Kind == driver.GPUEventDeviceReady {
		// The new device has none of the old one's objects, even under the same generation, as after the activity was recreated.
		s.gpuDrawBases.forget(surfID, ev.ID)
		s.gpuDrawBases.setPrecise(surfID, ev.ID, preciseMode)
	}
	if target := s.target(surfID); target != nil {
		target.Dispatch(ev)
	}
}

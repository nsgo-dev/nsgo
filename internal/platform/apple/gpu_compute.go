//go:build darwin

package apple

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// Compute passes run on an MTLComputeCommandEncoder of the frame's command buffer, between its render passes and blits in recorded order. Buffers and textures keep Metal's default hazard tracking, so a pass that reads what an earlier pass, copy or frame wrote waits for it, and the encoder's serial dispatch type lets each dispatch see the writes of the one before.

var (
	selSetComputePipelineState      = sel("setComputePipelineState:")
	selSetComputeBufferOffsetIndex  = sel("setBuffer:offset:atIndex:")
	selSetComputeBytesLengthIndex   = sel("setBytes:length:atIndex:")
	selSetComputeTextureAtIndex     = sel("setTexture:atIndex:")
	selSetComputeSamplerStateAtIdx  = sel("setSamplerState:atIndex:")
	selDispatchThreadgroups         = sel("dispatchThreadgroups:threadsPerThreadgroup:")
	selDispatchThreadgroupsIndirect = sel("dispatchThreadgroupsWithIndirectBuffer:indirectBufferOffset:threadsPerThreadgroup:")
)

// gpuComputePipeline is a compiled compute shader and the Metal slots its @group/@binding resources took.
type gpuComputePipeline struct {
	desc        *driver.GPUComputePipelineDesc
	state       objc.ID // MTLComputePipelineState
	slots       []gpuBindingSlot
	bufferSizes gpuBufferSizeTable
	// threads is the workgroup size, each dimension at least 1.
	threads gpuOrigin
}

func (p *gpuComputePipeline) release() {
	ffi.Send(p.state, selRelease)
}

// gpuNewComputePipeline compiles p's compute stage to MSL and makes its Metal state.
func gpuNewComputePipeline(dev objc.ID, devGen uint64, p *driver.GPUComputePipelineDesc) (*gpuComputePipeline, error) {
	if dev == 0 {
		return nil, fmt.Errorf("no active Metal device")
	}
	if p == nil || p.Compute.IR == nil || p.Compute.IR.ComputeFunc.Block == nil {
		return nil, fmt.Errorf("the pipeline has no compute stage")
	}
	src, err := mslCompilePipeline(p.Compute.IR)
	if err != nil {
		return nil, err
	}
	lib, err := gpuGetMetalLibrary(dev, devGen, src.Source, p.PreciseMath)
	if err != nil {
		return nil, err
	}
	defer ffi.Send(lib, selRelease)
	fn := ffi.GetIDOfID(lib, sel("newFunctionWithName:"), NSString(src.ComputeEntry))
	if fn == 0 {
		return nil, fmt.Errorf("the Metal library lacks compute entry point %q", src.ComputeEntry)
	}
	defer ffi.Send(fn, selRelease)
	state, err := gpuNewComputePipelineState(dev, fn, p)
	if err != nil {
		return nil, err
	}
	ws := src.WorkgroupSize
	threads := gpuOrigin{X: uint(max(ws[0], 1)), Y: uint(max(ws[1], 1)), Z: uint(max(ws[2], 1))}
	if limit := uint(ffi.GetID(state, sel("maxTotalThreadsPerThreadgroup"))); limit > 0 && threads.X*threads.Y*threads.Z > limit {
		ffi.Send(state, selRelease)
		return nil, fmt.Errorf("workgroup size %dx%dx%d exceeds the %d threads this device runs in one threadgroup of the shader", threads.X, threads.Y, threads.Z, limit)
	}
	gp := &gpuComputePipeline{desc: p, state: state, threads: threads}
	gp.slots = make([]gpuBindingSlot, len(src.Slots))
	for i, s := range src.Slots {
		gp.slots[i] = gpuBindingSlot{Group: s.Group, Binding: s.Binding, Kind: s.Kind, Slot: s.Slot, Stage: driver.GPUStageCompute}
	}
	gp.bufferSizes = mslBufferSizesToGPU(src.BufferSizesSlot, src.BufferSizeBindings, driver.GPUStageCompute)
	return gp, nil
}

// gpuNewComputePipelineState creates the MTLComputePipelineState for fn, reusing and populating a Metal binary archive in p.BlobCache when configured.
func gpuNewComputePipelineState(dev, fn objc.ID, p *driver.GPUComputePipelineDesc) (objc.ID, error) {
	if p != nil && p.BlobCache != nil && p.CacheKey != "" {
		if cls := Class("MTLComputePipelineDescriptor"); cls != 0 {
			d := ffi.GetID(objc.ID(cls), selNew)
			if d != 0 {
				defer ffi.Send(d, selRelease)
				ffi.SendID(d, sel("setComputeFunction:"), fn)
				var archive objc.ID
				if data, ok := p.BlobCache.GetBackendBlob(p.CacheKey, "metal"); ok && len(data) > 0 {
					if archive = gpuLoadMetalBinaryArchive(dev, data); archive != 0 {
						defer ffi.Send(archive, selRelease)
						arr := ffi.GetIDOfID(objc.ID(Class("NSArray")), sel("arrayWithObject:"), archive)
						ffi.SendID(d, sel("setBinaryArchives:"), arr)
					}
				}
				var errObj objc.ID
				s := ffi.GetIDOfIDUintPtrPtr(dev, sel("newComputePipelineStateWithDescriptor:options:reflection:error:"), d, uint(0), unsafe.Pointer(nil), unsafe.Pointer(&errObj))
				if s == 0 && archive != 0 {
					// Stale or incompatible binary archive: retry cleanly without it.
					ffi.SendID(d, sel("setBinaryArchives:"), objc.ID(0))
					errObj = 0
					s = ffi.GetIDOfIDUintPtrPtr(dev, sel("newComputePipelineStateWithDescriptor:options:reflection:error:"), d, uint(0), unsafe.Pointer(nil), unsafe.Pointer(&errObj))
					archive = 0
				}
				if s == 0 {
					return 0, fmt.Errorf("%s", errorText(errObj))
				}
				if archive == 0 {
					if data := gpuSaveMetalComputeBinaryArchive(dev, d); len(data) > 0 {
						_ = p.BlobCache.PutBackendBlob(p.CacheKey, "metal", data)
					}
				}
				return s, nil
			}
		}
	}
	var errObj objc.ID
	s := ffi.GetIDOfIDPtr(dev, sel("newComputePipelineStateWithFunction:error:"), fn, unsafe.Pointer(&errObj))
	if s == 0 {
		return 0, fmt.Errorf("%s", errorText(errObj))
	}
	return s, nil
}

// computeState is what a compute pass has bound so far.
type computeState struct {
	enc      objc.ID
	pipeline *gpuComputePipeline
	groups   map[uint32]driver.GPUCommand
	dirty    bool // the bind groups or the pipeline changed since the last dispatch
}

// computePass encodes one compute pass on its own MTLComputeCommandEncoder.
func (r *gpuRender) computePass(f *frameRun, p *driver.GPUPass) {
	enc := ffi.GetID(f.commandBuffer(), sel("computeCommandEncoder"))
	if enc == 0 {
		r.fail(driver.GPUErrorFailed, "Metal could not begin a compute pass")
		return
	}
	cs := computeState{enc: enc}
	for _, c := range p.Commands {
		if err := r.computeCommand(&cs, c); err != nil {
			r.fail(driver.GPUErrorInvalidDescriptor, "%v", err)
			break
		}
	}
	ffi.Send(enc, selEndEncoding)
}

func (r *gpuRender) computeCommand(cs *computeState, c driver.GPUCommand) error {
	switch c.Kind {
	case driver.GPUCmdSetComputePipeline:
		p := r.computePipelines[c.ID]
		if p == nil {
			return fmt.Errorf("a compute pass sets compute pipeline %d, which does not exist", c.ID)
		}
		if cs.pipeline != p {
			cs.pipeline = p
			cs.dirty = true
			ffi.SendID(cs.enc, selSetComputePipelineState, p.state)
		}
	case driver.GPUCmdSetBindGroup:
		if r.groups[c.ID] == nil {
			return fmt.Errorf("a compute pass sets bind group %d, which does not exist", c.ID)
		}
		if cs.groups == nil {
			cs.groups = map[uint32]driver.GPUCommand{}
		}
		cs.groups[c.Slot] = c
		cs.dirty = true
	case driver.GPUCmdDispatch:
		if err := r.prepareDispatch(cs); err != nil {
			return err
		}
		if c.U0 == 0 || c.U1 == 0 || c.U2 == 0 {
			return nil
		}
		sendGpuOriginGpuOrigin(cs.enc, selDispatchThreadgroups, gpuOrigin{X: uint(c.U0), Y: uint(c.U1), Z: uint(c.U2)}, cs.pipeline.threads)
	case driver.GPUCmdDispatchIndirect:
		if err := r.prepareDispatch(cs); err != nil {
			return err
		}
		indirect := r.buffers[c.ID]
		if indirect == 0 {
			return fmt.Errorf("a compute pass dispatches indirectly from buffer %d, which does not exist", c.ID)
		}
		if length := r.bufferSize(c.ID, indirect); c.Offset%4 != 0 || c.Offset > length || length-c.Offset < 12 {
			return fmt.Errorf("indirect dispatch offset %d exceeds buffer %d length %d", c.Offset, c.ID, length)
		}
		sendIDUintGpuOrigin(cs.enc, selDispatchThreadgroupsIndirect, indirect, uint(c.Offset), cs.pipeline.threads)
	}
	return nil
}

// prepareDispatch binds the pass's bind groups to the slots the current pipeline's shader gave them, once after each change.
func (r *gpuRender) prepareDispatch(cs *computeState) error {
	if cs.pipeline == nil {
		return fmt.Errorf("a compute pass dispatches without a compute pipeline")
	}
	if !cs.dirty {
		return nil
	}
	cs.dirty = false
	for _, s := range cs.pipeline.slots {
		set, ok := cs.groups[s.Group]
		if !ok {
			continue
		}
		g := r.groups[set.ID]
		if g == nil {
			continue
		}
		for i := range g.entries {
			ge := &g.entries[i]
			if ge.entry.Binding != s.Binding {
				continue
			}
			r.bindComputeResource(cs.enc, s, ge, set.DynamicOffsets)
			break
		}
	}
	if t := cs.pipeline.bufferSizes; len(t.bindings) > 0 {
		sizes := make([]uint32, len(t.bindings))
		for i, b := range t.bindings {
			sizes[i] = r.computeBoundBufferSize(cs, b.Group, b.Binding)
		}
		ffi.SendPtrUintUint(cs.enc, selSetComputeBytesLengthIndex, unsafe.Pointer(&sizes[0]), uint(len(sizes)*4), uint(t.slot))
		runtime.KeepAlive(sizes)
	}
	return nil
}

func (r *gpuRender) bindComputeResource(enc objc.ID, s gpuBindingSlot, ge *gpuBindGroupEntry, dynamicOffsets []uint32) {
	switch s.Kind {
	case shaderir.BindingUniformBuffer, shaderir.BindingStorageBufferRead, shaderir.BindingStorageBufferReadWrite:
		b := r.buffers[ge.entry.Buffer]
		if b == 0 {
			return
		}
		offset := ge.entry.Offset
		if ge.dynamicIndex >= 0 && ge.dynamicIndex < len(dynamicOffsets) {
			offset += uint64(dynamicOffsets[ge.dynamicIndex])
		}
		ffi.SendIDUintUint(enc, selSetComputeBufferOffsetIndex, b, uint(offset), uint(s.Slot))
	case shaderir.BindingTexture, shaderir.BindingStorageTexture:
		if t := r.textures[ge.entry.Texture]; t != nil {
			ffi.SendIDUint(enc, selSetComputeTextureAtIndex, t.object, uint(s.Slot))
		}
	case shaderir.BindingSampler:
		if sm := r.samplers[ge.entry.Sampler]; sm != 0 {
			ffi.SendIDUint(enc, selSetComputeSamplerStateAtIdx, sm, uint(s.Slot))
		}
	case shaderir.BindingAccelerationStructure:
		r.bindComputeAccel(enc, s.Slot, ge)
	}
}

// computeBoundBufferSize is the byte length arrayLength sees for the buffer bound at group and binding: the rest of the buffer past the binding's offset, capped by its size.
func (r *gpuRender) computeBoundBufferSize(cs *computeState, group, binding uint32) uint32 {
	set, ok := cs.groups[group]
	if !ok {
		return 0
	}
	g := r.groups[set.ID]
	if g == nil {
		return 0
	}
	for i := range g.entries {
		ge := &g.entries[i]
		if ge.entry.Binding != binding {
			continue
		}
		b := r.buffers[ge.entry.Buffer]
		if b == 0 {
			return 0
		}
		offset := ge.entry.Offset
		if ge.dynamicIndex >= 0 && ge.dynamicIndex < len(set.DynamicOffsets) {
			offset += uint64(set.DynamicOffsets[ge.dynamicIndex])
		}
		size := r.bufferSize(ge.entry.Buffer, b)
		if offset >= size {
			return 0
		}
		rem := size - offset
		if ge.entry.Size > 0 && ge.entry.Size < rem {
			rem = ge.entry.Size
		}
		return uint32(min(rem, uint64(^uint32(0))))
	}
	return 0
}

// readBuffer copies op's range of a buffer into a shared buffer of the frame's own, which the frame reads once its command buffer completes. The blit waits for every earlier write to the buffer, on the GPU or from the CPU, and copies whole 4-byte words, as macOS requires.
func (r *gpuRender) readBuffer(f *frameRun, op *driver.GPUResourceOp) {
	rb := gpuReadback{id: op.ReadbackID, raw: true}
	defer func() { f.readbacks = append(f.readbacks, rb) }()
	b := r.buffers[op.ID]
	if b == 0 {
		rb.failure = fmt.Sprintf("there is no buffer %d to read", op.ID)
		return
	}
	size := r.bufferSize(op.ID, b)
	n := op.ReadbackSize
	if n == 0 && op.Offset <= size {
		n = size - op.Offset
	}
	if op.Offset > size || n > size-op.Offset {
		rb.failure = "the buffer readback range is out of bounds"
		return
	}
	if n == 0 {
		return
	}
	start := uint(op.Offset) &^ 3
	end := alignUpUint(uint(op.Offset+n), 4)
	rb.skip, rb.row, rb.rows = uint(op.Offset)-start, uint(n), 1
	rb.buffer = ffi.GetIDOfUintUint(r.device, sel("newBufferWithLength:options:"), end-start, uint(0))
	if rb.buffer == 0 {
		rb.failure = "Metal could not allocate the readback buffer"
		return
	}
	ffi.SendIDUintIDUintUint(f.blitter(), sel("copyFromBuffer:sourceOffset:toBuffer:destinationOffset:size:"), b, start, rb.buffer, uint(0), end-start)
}

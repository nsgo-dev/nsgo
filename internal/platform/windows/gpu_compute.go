//go:build windows

package windows

import (
	"errors"
	"fmt"
	"slices"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// Direct3D 11 compute pipeline execution, UAV management, dynamic constant-buffer
// offsets, and staging buffer readback (issue #4620).

// ID3D11Device, ID3D11DeviceContext, and ID3D11DeviceContext1 vtable indexes
// (verified against d3d11.h and d3d11_1.h).
const (
	// ID3D11Device
	d3dCreateUnorderedAccessView = 8
	d3dCreateComputeShader       = 18
	d3dGetFeatureLevel           = 37

	// ID3D11DeviceContext
	ctxDispatch                     = 41
	ctxDispatchIndirect             = 42
	ctxClearUnorderedAccessViewUint = 51
	ctxCSSetShaderResources         = 67
	ctxCSSetUnorderedAccessViews    = 68
	ctxCSSetShader                  = 69
	ctxCSSetSamplers                = 70
	ctxCSSetConstantBuffers         = 71

	// ID3D11DeviceContext1 (inherits ID3D11DeviceContext vtable 0..114).
	ctx1VSSetConstantBuffers1 = 119
	ctx1PSSetConstantBuffers1 = 123
	ctx1CSSetConstantBuffers1 = 124
)

var iidD3D11DeviceContext1 = parseGUID("bb2c6faa-b5fb-4082-8e6b-388b8cfa90e1")

type d3d11ComputePipelineHandle struct {
	cs *comObject // ID3D11ComputeShader
}

func (p *d3d11ComputePipelineHandle) Release() {
	if p == nil {
		return
	}
	releaseAll(&p.cs)
}

func (n *d3d11NativeOps) FeatureLevel() uint32 {
	g, err := n.devices()
	if err != nil || g == nil || g.d3d == nil {
		return 0
	}
	return uint32(g.d3d.call(d3dGetFeatureLevel))
}

// d3dBufferWordRange converts a binding's byte offset and optional size into
// 32-bit word (FirstElement, NumElements) bounds for raw SRV/UAV views.
func d3dBufferWordRange(mainByteWidth uint32, offset, size uint64) (firstElem, numElems uint32, ok bool) {
	bufBytes := uint64(mainByteWidth)
	if offset >= bufBytes || offset%4 != 0 {
		return 0, 0, false
	}
	rem := bufBytes - offset
	bound := size
	if bound == 0 || bound > rem {
		bound = rem
	}
	firstElem = uint32(offset / 4)
	numElems = uint32(bound / 4)
	if numElems == 0 {
		return 0, 0, false
	}
	return firstElem, numElems, true
}

const d3dMaxCachedSubViews = 256

func (b *d3d11BufferHandle) srvForRange(d3d *comObject, mainByteWidth uint32, offset, size uint64) *comObject {
	if b == nil || b.buf == nil {
		return nil
	}
	firstElem, numElems, ok := d3dBufferWordRange(mainByteWidth, offset, size)
	if !ok {
		return nil
	}
	if firstElem == 0 && numElems == mainByteWidth/4 && b.srv != nil {
		return b.srv
	}
	key := uint64(firstElem)<<32 | uint64(numElems)
	if v := b.subSRVs[key]; v != nil {
		return v
	}
	if len(b.subSRVs) >= d3dMaxCachedSubViews {
		for k, v := range b.subSRVs {
			v.release()
			delete(b.subSRVs, k)
		}
	}
	desc := d3dRawBufferSRVRange(firstElem, numElems)
	var v *comObject
	if failed(d3d.call(d3dCreateShaderResourceView, b.buf.ptr(), uintptr(unsafe.Pointer(&desc)), uintptr(unsafe.Pointer(&v)))) || v == nil {
		return nil
	}
	if b.subSRVs == nil {
		b.subSRVs = map[uint64]*comObject{}
	}
	b.subSRVs[key] = v
	return v
}

func (b *d3d11BufferHandle) uavForRange(d3d *comObject, mainByteWidth uint32, offset, size uint64) *comObject {
	if b == nil || b.buf == nil {
		return nil
	}
	firstElem, numElems, ok := d3dBufferWordRange(mainByteWidth, offset, size)
	if !ok {
		return nil
	}
	if firstElem == 0 && numElems == mainByteWidth/4 && b.uav != nil {
		return b.uav
	}
	key := uint64(firstElem)<<32 | uint64(numElems)
	if v := b.subUAVs[key]; v != nil {
		return v
	}
	if len(b.subUAVs) >= d3dMaxCachedSubViews {
		for k, v := range b.subUAVs {
			v.release()
			delete(b.subUAVs, k)
		}
	}
	desc := d3dRawBufferUAVRange(firstElem, numElems)
	var v *comObject
	if failed(d3d.call(d3dCreateUnorderedAccessView, b.buf.ptr(), uintptr(unsafe.Pointer(&desc)), uintptr(unsafe.Pointer(&v)))) || v == nil {
		return nil
	}
	if b.subUAVs == nil {
		b.subUAVs = map[uint64]*comObject{}
	}
	b.subUAVs[key] = v
	return v
}

// storageUAV returns the UAV a storage binding of mip level mip and array layer layer writes: the texture's own UAV where that covers no more, else one narrowed from full (d3dStorageUAVDescriptor), which lives as long as the texture. The own UAV of an array or cube texture covers every layer, and Direct3D 11 unbinds it when a UAV of another layer is bound beside it.
func (t *d3d11TextureHandle) storageUAV(d3d *comObject, full d3d11UAVDesc, mip, layer uint32) *comObject {
	if t == nil || t.uav == nil {
		return nil
	}
	desc := d3dStorageUAVDescriptor(full, mip, layer)
	if desc == full {
		return t.uav
	}
	key := uint64(mip)<<32 | uint64(layer)
	if v := t.subUAVs[key]; v != nil {
		return v
	}
	var v *comObject
	if failed(d3d.call(d3dCreateUnorderedAccessView, t.tex.ptr(), uintptr(unsafe.Pointer(&desc)), uintptr(unsafe.Pointer(&v)))) || v == nil {
		return nil
	}
	if t.subUAVs == nil {
		t.subUAVs = map[uint64]*comObject{}
	}
	t.subUAVs[key] = v
	return v
}

// sampledSRV returns the SRV of t's first levels mip levels, narrowed from full, which lives as long as the texture, or t's own SRV for 0 levels.
func (t *d3d11TextureHandle) sampledSRV(d3d *comObject, full d3d11SRVDesc, levels uint32) *comObject {
	if t == nil {
		return nil
	}
	if t.srv == nil || levels == 0 {
		return t.srv
	}
	if v := t.subSRVs[levels]; v != nil {
		return v
	}
	desc := full
	desc.u0, desc.u1 = 0, levels // MostDetailedMip, MipLevels
	var v *comObject
	if failed(d3d.call(d3dCreateShaderResourceView, t.tex.ptr(), uintptr(unsafe.Pointer(&desc)), uintptr(unsafe.Pointer(&v)))) || v == nil {
		return nil
	}
	if t.subSRVs == nil {
		t.subSRVs = map[uint32]*comObject{}
	}
	t.subSRVs[levels] = v
	return v
}

// d3dSetConstantBuffer binds cb to register reg on a shader stage, using
// ID3D11DeviceContext1::*SetConstantBuffers1 when a non-zero 256-byte-aligned
// static or dynamic offset is active.
func d3dSetConstantBuffer(
	ctx *comObject,
	ctx1 **comObject,
	setMethod, set1Method int,
	reg uint32,
	cb *comObject,
	cbByteWidth uint32,
	offset, boundSize uint64,
) {
	ptr := cb.ptr()
	if offset == 0 {
		ctx.call(setMethod, uintptr(reg), 1, uintptr(unsafe.Pointer(&ptr)))
		return
	}
	if *ctx1 == nil {
		*ctx1 = ctx.query(&iidD3D11DeviceContext1)
	}
	if *ctx1 != nil && offset%256 == 0 && offset < uint64(cbByteWidth) {
		firstConst := uint32(offset / 16)
		rem := uint64(cbByteWidth) - offset
		winBytes := boundSize
		if winBytes == 0 || winBytes > rem {
			winBytes = rem
		}
		// D3D11.1 requires NumConstants to be a multiple of 16 constants (256 bytes) in [16, 4096].
		numConst := min(max(uint32(((winBytes+255)&^255)/16), 16), 4096)
		(*ctx1).call(
			set1Method,
			uintptr(reg),
			1,
			uintptr(unsafe.Pointer(&ptr)),
			uintptr(unsafe.Pointer(&firstConst)),
			uintptr(unsafe.Pointer(&numConst)),
		)
		return
	}
	ctx.call(setMethod, uintptr(reg), 1, uintptr(unsafe.Pointer(&ptr)))
}

func (n *d3d11NativeOps) CreateComputePipeline(
	desc *driver.GPUComputePipelineDesc,
	compiled d3dCompiledComputeHLSL,
) (d3dReleaser, driver.GPUErrorCode, uint32, error) {
	g, err := n.devices()
	if err != nil {
		return nil, driver.GPUErrorFailed, 0, err
	}
	var (
		blobCache driver.GPUPipelineBlobCache
		flags     = d3dCompileFlagsDefault
	)
	if desc != nil {
		blobCache = desc.BlobCache
		flags = d3dCompileFlags(desc.PreciseMath)
	}
	csBC, csDiag := compileHLSLDetailedCached(compiled.ComputeSource, compiled.ComputeEntry, "cs_5_0", flags, blobCache)
	if csDiag != "" {
		return nil, driver.GPUErrorShaderCompile, 0, fmt.Errorf("d3d11: compute HLSL compile: %s", csDiag)
	}
	if len(csBC) == 0 {
		return nil, driver.GPUErrorShaderCompile, 0, errors.New("d3d11: compute HLSL compile returned empty bytecode")
	}
	h := &d3d11ComputePipelineHandle{}
	if hr := g.d3d.call(d3dCreateComputeShader, uintptr(unsafe.Pointer(&csBC[0])), uintptr(len(csBC)), 0, uintptr(unsafe.Pointer(&h.cs))); failed(hr) {
		return nil, driver.GPUErrorFailed, uint32(hr), hresultError("d3d11: CreateComputeShader", hr)
	}
	return h, driver.GPUErrorNone, 0, nil
}

func (n *d3d11NativeOps) ExecuteComputePass(pass driver.GPUPass, lookup *d3dPassLookup) (uint32, error) {
	g, ctx, err := n.getDevices()
	if err != nil {
		return 0, err
	}
	defer ctx.release()

	var (
		ctx1            *comObject
		metaCB          *comObject
		activePipe      *d3dTrackedComputePipeline
		activePH        *d3d11ComputePipelineHandle
		boundGroups     [8]*d3dTrackedBindGroup
		boundDynOffsets [8][]uint32
		bgDirty         bool
		dispatched      bool
		dirtyDualCBs    []*d3dTrackedBuffer
		maxCSCB         uint32
		maxCSSRV        uint32
		maxCSUAV        uint32
		maxCSSampler    uint32
	)
	defer func() {
		// Unbind all compute views and shader state at pass end so subsequent
		// render passes, copies, and readbacks never hit D3D11 UAV/SRV/IA hazards.
		if maxCSUAV > 0 {
			zeros := make([]uintptr, maxCSUAV)
			ctx.call(ctxCSSetUnorderedAccessViews, 0, uintptr(maxCSUAV), uintptr(unsafe.Pointer(&zeros[0])), 0)
		}
		if maxCSSRV > 0 {
			zeros := make([]uintptr, maxCSSRV)
			ctx.call(ctxCSSetShaderResources, 0, uintptr(maxCSSRV), uintptr(unsafe.Pointer(&zeros[0])))
		}
		if maxCSCB > 0 {
			zeros := make([]uintptr, maxCSCB)
			ctx.call(ctxCSSetConstantBuffers, 0, uintptr(maxCSCB), uintptr(unsafe.Pointer(&zeros[0])))
		}
		if maxCSSampler > 0 {
			zeros := make([]uintptr, maxCSSampler)
			ctx.call(ctxCSSetSamplers, 0, uintptr(maxCSSampler), uintptr(unsafe.Pointer(&zeros[0])))
		}
		ctx.call(ctxCSSetShader, 0, 0, 0)
		releaseAll(&metaCB, &ctx1)
	}()

	unbindViews := func() {
		if maxCSUAV > 0 {
			zeros := make([]uintptr, maxCSUAV)
			ctx.call(ctxCSSetUnorderedAccessViews, 0, uintptr(maxCSUAV), uintptr(unsafe.Pointer(&zeros[0])), 0)
			maxCSUAV = 0
		}
		if maxCSSRV > 0 {
			zeros := make([]uintptr, maxCSSRV)
			ctx.call(ctxCSSetShaderResources, 0, uintptr(maxCSSRV), uintptr(unsafe.Pointer(&zeros[0])))
			maxCSSRV = 0
		}
	}

	syncDirtyDualCBs := func() (uint32, error) {
		if !dispatched || len(dirtyDualCBs) == 0 {
			dirtyDualCBs = dirtyDualCBs[:0]
			dispatched = false
			return 0, nil
		}
		if hr, err := d3dSyncDualCBs(g.d3d, ctx, dirtyDualCBs); err != nil {
			return hr, err
		}
		dirtyDualCBs = dirtyDualCBs[:0]
		dispatched = false
		return 0, nil
	}

	syncComputeState := func() (bool, uint32, error) {
		if activePipe == nil || activePH == nil || activePH.cs == nil {
			return false, 0, nil
		}
		if !bgDirty {
			return true, 0, nil
		}
		bgDirty = false
		// Clear previously bound UAVs and SRVs before binding new views so a
		// resource switching between SRV and UAV within one compute pass is
		// never silently nulled by D3D11 hazard detection.
		unbindViews()
		if hr, err := syncDirtyDualCBs(); err != nil {
			return false, hr, err
		}
		for _, rb := range activePipe.csRegs {
			e, offset, ok := d3dResolveBindingWithOffset(rb, boundGroups, boundDynOffsets)
			if !ok {
				continue
			}
			switch rb.Kind {
			case shaderir.BindingUniformBuffer:
				if tb := lookup.buffers[e.Buffer]; tb != nil {
					if bh, _ := tb.handle.(*d3d11BufferHandle); bh != nil && bh.cb != nil {
						d3dSetConstantBuffer(ctx, &ctx1, ctxCSSetConstantBuffers, ctx1CSSetConstantBuffers1, rb.Register, bh.cb, tb.cbDesc.byteWidth, offset, e.Size)
						maxCSCB = max(maxCSCB, rb.Register+1)
					}
				}
			case shaderir.BindingTexture:
				if tt := lookup.textures[e.Texture]; tt != nil {
					if th, _ := tt.handle.(*d3d11TextureHandle); th != nil {
						if srv := th.sampledSRV(g.d3d, tt.srvDesc, d3dStorageMipFloor(activePipe.csRegs, boundGroups, e.Texture)); srv != nil {
							ptr := srv.ptr()
							ctx.call(ctxCSSetShaderResources, uintptr(rb.Register), 1, uintptr(unsafe.Pointer(&ptr)))
							maxCSSRV = max(maxCSSRV, rb.Register+1)
						}
					}
				}
			case shaderir.BindingStorageBufferRead:
				if tb := lookup.buffers[e.Buffer]; tb != nil {
					if bh, _ := tb.handle.(*d3d11BufferHandle); bh != nil {
						if srv := bh.srvForRange(g.d3d, tb.mainDesc.byteWidth, offset, e.Size); srv != nil {
							ptr := srv.ptr()
							ctx.call(ctxCSSetShaderResources, uintptr(rb.Register), 1, uintptr(unsafe.Pointer(&ptr)))
							maxCSSRV = max(maxCSSRV, rb.Register+1)
						}
					}
				}
			case shaderir.BindingStorageBufferReadWrite:
				if tb := lookup.buffers[e.Buffer]; tb != nil {
					if bh, _ := tb.handle.(*d3d11BufferHandle); bh != nil {
						if uav := bh.uavForRange(g.d3d, tb.mainDesc.byteWidth, offset, e.Size); uav != nil {
							ptr := uav.ptr()
							ctx.call(ctxCSSetUnorderedAccessViews, uintptr(rb.Register), 1, uintptr(unsafe.Pointer(&ptr)), 0)
							maxCSUAV = max(maxCSUAV, rb.Register+1)
							if bh.cb != nil && len(tb.cbShadow) > 0 && !slices.Contains(dirtyDualCBs, tb) {
								dirtyDualCBs = append(dirtyDualCBs, tb)
							}
						}
					}
				}
			case shaderir.BindingStorageTexture:
				if tt := lookup.textures[e.Texture]; tt != nil {
					if th, _ := tt.handle.(*d3d11TextureHandle); th != nil {
						if uav := th.storageUAV(g.d3d, tt.uavDesc, e.MipLevel, e.ArrayLayer); uav != nil {
							ptr := uav.ptr()
							ctx.call(ctxCSSetUnorderedAccessViews, uintptr(rb.Register), 1, uintptr(unsafe.Pointer(&ptr)), 0)
							maxCSUAV = max(maxCSUAV, rb.Register+1)
						}
					}
				}
			case shaderir.BindingSampler:
				if ts := lookup.samplers[e.Sampler]; ts != nil {
					if sh, _ := ts.handle.(*d3d11SamplerHandle); sh != nil && sh.state != nil {
						ptr := sh.state.ptr()
						ctx.call(ctxCSSetSamplers, uintptr(rb.Register), 1, uintptr(unsafe.Pointer(&ptr)))
						maxCSSampler = max(maxCSSampler, rb.Register+1)
					}
				}
			}
		}
		return true, 0, nil
	}

	updateNumWorkgroups := func(x, y, z uint32) (uint32, error) {
		if metaCB == nil {
			desc := d3d11BufferDesc{
				byteWidth: 16,
				usage:     d3d11UsageDefault,
				bindFlags: d3d11BindConstantBuffer,
			}
			if hr := g.d3d.call(d3dCreateBuffer, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&metaCB))); failed(hr) {
				return uint32(hr), hresultError("d3d11: CreateBuffer __NSGoComputeMeta", hr)
			}
		}
		words := [4]uint32{x, y, z, 0}
		ctx.call(ctxUpdateSubresource, metaCB.ptr(), 0, 0, uintptr(unsafe.Pointer(&words[0])), 0, 0)
		ptr := metaCB.ptr()
		ctx.call(ctxCSSetConstantBuffers, uintptr(activePipe.numWorkgroupsRegister), 1, uintptr(unsafe.Pointer(&ptr)))
		maxCSCB = max(maxCSCB, activePipe.numWorkgroupsRegister+1)
		return 0, nil
	}

	for _, cmd := range pass.Commands {
		switch cmd.Kind {
		case driver.GPUCmdSetComputePipeline:
			tp := lookup.computePipelines[cmd.ID]
			if tp == nil {
				activePipe, activePH = nil, nil
				continue
			}
			ph, _ := tp.handle.(*d3d11ComputePipelineHandle)
			if ph == nil || ph.cs == nil {
				activePipe, activePH = nil, nil
				continue
			}
			if activePipe != tp {
				activePipe, activePH = tp, ph
				ctx.call(ctxCSSetShader, ph.cs.ptr(), 0, 0)
				bgDirty = true
			}

		case driver.GPUCmdSetBindGroup:
			if cmd.Slot < uint32(len(boundGroups)) {
				boundGroups[cmd.Slot] = lookup.bindGroups[cmd.ID]
				boundDynOffsets[cmd.Slot] = cmd.DynamicOffsets
				bgDirty = true
			}

		case driver.GPUCmdDispatch:
			ready, hr, err := syncComputeState()
			if err != nil {
				return hr, err
			}
			if !ready {
				continue
			}
			if cmd.U0 == 0 || cmd.U1 == 0 || cmd.U2 == 0 {
				continue
			}
			if cmd.U0 > d3d11CSDispatchMaxThreadGroupsPerDim ||
				cmd.U1 > d3d11CSDispatchMaxThreadGroupsPerDim ||
				cmd.U2 > d3d11CSDispatchMaxThreadGroupsPerDim {
				return 0, fmt.Errorf("d3d11: dispatch (%d, %d, %d) exceeds Direct3D 11 limit (%d per dimension)",
					cmd.U0, cmd.U1, cmd.U2, d3d11CSDispatchMaxThreadGroupsPerDim)
			}
			if activePipe.hasNumWorkgroups {
				if hr, err := updateNumWorkgroups(cmd.U0, cmd.U1, cmd.U2); err != nil {
					return hr, err
				}
			}
			ctx.call(ctxDispatch, uintptr(cmd.U0), uintptr(cmd.U1), uintptr(cmd.U2))
			dispatched = true

		case driver.GPUCmdDispatchIndirect:
			ready, hr, err := syncComputeState()
			if err != nil {
				return hr, err
			}
			if !ready {
				continue
			}
			tb := lookup.buffers[cmd.ID]
			if tb == nil {
				continue
			}
			bh, _ := tb.handle.(*d3d11BufferHandle)
			if bh == nil || bh.buf == nil || cmd.Offset%4 != 0 ||
				cmd.Offset > uint64(tb.mainDesc.byteWidth) ||
				uint64(tb.mainDesc.byteWidth)-cmd.Offset < 12 {
				continue
			}
			if activePipe.hasNumWorkgroups {
				raw, hr, err := d3dReadBufferRegion(g.d3d, ctx, bh.buf, cmd.Offset, 12)
				if err != nil {
					return hr, err
				}
				words := unsafe.Slice((*uint32)(unsafe.Pointer(&raw[0])), 3)
				if hr, err := updateNumWorkgroups(words[0], words[1], words[2]); err != nil {
					return hr, err
				}
			}
			ctx.call(ctxDispatchIndirect, bh.buf.ptr(), uintptr(uint32(cmd.Offset)))
			dispatched = true
		}
	}
	unbindViews()
	if hr, err := syncDirtyDualCBs(); err != nil {
		return hr, err
	}
	return 0, nil
}

// d3dSyncDualCBs copies written, buffers a shader wrote through a UAV, into the constant buffer each keeps beside its main one.
func d3dSyncDualCBs(d3d, ctx *comObject, written []*d3dTrackedBuffer) (uint32, error) {
	for _, tb := range written {
		bh, _ := tb.handle.(*d3d11BufferHandle)
		if bh == nil || bh.buf == nil || bh.cb == nil || len(tb.cbShadow) == 0 {
			continue
		}
		nBytes := min(uint64(len(tb.cbShadow)), uint64(tb.mainDesc.byteWidth))
		if nBytes == 0 {
			continue
		}
		raw, hr, err := d3dReadBufferRegion(d3d, ctx, bh.buf, 0, nBytes)
		if err != nil {
			return hr, err
		}
		copy(tb.cbShadow[:nBytes], raw)
		ctx.call(ctxUpdateSubresource, bh.cb.ptr(), 0, 0, uintptr(unsafe.Pointer(&tb.cbShadow[0])), 0, 0)
	}
	return 0, nil
}

// d3dReadBufferRegion copies size bytes starting at offset from srcBuf into a
// transient staging buffer and returns a freshly allocated Go byte slice.
func d3dReadBufferRegion(d3d, ctx, srcBuf *comObject, offset, size uint64) ([]byte, uint32, error) {
	if size == 0 {
		return []byte{}, 0, nil
	}
	stageDesc := d3d11BufferDesc{
		byteWidth:      uint32(size),
		usage:          d3d11UsageStaging,
		cpuAccessFlags: d3d11CPUAccessRead,
	}
	var stage *comObject
	if hr := d3d.call(d3dCreateBuffer, uintptr(unsafe.Pointer(&stageDesc)), 0, uintptr(unsafe.Pointer(&stage))); failed(hr) {
		return nil, uint32(hr), hresultError("d3d11: CreateBuffer staging readback", hr)
	}
	defer stage.release()
	box := d3d11Box{
		left:   uint32(offset),
		right:  uint32(offset + size),
		top:    0,
		bottom: 1,
		front:  0,
		back:   1,
	}
	ctx.call(ctxCopySubresourceRegion, stage.ptr(), 0, 0, 0, 0, srcBuf.ptr(), 0, uintptr(unsafe.Pointer(&box)))
	var mapped d3d11MappedSubresource
	if hr := ctx.call(ctxMap, stage.ptr(), 0, uintptr(d3d11MapRead), 0, uintptr(unsafe.Pointer(&mapped))); failed(hr) {
		return nil, uint32(hr), hresultError("d3d11: Map staging buffer readback", hr)
	}
	out := make([]byte, size)
	copy(out, unsafe.Slice(mapped.pData, size))
	ctx.call(ctxUnmap, stage.ptr(), 0)
	return out, 0, nil
}

func (n *d3d11NativeOps) ReadBuffer(buf *d3dTrackedBuffer, offset, size uint64) ([]byte, uint32, error) {
	if buf == nil {
		return nil, 0, errors.New("d3d11: buffer unavailable for readback")
	}
	logical := d3dBufferLogicalSize(buf)
	if size == 0 && offset <= logical {
		size = logical - offset
	}
	if offset > logical || size > logical-offset {
		return nil, 0, errors.New("d3d11: ReadBuffer range out of bounds")
	}
	if size == 0 {
		return []byte{}, 0, nil
	}
	h, ok := buf.handle.(*d3d11BufferHandle)
	if !ok || h == nil {
		return nil, 0, errors.New("d3d11: buffer handle unavailable for readback")
	}
	if h.buf == nil {
		// Uniform-only buffers cannot be copied with CopySubresourceRegion; read from CPU shadow.
		if offset+size > uint64(len(buf.cbShadow)) {
			return nil, 0, errors.New("d3d11: ReadBuffer range out of bounds")
		}
		return slices.Clone(buf.cbShadow[offset : offset+size]), 0, nil
	}
	g, ctx, err := n.getDevices()
	if err != nil {
		return nil, 0, err
	}
	defer ctx.release()
	return d3dReadBufferRegion(g.d3d, ctx, h.buf, offset, size)
}

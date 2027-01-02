package glgpu

import (
	"encoding/binary"
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
)

// OpenGL 4.3 Core / OpenGL ES 3.1 compute constants.
const (
	gpuGLComputeShader          = 0x91B9
	gpuGLShaderStorageBuffer    = 0x90D2
	gpuGLDispatchIndirectBuffer = 0x90EE
	gpuGLMapReadBit             = 0x0001

	// Image load/store access modes.
	gpuGLReadOnly  = 0x88B8
	gpuGLWriteOnly = 0x88B9
	gpuGLReadWrite = 0x88BA

	// Memory barrier bits valid in both OpenGL 4.3 Core and OpenGL ES 3.1.
	gpuGLVertexAttribArrayBarrierBit = 0x00000001
	gpuGLElementArrayBarrierBit      = 0x00000002
	gpuGLUniformBarrierBit           = 0x00000004
	gpuGLTextureFetchBarrierBit      = 0x00000008
	gpuGLShaderImageAccessBarrierBit = 0x00000020
	gpuGLCommandBarrierBit           = 0x00000040
	gpuGLPixelBufferBarrierBit       = 0x00000080
	gpuGLTextureUpdateBarrierBit     = 0x00000100
	gpuGLBufferUpdateBarrierBit      = 0x00000200
	gpuGLFramebufferBarrierBit       = 0x00000400
	gpuGLShaderStorageBarrierBit     = 0x00002000

	gpuGLComputeDispatchBarriers = gpuGLShaderStorageBarrierBit |
		gpuGLShaderImageAccessBarrierBit |
		gpuGLCommandBarrierBit |
		gpuGLTextureFetchBarrierBit |
		gpuGLUniformBarrierBit

	gpuGLComputeAllBarriers = gpuGLVertexAttribArrayBarrierBit |
		gpuGLElementArrayBarrierBit |
		gpuGLUniformBarrierBit |
		gpuGLTextureFetchBarrierBit |
		gpuGLShaderImageAccessBarrierBit |
		gpuGLCommandBarrierBit |
		gpuGLPixelBufferBarrierBit |
		gpuGLTextureUpdateBarrierBit |
		gpuGLBufferUpdateBarrierBit |
		gpuGLFramebufferBarrierBit |
		gpuGLShaderStorageBarrierBit

	// Compute capability queries.
	gpuGLMaxComputeShaderStorageBlocks  = 0x90DB
	gpuGLMaxCombinedShaderStorageBlocks = 0x90DC
	gpuGLMaxShaderStorageBlockSize      = 0x90DE
	gpuGLShaderStorageBufferOffsetAlign = 0x90DF
	gpuGLMaxComputeWorkGroupInvocations = 0x90EB
	gpuGLMaxComputeImageUniforms        = 0x91BD
	gpuGLMaxComputeWorkGroupCount       = 0x91BE
	gpuGLMaxComputeWorkGroupSize        = 0x91BF
	gpuGLMaxImageUnits                  = 0x8F38
)

// glComputeAPI is optionally implemented by glAPI providers that expose OpenGL 4.3+ or OpenGL ES 3.1+ compute shaders, storage buffers, image load/store, memory barriers, and buffer readback mapping.
type glComputeAPI interface {
	SupportsCompute() bool
	DispatchCompute(x, y, z uint32)
	DispatchComputeIndirect(offset uintptr)
	MemoryBarrier(barriers uint32)
	BindImageTexture(unit, texture uint32, level int32, layered bool, layer int32, access, format uint32)
	TexStorage2D(target uint32, levels int32, internalFormat uint32, width, height int32)
	TexStorage3D(target uint32, levels int32, internalFormat uint32, width, height, depth int32)
	glBufferMapper
	GetIntegeri_v(target, index uint32) int32
	GetInteger64v(pname uint32) int64
}

// glBufferMapper is implemented by glAPI providers that read a bound buffer back, which OpenGL and OpenGL ES do from 3.0 on.
type glBufferMapper interface {
	MapBufferRangeRead(target uint32, offset, length int) ([]byte, bool)
}

type glStorageBufferSlot struct {
	Group     uint32
	Binding   uint32
	BlockName string
	Slot      uint32
	ReadOnly  bool
}

type glStorageImageSlot struct {
	Group   uint32
	Binding uint32
	Name    string
	Slot    uint32
	Access  shaderir.StorageAccess
}

type glGPUComputePipeline struct {
	prog           uint32
	desc           driver.GPUComputePipelineDesc
	uniformBlocks  []glUniformBlockSlot
	storageBuffers []glStorageBufferSlot
	storageImages  []glStorageImageSlot
	samplerPairs   []glSamplerPair
}

func programUsesStorage(p *shaderir.Program) bool {
	if p == nil {
		return false
	}
	for _, b := range p.Bindings {
		switch b.Kind {
		case shaderir.BindingStorageBufferRead, shaderir.BindingStorageBufferReadWrite, shaderir.BindingStorageTexture:
			return true
		}
	}
	return false
}

// probeGLComputeFeatures populates compute capability flags and driver-reported limits when gl implements glComputeAPI on an OpenGL 4.3+ or OpenGL ES 3.1+ context.
func probeGLComputeFeatures(gl glAPI, compute glComputeAPI, lim driver.GPULimits, feat driver.GPUFeatures) (driver.GPULimits, driver.GPUFeatures, glComputeAPI) {
	if gl == nil || compute == nil || !compute.SupportsCompute() {
		return lim, feat, nil
	}
	feat.Compute = true
	feat.StorageBuffers = true
	feat.StorageTextures = gl.GetIntegerv(gpuGLMaxComputeImageUniforms) > 0 && gl.GetIntegerv(gpuGLMaxImageUnits) > 0
	feat.StorageSubresources = feat.StorageTextures

	const maxGLBufferSize = uint64(1<<31 - 4)
	if maxSSBO := compute.GetInteger64v(gpuGLMaxShaderStorageBlockSize); maxSSBO > 0 {
		ssboLimit := min(uint64(maxSSBO), maxGLBufferSize)
		lim.MaxStorageBufferBindingSize = ssboLimit
		if ssboLimit > lim.MaxBufferSize {
			lim.MaxBufferSize = ssboLimit
		}
	}
	if ssboAlign := gl.GetIntegerv(gpuGLShaderStorageBufferOffsetAlign); ssboAlign > 0 && uint32(ssboAlign) > lim.MinUniformBufferAlignment {
		lim.MinUniformBufferAlignment = uint32(ssboAlign)
	}
	if sx := compute.GetIntegeri_v(gpuGLMaxComputeWorkGroupSize, 0); sx > 0 {
		lim.MaxComputeWorkgroupSizeX = uint32(sx)
	}
	if sy := compute.GetIntegeri_v(gpuGLMaxComputeWorkGroupSize, 1); sy > 0 {
		lim.MaxComputeWorkgroupSizeY = uint32(sy)
	}
	if sz := compute.GetIntegeri_v(gpuGLMaxComputeWorkGroupSize, 2); sz > 0 {
		lim.MaxComputeWorkgroupSizeZ = uint32(sz)
	}
	if inv := gl.GetIntegerv(gpuGLMaxComputeWorkGroupInvocations); inv > 0 {
		lim.MaxComputeInvocationsPerGroup = uint32(inv)
	}
	cx := compute.GetIntegeri_v(gpuGLMaxComputeWorkGroupCount, 0)
	cy := compute.GetIntegeri_v(gpuGLMaxComputeWorkGroupCount, 1)
	cz := compute.GetIntegeri_v(gpuGLMaxComputeWorkGroupCount, 2)
	if cx > 0 && cy > 0 && cz > 0 {
		lim.MaxComputeWorkgroupsPerDim = uint32(min(cx, cy, cz))
	}
	return lim, feat, compute
}

func (c *glGPUContext) flushComputeBarrier() {
	if !c.computeDirty || c.compute == nil {
		return
	}
	c.compute.MemoryBarrier(gpuGLComputeAllBarriers)
	c.computeDirty = false
}

func (c *glGPUContext) flushComputeDispatchBarrier() {
	if !c.computeDirty || c.compute == nil {
		return
	}
	c.compute.MemoryBarrier(gpuGLComputeDispatchBarriers)
	c.computeDirty = false
}

func (c *glGPUContext) computePipelineConfig(wantPrecise bool) (glsl.GLSLVersion, glsl.PipelineOptions, string) {
	if c.es {
		if wantPrecise {
			if c.glMajor > 3 || (c.glMajor == 3 && c.glMinor >= 2) {
				return glsl.GLSLVersionES320, glsl.PipelineOptions{PreciseMath: true}, "gles320_precise_compute_progbin"
			}
			if c.preciseExt == "GL_EXT_gpu_shader5" || c.preciseExt == "GL_OES_gpu_shader5" {
				return glsl.GLSLVersionES310, glsl.PipelineOptions{PreciseMath: true, PreciseExtension: c.preciseExt}, "gles310_precise_compute_progbin"
			}
		}
		return glsl.GLSLVersionES310, glsl.PipelineOptions{}, "gles310_compute_progbin"
	}
	if wantPrecise {
		return glsl.GLSLVersion430, glsl.PipelineOptions{PreciseMath: true}, "gl430_precise_compute_progbin"
	}
	return glsl.GLSLVersion430, glsl.PipelineOptions{}, "gl430_compute_progbin"
}

func (c *glGPUContext) createComputePipeline(id driver.GPUID, desc *driver.GPUComputePipelineDesc) *glGPUError {
	if !c.features.Compute || c.compute == nil {
		return &glGPUError{code: driver.GPUErrorUnsupported, message: "compute pipelines require OpenGL 4.3 or OpenGL ES 3.1"}
	}
	if desc == nil || desc.Compute.IR == nil || desc.Compute.IR.ComputeFunc.Block == nil {
		return &glGPUError{code: driver.GPUErrorInvalidDescriptor, message: "compute pipeline missing compute shader IR"}
	}
	ver, opts, binBackend := c.computePipelineConfig(desc.PreciseMath)
	var (
		compiled glsl.PipelineSource
		err      error
	)
	if opts.PreciseMath {
		compiled, err = glsl.CompilePipelineWithOptions(desc.Compute.IR, ver, opts)
	} else {
		compiled, err = glslCompilePipeline(desc.Compute.IR, ver)
	}
	if err != nil {
		return &glGPUError{code: driver.GPUErrorShaderCompile, message: err.Error()}
	}
	if compiled.ComputeSource == "" {
		return &glGPUError{code: driver.GPUErrorShaderCompile, message: "empty compute shader source"}
	}

	blobCache := desc.BlobCache
	blobKey := desc.CacheKey
	if (blobCache == nil || blobKey == "") && c.defaultBlobCache != nil {
		blobCache = c.defaultBlobCache
		blobKey = sourceBlobCacheKey(binBackend, compiled.ComputeSource)
	}
	var (
		prog         uint32
		binAPI       glProgramBinaryAPI
		canProgBin   bool
		loadedBinary bool
	)
	if blobCache != nil && blobKey != "" {
		if api, ok := c.gl.(glProgramBinaryAPI); ok && api.SupportsProgramBinary() {
			binAPI = api
			canProgBin = true
			if raw, hit := blobCache.GetBackendBlob(blobKey, binBackend); hit && len(raw) > 4 {
				binFmt := binary.LittleEndian.Uint32(raw[:4])
				cand := c.gl.CreateProgram()
				binAPI.ProgramBinary(cand, binFmt, raw[4:])
				if c.gl.GetProgramiv(cand, gpuGLLinkStatus) != 0 {
					prog = cand
					loadedBinary = true
				} else {
					c.gl.DeleteProgram(cand)
				}
			}
		}
	}

	if prog == 0 {
		sh := c.gl.CreateShader(gpuGLComputeShader)
		c.gl.ShaderSource(sh, compiled.ComputeSource)
		c.gl.CompileShader(sh)
		if c.gl.GetShaderiv(sh, gpuGLCompileStatus) == 0 {
			info := c.gl.GetShaderInfoLog(sh)
			c.gl.DeleteShader(sh)
			return &glGPUError{code: driver.GPUErrorShaderCompile, message: fmt.Sprintf("compute shader compile failed: %s", info)}
		}
		prog = c.gl.CreateProgram()
		if canProgBin {
			binAPI.ProgramBinaryHint(prog)
		}
		c.gl.AttachShader(prog, sh)
		c.gl.LinkProgram(prog)
		c.gl.DeleteShader(sh)
		if c.gl.GetProgramiv(prog, gpuGLLinkStatus) == 0 {
			info := c.gl.GetProgramInfoLog(prog)
			c.gl.DeleteProgram(prog)
			return &glGPUError{code: driver.GPUErrorShaderCompile, message: fmt.Sprintf("compute program link failed: %s", info)}
		}
		if canProgBin && !loadedBinary {
			if binFmt, data, ok := binAPI.GetProgramBinary(prog); ok && len(data) > 0 {
				payload := make([]byte, 4+len(data))
				binary.LittleEndian.PutUint32(payload[:4], binFmt)
				copy(payload[4:], data)
				_ = blobCache.PutBackendBlob(blobKey, binBackend, payload)
			}
		}
	}

	c.gl.UseProgram(prog)
	for _, ub := range compiled.UniformBlocks {
		if idx := c.gl.GetUniformBlockIndex(prog, ub.BlockName); idx != gpuGLInvalidIndex {
			c.gl.UniformBlockBinding(prog, idx, ub.Slot)
		}
	}
	for _, sp := range compiled.SamplerPairs {
		if loc := c.gl.GetUniformLocation(prog, sp.Name); loc >= 0 {
			c.gl.Uniform1i(loc, int32(sp.Unit))
		}
	}
	c.gl.UseProgram(0)

	if old, exists := c.computePipelines[id]; exists && old.prog != 0 {
		c.gl.DeleteProgram(old.prog)
	}
	blocks := make([]glUniformBlockSlot, len(compiled.UniformBlocks))
	for i, b := range compiled.UniformBlocks {
		blocks[i] = glUniformBlockSlot{b.Group, b.Binding, b.BlockName, b.Slot}
	}
	ssbos := make([]glStorageBufferSlot, len(compiled.StorageBuffers))
	for i, sb := range compiled.StorageBuffers {
		ssbos[i] = glStorageBufferSlot{sb.Group, sb.Binding, sb.BlockName, sb.Slot, sb.ReadOnly}
	}
	imgs := make([]glStorageImageSlot, len(compiled.StorageImages))
	for i, si := range compiled.StorageImages {
		imgs[i] = glStorageImageSlot{si.Group, si.Binding, si.Name, si.Slot, si.Access}
	}
	pairs := make([]glSamplerPair, len(compiled.SamplerPairs))
	for i, sp := range compiled.SamplerPairs {
		pairs[i] = glSamplerPair{sp.Name, sp.Unit, sp.TextureGroup, sp.TextureBinding, sp.SamplerGroup, sp.SamplerBinding, sp.HasSampler}
	}
	c.computePipelines[id] = &glGPUComputePipeline{
		prog:           prog,
		desc:           *desc,
		uniformBlocks:  blocks,
		storageBuffers: ssbos,
		storageImages:  imgs,
		samplerPairs:   pairs,
	}
	return nil
}

func (c *glGPUContext) bindUniformBlocks(blocks []glUniformBlockSlot, bindGroups map[uint32]driver.GPUID, dynamicOffsets map[uint32][]uint32) {
	for _, ub := range blocks {
		bgID, ok := bindGroups[ub.Group]
		if !ok {
			continue
		}
		bg, ok := c.bindGroups[bgID]
		if !ok {
			continue
		}
		entry, ok := bg.entries[ub.Binding]
		if !ok || entry.Buffer == 0 {
			continue
		}
		buf, ok := c.buffers[entry.Buffer]
		if !ok {
			continue
		}
		dynOff := c.dynamicOffsetFor(bg, ub.Binding, dynamicOffsets[ub.Group])
		offset := entry.Offset + dynOff
		size := entry.Size
		if size == 0 && offset < buf.size {
			size = buf.size - offset
		}
		if offset == 0 && size == buf.size {
			c.gl.BindBufferBase(gpuGLUniformBuffer, ub.Slot, buf.glID)
		} else if offset < buf.size && size > 0 {
			if offset+size > buf.size {
				size = buf.size - offset
			}
			bindSize := size
			if padded := (bindSize + 15) &^ 15; padded > bindSize && offset+padded <= buf.allocSize {
				bindSize = padded
			}
			c.gl.BindBufferRange(gpuGLUniformBuffer, ub.Slot, buf.glID, int(offset), int(bindSize))
		}
	}
}

func (c *glGPUContext) bindStorageBuffers(ssbos []glStorageBufferSlot, bindGroups map[uint32]driver.GPUID, dynamicOffsets map[uint32][]uint32) {
	for _, sb := range ssbos {
		bgID, ok := bindGroups[sb.Group]
		if !ok {
			continue
		}
		bg, ok := c.bindGroups[bgID]
		if !ok {
			continue
		}
		entry, ok := bg.entries[sb.Binding]
		if !ok || entry.Buffer == 0 {
			continue
		}
		buf, ok := c.buffers[entry.Buffer]
		if !ok {
			continue
		}
		dynOff := c.dynamicOffsetFor(bg, sb.Binding, dynamicOffsets[sb.Group])
		offset := entry.Offset + dynOff
		size := entry.Size
		if size == 0 && offset < buf.size {
			size = buf.size - offset
		}
		if offset == 0 && size == buf.size && buf.allocSize == buf.size {
			c.gl.BindBufferBase(gpuGLShaderStorageBuffer, sb.Slot, buf.glID)
		} else if offset < buf.size && size > 0 {
			if offset+size > buf.size {
				size = buf.size - offset
			}
			c.gl.BindBufferRange(gpuGLShaderStorageBuffer, sb.Slot, buf.glID, int(offset), int(size))
		}
	}
}

func (c *glGPUContext) bindStorageImages(imgs []glStorageImageSlot, bindGroups map[uint32]driver.GPUID) {
	if c.compute == nil || len(imgs) == 0 {
		return
	}
	for _, si := range imgs {
		bgID, ok := bindGroups[si.Group]
		if !ok {
			continue
		}
		bg, ok := c.bindGroups[bgID]
		if !ok {
			continue
		}
		entry, ok := bg.entries[si.Binding]
		if !ok || entry.Texture == 0 {
			continue
		}
		tex, ok := c.textures[entry.Texture]
		if !ok || tex.isRB {
			continue
		}
		access := uint32(gpuGLReadWrite)
		switch si.Access {
		case shaderir.StorageAccessRead:
			access = gpuGLReadOnly
		case shaderir.StorageAccessWrite:
			access = gpuGLWriteOnly
		}
		// The entry's mip level binds; a 3D texture binds layered so the shader addresses every depth slice, and an array or cube texture binds the one layer the entry names.
		c.compute.BindImageTexture(si.Slot, tex.glID, int32(entry.MipLevel), tex.dim == driver.GPUDim3D, int32(entry.ArrayLayer), access, tex.internalFmt)
	}
}

func (c *glGPUContext) bindSamplerPairs(pairs []glSamplerPair, bindGroups map[uint32]driver.GPUID) {
	for _, sp := range pairs {
		c.gl.ActiveTexture(gpuGLTexture0 + sp.Unit)
		var tex *glGPUTexture
		if bgID, ok := bindGroups[sp.TextureGroup]; ok {
			if bg, ok := c.bindGroups[bgID]; ok {
				if entry, ok := bg.entries[sp.TextureBinding]; ok && entry.Texture != 0 {
					tex = c.textures[entry.Texture]
				}
			}
		}
		if tex != nil && !tex.isRB {
			c.gl.BindTexture(tex.target, tex.glID)
		} else {
			c.gl.BindTexture(gpuGLTexture2D, 0)
		}
		var samp *glGPUSampler
		if sp.HasSampler {
			if bgID, ok := bindGroups[sp.SamplerGroup]; ok {
				if bg, ok := c.bindGroups[bgID]; ok {
					if entry, ok := bg.entries[sp.SamplerBinding]; ok && entry.Sampler != 0 {
						samp = c.samplers[entry.Sampler]
					}
				}
			}
		}
		if samp != nil {
			c.gl.BindSampler(sp.Unit, samp.glID)
		} else {
			c.gl.BindSampler(sp.Unit, 0)
		}
	}
}

func (c *glGPUContext) execComputePass(pass driver.GPUPass) *glGPUError {
	if !c.features.Compute || c.compute == nil {
		return &glGPUError{code: driver.GPUErrorUnsupported, message: "compute passes require OpenGL 4.3 or OpenGL ES 3.1"}
	}
	var (
		pipe           *glGPUComputePipeline
		bindGroups     = map[uint32]driver.GPUID{}
		dynamicOffsets = map[uint32][]uint32{}
		dirty          bool
	)
	prepare := func() *glGPUError {
		if pipe == nil {
			return &glGPUError{code: driver.GPUErrorInvalidDescriptor, message: "a compute pass dispatches without a compute pipeline"}
		}
		c.flushComputeDispatchBarrier()
		if !dirty {
			return nil
		}
		dirty = false
		c.bindUniformBlocks(pipe.uniformBlocks, bindGroups, dynamicOffsets)
		c.bindStorageBuffers(pipe.storageBuffers, bindGroups, dynamicOffsets)
		c.bindStorageImages(pipe.storageImages, bindGroups)
		c.bindSamplerPairs(pipe.samplerPairs, bindGroups)
		return nil
	}

	for _, cmd := range pass.Commands {
		switch cmd.Kind {
		case driver.GPUCmdSetComputePipeline:
			p, ok := c.computePipelines[cmd.ID]
			if !ok {
				return &glGPUError{code: driver.GPUErrorInvalidDescriptor, message: fmt.Sprintf("unknown compute pipeline %d", cmd.ID)}
			}
			if pipe != p {
				pipe = p
				c.gl.UseProgram(p.prog)
				dirty = true
			}
		case driver.GPUCmdSetBindGroup:
			if c.bindGroups[cmd.ID] == nil {
				return &glGPUError{code: driver.GPUErrorInvalidDescriptor, message: fmt.Sprintf("unknown bind group %d", cmd.ID)}
			}
			bindGroups[cmd.Slot] = cmd.ID
			dynamicOffsets[cmd.Slot] = cmd.DynamicOffsets
			dirty = true
		case driver.GPUCmdDispatch:
			if err := prepare(); err != nil {
				return err
			}
			if cmd.U0 == 0 || cmd.U1 == 0 || cmd.U2 == 0 {
				continue
			}
			c.compute.DispatchCompute(cmd.U0, cmd.U1, cmd.U2)
			c.computeDirty = true
		case driver.GPUCmdDispatchIndirect:
			if err := prepare(); err != nil {
				return err
			}
			ib, ok := c.buffers[cmd.ID]
			if !ok {
				return &glGPUError{code: driver.GPUErrorInvalidDescriptor, message: fmt.Sprintf("unknown indirect dispatch buffer %d", cmd.ID)}
			}
			if cmd.Offset%4 != 0 || cmd.Offset > ib.size || ib.size-cmd.Offset < 12 {
				return &glGPUError{code: driver.GPUErrorInvalidDescriptor, message: fmt.Sprintf("indirect dispatch offset %d exceeds buffer %d length %d", cmd.Offset, cmd.ID, ib.size)}
			}
			c.gl.BindBuffer(gpuGLDispatchIndirectBuffer, ib.glID)
			c.compute.DispatchComputeIndirect(uintptr(cmd.Offset))
			c.gl.BindBuffer(gpuGLDispatchIndirectBuffer, 0)
			c.computeDirty = true
		}
	}
	return nil
}

func (c *glGPUContext) execReadBuffer(op driver.GPUResourceOp) glGPUReadback {
	if !c.features.Compute || c.compute == nil {
		return glGPUReadback{id: op.ReadbackID, errMsg: "buffer readback requires OpenGL 4.3 or OpenGL ES 3.1"}
	}
	b, ok := c.buffers[op.ID]
	if !ok {
		return glGPUReadback{id: op.ReadbackID, errMsg: fmt.Sprintf("unknown buffer %d", op.ID)}
	}
	n := op.ReadbackSize
	if n == 0 && op.Offset <= b.size {
		n = b.size - op.Offset
	}
	if op.Offset > b.size || n > b.size-op.Offset {
		return glGPUReadback{id: op.ReadbackID, errMsg: "buffer readback range out of bounds"}
	}
	if n == 0 {
		return glGPUReadback{id: op.ReadbackID}
	}
	c.flushComputeBarrier()
	c.gl.BindBuffer(gpuGLCopyReadBuffer, b.glID)
	data, mapped := c.compute.MapBufferRangeRead(gpuGLCopyReadBuffer, int(op.Offset), int(n))
	c.gl.BindBuffer(gpuGLCopyReadBuffer, 0)
	if !mapped {
		return glGPUReadback{id: op.ReadbackID, errMsg: "OpenGL could not map buffer for readback"}
	}
	return glGPUReadback{id: op.ReadbackID, pixels: data}
}

//go:build !nsgo_noshader && (linux || windows || (js && wasm) || nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import (
	"fmt"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
)

func programNeedsGLSLComputeVersion(p *shaderir.Program) bool {
	if p == nil {
		return false
	}
	if p.ComputeFunc.Block != nil || len(p.Workgroups) > 0 {
		return true
	}
	for _, b := range p.Bindings {
		switch b.Kind {
		case shaderir.BindingStorageBufferRead, shaderir.BindingStorageBufferReadWrite, shaderir.BindingStorageTexture:
			return true
		}
	}
	return false
}

func compileGLSLStages(vs, fs *shaderir.Program, version glsl.GLSLVersion) (glsl.PipelineSource, error) {
	if fs == nil || vs == nil || vs == fs {
		prog := vs
		if prog == nil {
			prog = fs
		}
		src, err := glsl.CompilePipeline(prog, version)
		if err != nil {
			return glsl.PipelineSource{}, err
		}
		if fs == nil {
			src.FragmentSource = ""
		}
		return src, nil
	}
	vSrc, err := glsl.CompilePipeline(vs, version)
	if err != nil {
		return glsl.PipelineSource{}, fmt.Errorf("vertex: %w", err)
	}
	fSrc, err := glsl.CompilePipeline(fs, version)
	if err != nil {
		return glsl.PipelineSource{}, fmt.Errorf("fragment: %w", err)
	}
	out := glsl.PipelineSource{
		VertexSource:   vSrc.VertexSource,
		FragmentSource: fSrc.FragmentSource,
	}
	seenUB := map[string]bool{}
	var nextSlot uint32
	for _, ub := range append(slices.Clone(vSrc.UniformBlocks), fSrc.UniformBlocks...) {
		key := fmt.Sprintf("%d:%d:%s", ub.Group, ub.Binding, ub.BlockName)
		if seenUB[key] {
			continue
		}
		seenUB[key] = true
		ub.Slot = nextSlot
		nextSlot++
		out.UniformBlocks = append(out.UniformBlocks, ub)
	}
	seenSP := map[string]bool{}
	var nextUnit uint32
	for _, sp := range append(slices.Clone(vSrc.SamplerPairs), fSrc.SamplerPairs...) {
		if seenSP[sp.Name] {
			continue
		}
		seenSP[sp.Name] = true
		sp.Unit = nextUnit
		nextUnit++
		out.SamplerPairs = append(out.SamplerPairs, sp)
	}
	seenSB := map[string]bool{}
	for _, sb := range append(slices.Clone(vSrc.StorageBuffers), fSrc.StorageBuffers...) {
		key := fmt.Sprintf("%d:%d:%s", sb.Group, sb.Binding, sb.BlockName)
		if seenSB[key] {
			continue
		}
		seenSB[key] = true
		out.StorageBuffers = append(out.StorageBuffers, sb)
	}
	seenSI := map[string]bool{}
	for _, si := range append(slices.Clone(vSrc.StorageImages), fSrc.StorageImages...) {
		key := fmt.Sprintf("%d:%d:%s", si.Group, si.Binding, si.Name)
		if seenSI[key] {
			continue
		}
		seenSI[key] = true
		out.StorageImages = append(out.StorageImages, si)
	}
	return out, nil
}

func convertGLSLUniformBlocks(in []glsl.UniformBlockSlot) []driver.GPUPipelineUniformBlock {
	if len(in) == 0 {
		return nil
	}
	out := make([]driver.GPUPipelineUniformBlock, len(in))
	for i, u := range in {
		out[i] = driver.GPUPipelineUniformBlock{
			Group:     u.Group,
			Binding:   u.Binding,
			BlockName: u.BlockName,
			Slot:      u.Slot,
		}
	}
	return out
}

func convertGLSLStorageBuffers(in []glsl.StorageBufferSlot) []driver.GPUPipelineStorageBuffer {
	if len(in) == 0 {
		return nil
	}
	out := make([]driver.GPUPipelineStorageBuffer, len(in))
	for i, sb := range in {
		out[i] = driver.GPUPipelineStorageBuffer{
			Group:     sb.Group,
			Binding:   sb.Binding,
			BlockName: sb.BlockName,
			Slot:      sb.Slot,
			ReadOnly:  sb.ReadOnly,
		}
	}
	return out
}

func convertGLSLStorageImages(in []glsl.StorageImageSlot) []driver.GPUPipelineStorageImage {
	if len(in) == 0 {
		return nil
	}
	out := make([]driver.GPUPipelineStorageImage, len(in))
	for i, si := range in {
		out[i] = driver.GPUPipelineStorageImage{
			Group:   si.Group,
			Binding: si.Binding,
			Name:    si.Name,
			Slot:    si.Slot,
			Access:  uint8(si.Access),
		}
	}
	return out
}

func convertGLSLSamplerPairs(in []glsl.SamplerPair) []driver.GPUPipelineSamplerPair {
	if len(in) == 0 {
		return nil
	}
	out := make([]driver.GPUPipelineSamplerPair, len(in))
	for i, sp := range in {
		out[i] = driver.GPUPipelineSamplerPair{
			Name:           sp.Name,
			Unit:           sp.Unit,
			TextureGroup:   sp.TextureGroup,
			TextureBinding: sp.TextureBinding,
			SamplerGroup:   sp.SamplerGroup,
			SamplerBinding: sp.SamplerBinding,
			HasSampler:     sp.HasSampler,
			TextureType:    int(sp.TextureType),
			Comparison:     sp.Comparison,
		}
	}
	return out
}

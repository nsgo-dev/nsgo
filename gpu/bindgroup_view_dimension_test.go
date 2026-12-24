package gpu_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
)

// wantDescriptorError fails t unless err is ErrInvalidDescriptor with a message holding every part of want.
func wantDescriptorError(t *testing.T, err error, want ...string) {
	t.Helper()
	var gerr gpu.Error
	if !errors.As(err, &gerr) || gerr.Code != gpu.ErrInvalidDescriptor {
		t.Fatalf("error = %v, want ErrInvalidDescriptor", err)
	}
	for _, w := range want {
		if !strings.Contains(gerr.Message, w) {
			t.Fatalf("error %q does not name %q", gerr.Message, w)
		}
	}
}

// A texture binding that declares a ViewDimension takes only textures of that dimension, so a 2D, 2D array, cube or 3D texture in another's slot fails in CreateBindGroup with the same error on the software GPU and the host's hardware one (#5461).
func TestCreateBindGroupChecksTextureViewDimension(t *testing.T) {
	forEachComputeTarget(t, 4, 4, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		descs := map[gpu.TextureViewDimension]gpu.TextureDesc{
			gpu.ViewDim2D:      {Label: "flat", Dimension: gpu.Dim2D},
			gpu.ViewDim2DArray: {Label: "layers", Dimension: gpu.Dim2DArray, Layers: 2},
			gpu.ViewDimCube:    {Label: "sky", Dimension: gpu.DimCube},
		}
		if dev.SupportsTexture3D() {
			descs[gpu.ViewDim3D] = gpu.TextureDesc{Label: "volume", Dimension: gpu.Dim3D, Depth: 2}
		}
		textures := map[gpu.TextureViewDimension]*gpu.Texture{}
		for dim, desc := range descs {
			desc.Width, desc.Height, desc.Format, desc.Usage = 4, 4, gpu.FormatRGBA8Unorm, gpu.TextureSampled
			tex, err := dev.CreateTexture(nil, desc)
			if err != nil {
				t.Fatalf("CreateTexture %s: %v", dim, err)
			}
			defer tex.Close()
			textures[dim] = tex
		}
		for declared := range textures {
			layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
				{Binding: 3, Visibility: gpu.StageFragment, Type: gpu.BindingTexture, ViewDimension: declared},
			})
			if err != nil {
				t.Fatalf("CreateBindGroupLayout %s: %v", declared, err)
			}
			for got, tex := range textures {
				_, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 3, Texture: tex}})
				if got == declared {
					if err != nil {
						t.Errorf("%s binding refused a %s texture: %v", declared, got, err)
					}
					continue
				}
				wantDescriptorError(t, err, "binding 3", "declares a "+declared.String(), fmt.Sprintf("%q is %s", tex.Desc().Label, got))
			}
		}

		// An entry without a ViewDimension still takes a texture of any dimension.
		anyLayout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingTexture}})
		if err != nil {
			t.Fatalf("CreateBindGroupLayout: %v", err)
		}
		for got, tex := range textures {
			if _, err := dev.CreateBindGroup(nil, anyLayout, []gpu.BindGroupEntry{{Binding: 0, Texture: tex}}); err != nil {
				t.Errorf("undeclared binding refused a %s texture: %v", got, err)
			}
		}
	})
}

// A storage texture binding that declares ViewDim2D or ViewDim3D refuses a storage texture of the other dimension (#5461).
func TestCreateBindGroupChecksStorageTextureViewDimension(t *testing.T) {
	forEachComputeTarget(t, 4, 4, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		if !dev.SupportsTexture3D() || !dev.Capabilities().Features.StorageTextures {
			t.Skipf("%s has no 3D or storage textures", ct.name)
		}
		flat, err := dev.CreateTexture(nil, gpu.TextureDesc{Label: "flat", Width: 4, Height: 4, Format: gpu.FormatRGBA16Float, Usage: gpu.TextureStorageBinding})
		if err != nil {
			t.Fatalf("CreateTexture 2D storage: %v", err)
		}
		defer flat.Close()
		vol, err := dev.CreateTexture(nil, gpu.TextureDesc{Label: "volume", Dimension: gpu.Dim3D, Width: 4, Height: 4, Depth: 2, Format: gpu.FormatRGBA16Float, Usage: gpu.TextureStorageBinding})
		if err != nil {
			t.Fatalf("CreateTexture 3D storage: %v", err)
		}
		defer vol.Close()
		for _, tc := range []struct {
			declared gpu.TextureViewDimension
			ok, bad  *gpu.Texture
		}{
			{gpu.ViewDim2D, flat, vol},
			{gpu.ViewDim3D, vol, flat},
		} {
			layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
				{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingStorageTexture, ViewDimension: tc.declared},
			})
			if err != nil {
				t.Fatalf("CreateBindGroupLayout %s: %v", tc.declared, err)
			}
			if _, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Texture: tc.ok}}); err != nil {
				t.Errorf("%s storage binding refused %q: %v", tc.declared, tc.ok.Desc().Label, err)
			}
			_, err = dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Texture: tc.bad}})
			wantDescriptorError(t, err, "binding 0", "declares a "+tc.declared.String(), fmt.Sprintf("%q", tc.bad.Desc().Label))
		}
	})
}

// CreateBindGroupLayout refuses a ViewDimension on a binding that holds no texture, or one out of range (#5461).
func TestCreateBindGroupLayoutValidatesViewDimension(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(4, 4, gpu.FormatUndefined)
	t.Cleanup(sr.Close)
	dev := sr.Device()
	_, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Binding: 1, Type: gpu.BindingUniform, ViewDimension: gpu.ViewDim2D}})
	wantDescriptorError(t, err, "binding 1", "ViewDimension")
	_, err = dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Binding: 2, Type: gpu.BindingTexture, ViewDimension: gpu.ViewDim3D + 1}})
	wantDescriptorError(t, err, "binding 2", "invalid ViewDimension")
}

// A pipeline whose shader declares a texture type of another dimension than its layout's ViewDimension fails to create, so a declared dimension always matches the shader (#5461).
func TestPipelineChecksLayoutViewDimension(t *testing.T) {
	forEachComputeTarget(t, 4, 4, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		mod := gpu.MustCompileWGSL(`
@group(0) @binding(0) var tex: texture_2d_array<f32>;
@group(0) @binding(1) var samp: sampler;
@vertex fn vs(@builtin(vertex_index) i: u32) -> @builtin(position) vec4f {
  let points = array<vec2f, 3>(vec2f(-1, -1), vec2f(3, -1), vec2f(-1, 3));
  return vec4f(points[i], 0, 1);
}
@fragment fn fs(@builtin(position) p: vec4f) -> @location(0) vec4f {
  return textureSampleLevel(tex, samp, p.xy / 4.0, 0, 0.0);
}
`)
		for _, tc := range []struct {
			declared gpu.TextureViewDimension
			ok       bool
		}{
			{gpu.ViewDimAny, true},
			{gpu.ViewDim2DArray, true},
			{gpu.ViewDim2D, false},
			{gpu.ViewDimCube, false},
		} {
			layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
				{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingTexture, ViewDimension: tc.declared},
				{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingSampler},
			})
			if err != nil {
				t.Fatalf("CreateBindGroupLayout %s: %v", tc.declared, err)
			}
			pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
				Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs"},
				Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs"},
				Layouts:  []*gpu.BindGroupLayout{layout},
				Targets:  []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
			})
			if tc.ok {
				if err != nil {
					t.Fatalf("CreatePipeline with %s layout: %v", tc.declared, err)
				}
				pipe.Close()
				continue
			}
			wantDescriptorError(t, err, "@group(0) @binding(0)", "2D array texture in the shader", "declares "+tc.declared.String())
		}

		if !dev.SupportsTexture3D() || !dev.Capabilities().Features.StorageTextures {
			return
		}
		cmod := gpu.MustCompileWGSL(`
@group(0) @binding(0) var vol: texture_storage_3d<rgba16float, write>;
@compute @workgroup_size(1) fn fill(@builtin(global_invocation_id) gid: vec3<u32>) {
  textureStore(vol, vec3<i32>(gid), vec4<f32>(1.0));
}
`)
		for _, tc := range []struct {
			declared gpu.TextureViewDimension
			ok       bool
		}{
			{gpu.ViewDim3D, true},
			{gpu.ViewDim2D, false},
		} {
			layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
				{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingStorageTexture, ViewDimension: tc.declared},
			})
			if err != nil {
				t.Fatalf("CreateBindGroupLayout %s: %v", tc.declared, err)
			}
			pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
				Compute: gpu.ShaderStage{Module: cmod, EntryPoint: "fill"},
				Layouts: []*gpu.BindGroupLayout{layout},
			})
			if tc.ok {
				if err != nil {
					t.Fatalf("CreateComputePipeline with %s layout: %v", tc.declared, err)
				}
				pipe.Close()
				continue
			}
			wantDescriptorError(t, err, "@group(0) @binding(0)", "3D texture in the shader", "declares 2D")
		}
	})
}

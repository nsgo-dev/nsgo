package gpu_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
)

// nestedContinueWGSL runs, per invocation, an outer loop that continues around an inner loop whose continue sits in nested ifs, the shape Metal's compiler for AMD GPUs gets wrong.
const nestedContinueWGSL = `
@group(0) @binding(0) var<storage, read> cfgs: array<vec4<f32>>;
@group(0) @binding(1) var<storage, read_write> out: array<u32>;

@compute @workgroup_size(64)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	let k = id.x;
	let cfg = cfgs[k];
	let flag = cfg.z > 0.5;
	var i = 0u;
	var n = 0u;
	loop {
		if (i >= 16u) { break; }
		if (i == u32(cfg.x)) { i = u32(cfg.y); continue; }
		i = i + 1u;
		let stop = i + u32(cfg.w);
		loop {
			if (i >= stop) { break; }
			i = i + 1u;
			if (flag) { if (((i + k) & 3u) == 0u) { continue; } }
			n = n + 1u;
		}
	}
	out[k] = n * 256u + i;
}
`

// nestedContinueCPU is nestedContinueWGSL's loop for configuration k.
func nestedContinueCPU(k uint32) uint32 {
	cx, cy, flag, cw := k%6, k%6+2+k/6%3, k/18%2 == 1, k/36%4
	var i, n uint32
	for i < 16 {
		if i == cx {
			i = cy
			continue
		}
		i++
		stop := i + cw
		for i < stop {
			i++
			if flag && (i+k)&3 == 0 {
				continue
			}
			n++
		}
	}
	return n*256 + i
}

// An outer loop that continues keeps going after an inner loop whose continue is nested in ifs ends, on every compute backend (#5650).
func TestComputeNestedLoopContinues(t *testing.T) {
	const count = 256
	mod, err := gpu.CompileWGSL(nestedContinueWGSL)
	if err != nil {
		t.Fatalf("gpu.CompileWGSL: %v", err)
	}
	cfgs := make([]float32, 0, count*4)
	want := make([]uint32, count)
	for k := range uint32(count) {
		cfgs = append(cfgs, float32(k%6), float32(k%6+2+k/6%3), float32(k/18%2), float32(k/36%4))
		want[k] = nestedContinueCPU(k)
	}
	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		in, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage, Data: packFloat32s(cfgs...)})
		if err != nil {
			t.Fatalf("CreateBuffer cfgs: %v", err)
		}
		out, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc, Size: count * 4})
		if err != nil {
			t.Fatalf("CreateBuffer out: %v", err)
		}
		layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
			{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
		})
		if err != nil {
			t.Fatalf("CreateBindGroupLayout: %v", err)
		}
		group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Buffer: in}, {Binding: 1, Buffer: out}})
		if err != nil {
			t.Fatalf("CreateBindGroup: %v", err)
		}
		pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
			Compute: gpu.ShaderStage{Module: mod, EntryPoint: "run"},
			Layouts: []*gpu.BindGroupLayout{layout},
		})
		if err != nil {
			t.Fatalf("CreateComputePipeline: %v", err)
		}
		enc := dev.BeginEncoder()
		pass := enc.BeginComputePass()
		pass.SetPipeline(pipe)
		pass.SetBindGroup(0, group)
		if err := pass.Dispatch(count/64, 1, 1); err != nil {
			t.Fatalf("Dispatch: %v", err)
		}
		pass.End()
		ct.submit(t, enc)
		got := ct.readUint32s(t, out, count)
		wrong := 0
		for k := range got {
			if got[k] != want[k] {
				if wrong < 4 {
					t.Errorf("%s k=%d: got n=%d i=%d, want n=%d i=%d", ct.name, k, got[k]>>8, got[k]&255, want[k]>>8, want[k]&255)
				}
				wrong++
			}
		}
		if wrong > 0 {
			t.Errorf("%s: %d of %d invocations wrong", ct.name, wrong, count)
		}
	})
}

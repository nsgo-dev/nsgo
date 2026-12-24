package gpu_test

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
)

const selectVectorComputeWGSL = `
@group(0) @binding(0) var<storage, read> falses: array<vec4<f32>>;
@group(0) @binding(1) var<storage, read> trues: array<vec4<f32>>;
@group(0) @binding(2) var<storage, read> conds: array<vec4<u32>>;
@group(0) @binding(3) var<storage, read> dirs: array<vec4<f32>>;
@group(0) @binding(4) var<storage, read_write> out: array<vec4<u32>>;

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	let i = id.x;
	let c = conds[i] != vec4<u32>(0u);
	out[i * 4u] = bitcast<vec4<u32>>(select(falses[i], trues[i], c));
	out[i * 4u + 1u] = vec4<u32>(bitcast<vec3<u32>>(select(falses[i].xyz, trues[i].xyz, c.xyz)), 0u);
	out[i * 4u + 2u] = vec4<u32>(bitcast<vec2<u32>>(select(falses[i].zw, trues[i].zw, c.zw)), 0u, 0u);
	// The slab test of a ray/box intersection, whose unselected lane is inf where the direction is 0.
	let dir = dirs[i].xyz;
	let inv = select(vec3<f32>(1e30), vec3<f32>(1.0) / dir, abs(dir) > vec3<f32>(1e-30));
	out[i * 4u + 3u] = vec4<u32>(bitcast<vec3<u32>>(inv), 0u);
}
`

// select over f32 vectors with a bool-vector condition returns exactly the chosen lane on every backend, also when the other lane is inf, NaN or 1e30, which a lowering to mix turns into NaN or 0 (#5629).
func TestComputeSelectFloatVectorChoosesLanes(t *testing.T) {
	inf := float32(math.Inf(1))
	nan := float32(math.NaN())
	cases := []struct {
		falses, trues [4]float32
		conds         [4]bool
		dir           [3]float32
	}{
		{[4]float32{1e30, 1e30, 1e30, 1e30}, [4]float32{inf, -inf, 2.5, -7}, [4]bool{false, false, true, true}, [3]float32{0, 0, -1}},
		{[4]float32{inf, -inf, nan, 1e30}, [4]float32{3, -4, 5, inf}, [4]bool{true, true, true, true}, [3]float32{0.13, -0.07, -1}},
		{[4]float32{0.5, -1e30, nan, inf}, [4]float32{nan, inf, nan, -0.25}, [4]bool{false, false, false, true}, [3]float32{0, 0.5, 0}},
		{[4]float32{1e30, -1e30, 1, -1}, [4]float32{inf, nan, -inf, nan}, [4]bool{true, false, true, false}, [3]float32{-2, 0, 4}},
	}
	var falses, trues, dirs []float32
	var conds []uint32
	for _, tc := range cases {
		falses = append(falses, tc.falses[:]...)
		trues = append(trues, tc.trues[:]...)
		dirs = append(dirs, tc.dir[0], tc.dir[1], tc.dir[2], 0)
		for _, c := range tc.conds {
			var u uint32
			if c {
				u = 1
			}
			conds = append(conds, u)
		}
	}

	mod := gpu.MustCompileWGSL(selectVectorComputeWGSL)
	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		input := func(name string, data []byte) *gpu.Buffer {
			t.Helper()
			b, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage, Data: data})
			if err != nil {
				t.Fatalf("CreateBuffer %s: %v", name, err)
			}
			return b
		}
		bufs := []*gpu.Buffer{
			input("falses", packFloat32s(falses...)),
			input("trues", packFloat32s(trues...)),
			input("conds", packUint32s(conds...)),
			input("dirs", packFloat32s(dirs...)),
		}
		outBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage | gpu.UsageCopySrc,
			Size:  uint64(len(cases) * 4 * 16),
		})
		if err != nil {
			t.Fatalf("CreateBuffer out: %v", err)
		}
		bufs = append(bufs, outBuf)
		var entries []gpu.BindGroupLayoutEntry
		var bindings []gpu.BindGroupEntry
		for i, b := range bufs {
			typ := gpu.BindingTypeReadOnlyStorageBuffer
			if b == outBuf {
				typ = gpu.BindingTypeStorageBuffer
			}
			entries = append(entries, gpu.BindGroupLayoutEntry{Binding: uint32(i), Visibility: gpu.StageCompute, Type: typ})
			bindings = append(bindings, gpu.BindGroupEntry{Binding: uint32(i), Buffer: b})
		}
		layout, err := dev.CreateBindGroupLayout(nil, entries)
		if err != nil {
			t.Fatalf("CreateBindGroupLayout: %v", err)
		}
		group, err := dev.CreateBindGroup(nil, layout, bindings)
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
		if err := pass.Dispatch(uint32(len(cases)), 1, 1); err != nil {
			t.Fatalf("Dispatch: %v", err)
		}
		pass.End()
		ct.submit(t, enc)

		got := ct.readUint32s(t, outBuf, len(cases)*16)
		// lane checks one output lane: the chosen value bit for bit, or any NaN when the chosen value is NaN.
		lane := func(what string, n, k int, gotBits uint32, want float32) {
			t.Helper()
			g := math.Float32frombits(gotBits)
			if math.IsNaN(float64(want)) {
				if !math.IsNaN(float64(g)) {
					t.Errorf("case %d %s[%d] = %v, want NaN", n, what, k, g)
				}
				return
			}
			if gotBits != math.Float32bits(want) {
				t.Errorf("case %d %s[%d] = %v (0x%08x), want %v", n, what, k, g, gotBits, want)
			}
		}
		for n, tc := range cases {
			row := got[n*16:]
			for k := range 4 {
				want := tc.falses[k]
				if tc.conds[k] {
					want = tc.trues[k]
				}
				lane("vec4", n, k, row[k], want)
				if k < 3 {
					lane("vec3", n, k, row[4+k], want)
				}
				if k >= 2 {
					lane("vec2", n, k-2, row[8+k-2], want)
				}
			}
			for k, d := range tc.dir {
				g := math.Float32frombits(row[12+k])
				if d == 0 {
					lane("slab", n, k, row[12+k], 1e30)
					continue
				}
				// The division itself may be off by an ulp or two on GPUs; only the selection must be exact.
				if want := 1 / d; math.Abs(float64(g-want)) > 1e-6*math.Abs(float64(want)) {
					t.Errorf("case %d slab[%d] = %v (0x%08x), want %v", n, k, g, row[12+k], want)
				}
			}
		}
	})
}

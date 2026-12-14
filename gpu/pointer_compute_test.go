package gpu_test

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// TestComputePointerParameters verifies ptr<function, T> and ptr<private, T>
// across scalars, vectors, structs (including buffer structs with vec3 fields),
// fixed-size arrays, matrix columns, let-pointer index freezing, loop counter
// mutation via pointer, mixed pointer + value aggregate parameters, nested
// pointer forwarding, and precompiled IR round-trip on both the software VM
// and hardware compute targets.
func TestComputePointerParameters(t *testing.T) {
	const src = `
struct Ray {
	origin: vec3<f32>,
	tmin: f32,
	dir: vec3<f32>,
	tmax: f32,
}

struct PathState {
	ray: Ray,
	weights: array<f32, 4>,
	bounces: u32,
}

@group(0) @binding(0) var<storage, read_write> out_rays: array<Ray>;
@group(0) @binding(1) var<storage, read_write> out_vals: array<f32>;

var<private> g_acc: f32 = 10.0;
var<private> g_other: f32 = 3.0;
var<private> g_arr: array<f32, 4> = array<f32, 4>(1.0, 2.0, 3.0, 4.0);

fn add_f32(p: ptr<function, f32, read_write>, delta: f32) -> f32 {
	*p += delta;
	return *p;
}

fn inc_i32(p: ptr<function, i32>) {
	(*p)++;
}

fn nudge_vec3(v: ptr<function, vec3<f32>>, d: vec3<f32>) {
	*v = *v + d;
}

fn scale_array(a: ptr<function, array<f32, 4>>, k: f32) {
	for (var i = 0u; i < 4u; i = i + 1u) {
		a[i] = (*a)[i] * k + f32(i);
	}
}

fn step_ray(r: ptr<function, Ray>, dist: f32) {
	nudge_vec3(&r.origin, r.dir * dist);
	r.tmin += dist;
	r.tmax -= dist;
}

fn step_state_leaf(st: ptr<function, PathState>, dist: f32) -> f32 {
	step_ray(&st.ray, dist);
	scale_array(&(*st).weights, 2.0);
	st.bounces++;
	return st.weights[0] + st.weights[1] + st.weights[2] + st.weights[3];
}

fn step_state_mid(st: ptr<function, PathState>, dist: f32) -> f32 {
	return step_state_leaf(st, dist);
}

fn step_state(st: ptr<function, PathState>, dist: f32) -> f32 {
	return step_state_mid(st, dist);
}

// Mix a pointer parameter and a by-value struct parameter of the same caller variable:
// mutating *p must NOT alter the by-value snapshot copy.
fn mutate_and_compare(p: ptr<function, Ray>, snap: Ray) -> f32 {
	p.tmin = 999.0;
	return snap.tmin;
}

// Private pointer parameter alongside reading a DIFFERENT private variable directly.
fn bump_priv_leaf(p: ptr<private, f32, read_write>, scale: f32) -> f32 {
	*p = *p * scale + g_other;
	return *p;
}

fn bump_priv(p: ptr<private, f32>, scale: f32) -> f32 {
	return bump_priv_leaf(p, scale);
}

fn bump_priv_arr(a: ptr<private, array<f32, 4>>, idx: u32) -> f32 {
	(*a)[idx] += 5.0;
	return a[idx];
}

fn add_mat_col(col: ptr<function, vec3<f32>>) {
	*col = *col + vec3<f32>(1.0, 2.0, 3.0);
}

@compute @workgroup_size(4)
fn main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let id = gid.x;
	let fid = f32(id);

	// 1. Struct + nested struct + buffer-struct vec3 field + fixed-size array + 3-level forwarding.
	var st = PathState(
		Ray(vec3<f32>(fid, 1.0, 2.0), 0.5, vec3<f32>(1.0, 2.0, -1.0), 10.0),
		array<f32, 4>(1.0, 2.0, 3.0, 4.0),
		0u,
	);
	let weight_sum = step_state(&st, 2.0);
	out_rays[id] = st.ray;

	// 2. Mix pointer & by-value copy of same struct.
	var ray_copy = st.ray;
	let old_tmin = mutate_and_compare(&ray_copy, ray_copy);

	// 3. Expression order with multiple pointer calls returning values.
	var s = 1.0 + fid;
	var t = 2.0;
	let expr_sum = add_f32(&s, 3.0) + add_f32(&t, 4.0);

	// 4. let-pointer with dynamic index freezing.
	var arr = array<f32, 4>(10.0, 20.0, 30.0, 40.0);
	var dyn_idx = 1u;
	let p_elem = &arr[dyn_idx];
	dyn_idx = 3u;
	*p_elem = 77.0;

	// 5. for-loop counter modified via pointer (&i) inside body.
	var loop_sum = 0;
	for (var i = 0; i < 6; i++) {
		loop_sum += i;
		inc_i32(&i); // steps by 2 each iteration: i = 0, 2, 4 -> sum = 6
	}

	// 6. ptr<private, f32> (forwarded) and ptr<private, array<f32, 4>>.
	let priv_res = bump_priv(&g_acc, 2.0);       // 10*2 + 3 = 23
	let priv_arr_res = bump_priv_arr(&g_arr, id); // (1+id) + 5 = 6+id

	// 7. Matrix column pointer (&m[1]).
	var m = mat3x3<f32>(
		vec3<f32>(1.0, 0.0, 0.0),
		vec3<f32>(0.0, 1.0, 0.0),
		vec3<f32>(0.0, 0.0, 1.0),
	);
	add_mat_col(&m[1]); // column 1 becomes (1, 3, 3)

	let base = id * 8u;
	out_vals[base + 0u] = weight_sum;       // (2+0)+(4+1)+(6+2)+(8+3) = 26
	out_vals[base + 1u] = old_tmin;         // 2.5 (snapshot before mutate_and_compare wrote 999)
	out_vals[base + 2u] = ray_copy.tmin;    // 999
	out_vals[base + 3u] = expr_sum;         // (4+fid) + 6 = 10 + fid
	out_vals[base + 4u] = arr[1] + arr[3];  // 77 + 40 = 117
	out_vals[base + 5u] = f32(loop_sum) + f32(st.bounces); // 6 + 1 = 7
	out_vals[base + 6u] = priv_res + priv_arr_res;         // 23 + (6+fid) = 29 + fid
	out_vals[base + 7u] = m[1].x + m[1].y + m[1].z;        // 1 + 3 + 3 = 7
}
`
	// Also test loading from marshaled binary IR (.nsgoir round-trip).
	pp, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	irBytes, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind:           shaderir.KindPipeline,
		Program:        pp.IR,
		ComputeEntries: pp.ComputeEntries,
	})
	if err != nil {
		t.Fatalf("MarshalShader: %v", err)
	}

	for _, loadMode := range []struct {
		name   string
		module func() *gpu.ShaderModule
	}{
		{name: "source", module: func() *gpu.ShaderModule { return gpu.MustCompileWGSL(src) }},
		{name: "ir_codec", module: func() *gpu.ShaderModule { return gpu.MustLoadShaderIR(irBytes) }},
	} {
		t.Run(loadMode.name, func(t *testing.T) {
			forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
				dev := ct.dev
				const threads = 4
				rayBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
					Usage: gpu.UsageStorage | gpu.UsageCopySrc,
					Size:  threads * 32,
				})
				if err != nil {
					t.Fatalf("CreateBuffer rayBuf: %v", err)
				}
				valBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
					Usage: gpu.UsageStorage | gpu.UsageCopySrc,
					Size:  threads * 8 * 4,
				})
				if err != nil {
					t.Fatalf("CreateBuffer valBuf: %v", err)
				}
				layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
					{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
					{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
				})
				if err != nil {
					t.Fatalf("CreateBindGroupLayout: %v", err)
				}
				group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{
					{Binding: 0, Buffer: rayBuf},
					{Binding: 1, Buffer: valBuf},
				})
				if err != nil {
					t.Fatalf("CreateBindGroup: %v", err)
				}
				pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
					Compute: gpu.ShaderStage{Module: loadMode.module(), EntryPoint: "main"},
					Layouts: []*gpu.BindGroupLayout{layout},
				})
				if err != nil {
					t.Fatalf("CreateComputePipeline: %v", err)
				}
				enc := dev.BeginEncoder()
				pass := enc.BeginComputePass()
				pass.SetPipeline(pipe)
				pass.SetBindGroup(0, group)
				if err := pass.Dispatch(1, 1, 1); err != nil {
					t.Fatalf("Dispatch: %v", err)
				}
				pass.End()
				ct.submit(t, enc)

				readFloats := func(buf *gpu.Buffer, count int) []float32 {
					raw := ct.readUint32s(t, buf, count)
					out := make([]float32, count)
					for i, bits := range raw {
						out[i] = math.Float32frombits(bits)
					}
					return out
				}
				rays := readFloats(rayBuf, threads*8)
				vals := readFloats(valBuf, threads*8)

				near := func(a, b float32) bool { return math.Abs(float64(a-b)) <= 1e-4 }
				for id := range threads {
					fid := float32(id)
					// Ray: origin = (fid, 1, 2) + (1, 2, -1)*2 = (fid+2, 5, 0), tmin = 2.5, dir = (1, 2, -1), tmax = 8.0
					rb := rays[id*8:]
					wantRay := [8]float32{fid + 2, 5, 0, 2.5, 1, 2, -1, 8}
					for k, w := range wantRay {
						if !near(rb[k], w) {
							t.Errorf("%s thread %d ray[%d] = %v, want %v", ct.name, id, k, rb[k], w)
						}
					}
					vb := vals[id*8:]
					wantVals := [8]float32{26, 2.5, 999, 10 + fid, 117, 7, 29 + fid, 7}
					for k, w := range wantVals {
						if !near(vb[k], w) {
							t.Errorf("%s thread %d val[%d] = %v, want %v", ct.name, id, k, vb[k], w)
						}
					}
				}
				if err := ct.lastError(); err != nil {
					t.Fatalf("%s device error: %v", ct.name, err)
				}
			})
		})
	}
}

// TestComputePointerEvaluationOrder verifies WGSL left-to-right evaluation
// order when a later operand or RHS hoists a call with pointer arguments:
// binary operands, call/constructor arguments, and assignment LHS indices
// must observe the pre-call values.
func TestComputePointerEvaluationOrder(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read_write> out: array<f32>;

fn add_f32(p: ptr<function, f32>, d: f32) -> f32 {
	*p += d;
	return *p;
}

fn bump_idx(p: ptr<function, u32>) -> f32 {
	*p = *p + 1u;
	return 42.0;
}

fn sub_pair(a: f32, b: f32) -> f32 {
	return a - b;
}

@compute @workgroup_size(1)
fn main() {
	// 1. Binary LHS evaluated before RHS pointer call: 1 + 4 = 5 (not 4 + 4 = 8).
	var a = 1.0;
	let bin_res = a + add_f32(&a, 3.0);

	// 2. Call argument 0 evaluated before argument 1 pointer call: 4 - 6 = -2 (not 6 - 6 = 0).
	let call_res = sub_pair(a, add_f32(&a, 2.0));

	// 3. Vector constructor component 0 evaluated before component 1 pointer call: (6, 9).
	let vec_res = vec2<f32>(a, add_f32(&a, 3.0));

	// 4. Assignment LHS index frozen before RHS pointer call writes dst[0] = 42, leaving dst[1] = 0.
	var dst = array<f32, 2>(0.0, 0.0);
	var wi = 0u;
	dst[wi] = bump_idx(&wi);

	out[0] = bin_res;
	out[1] = call_res;
	out[2] = vec_res.x;
	out[3] = vec_res.y;
	out[4] = dst[0];
	out[5] = dst[1];
}
`
	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		buf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage | gpu.UsageCopySrc,
			Size:  6 * 4,
		})
		if err != nil {
			t.Fatalf("CreateBuffer: %v", err)
		}
		layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
		})
		if err != nil {
			t.Fatalf("CreateBindGroupLayout: %v", err)
		}
		group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{
			{Binding: 0, Buffer: buf},
		})
		if err != nil {
			t.Fatalf("CreateBindGroup: %v", err)
		}
		pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
			Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(src), EntryPoint: "main"},
			Layouts: []*gpu.BindGroupLayout{layout},
		})
		if err != nil {
			t.Fatalf("CreateComputePipeline: %v", err)
		}
		enc := dev.BeginEncoder()
		pass := enc.BeginComputePass()
		pass.SetPipeline(pipe)
		pass.SetBindGroup(0, group)
		if err := pass.Dispatch(1, 1, 1); err != nil {
			t.Fatalf("Dispatch: %v", err)
		}
		pass.End()
		ct.submit(t, enc)

		raw := ct.readUint32s(t, buf, 6)
		want := [6]float32{5, -2, 6, 9, 42, 0}
		for i, w := range want {
			got := math.Float32frombits(raw[i])
			if math.Abs(float64(got-w)) > 1e-4 {
				t.Errorf("%s out[%d] = %v, want %v", ct.name, i, got, w)
			}
		}
		if err := ct.lastError(); err != nil {
			t.Fatalf("%s device error: %v", ct.name, err)
		}
	})
}

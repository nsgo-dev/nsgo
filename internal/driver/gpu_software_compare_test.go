package driver

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// A comparison sample wraps its PCF neighbor texels by the sampler's
// address modes, as hardware comparison samplers do.
func TestCompareSampleWrapsTexelsByAddressMode(t *testing.T) {
	depth := &softTexture{desc: GPUTextureDesc{Width: 2, Height: 1}, depth: []float32{0.25, 0.75}}
	rows := &softTexture{desc: GPUTextureDesc{Width: 1, Height: 2}, depth: []float32{0.25, 0.75}}
	vmFor := func(tex *softTexture, desc GPUSamplerDesc) *irVM {
		return &irVM{ctx: &softDrawCtx{
			dev: &GPUSoftwareDevice{
				textures: map[GPUID]*softTexture{1: tex},
				samplers: map[GPUID]*softSampler{2: {desc: desc}},
			},
			prog: &shaderir.Program{Bindings: []shaderir.Binding{
				{Group: 0, Binding: 0, Kind: shaderir.BindingTexture},
				{Group: 0, Binding: 1, Kind: shaderir.BindingSampler},
			}},
			bindGroups: map[uint32]softBoundGroup{0: {bg: &softBindGroup{entries: map[uint32]GPUBindGroupEntry{
				0: {Binding: 0, Texture: 1},
				1: {Binding: 1, Sampler: 2},
			}}}},
		}}
	}
	for _, tc := range []struct {
		name       string
		tex        *softTexture
		mode       GPUAddressMode
		filter     GPUFilterMode
		u, v       float32
		offX, offY int
		want       float32
	}{
		{"repeat linear u=0", depth, GPUAddressRepeat, GPUFilterLinear, 0, 0.5, 0, 0, 0.5},
		{"repeat linear u=1", depth, GPUAddressRepeat, GPUFilterLinear, 1, 0.5, 0, 0, 0.5},
		{"repeat linear u=0.99", depth, GPUAddressRepeat, GPUFilterLinear, 0.99, 0.5, 0, 0, 0.52},
		{"clamp linear u=0", depth, GPUAddressClampToEdge, GPUFilterLinear, 0, 0.5, 0, 0, 0},
		{"clamp linear u=1", depth, GPUAddressClampToEdge, GPUFilterLinear, 1, 0.5, 0, 0, 1},
		{"repeat linear offX", depth, GPUAddressRepeat, GPUFilterLinear, 0.5, 0.5, -1, 0, 0.5},
		{"mirror linear u=0", depth, GPUAddressMirrorRepeat, GPUFilterLinear, 0, 0.5, 0, 0, 0},
		{"mirror linear u=1", depth, GPUAddressMirrorRepeat, GPUFilterLinear, 1, 0.5, 0, 0, 1},
		{"mirror linear u=0.99", depth, GPUAddressMirrorRepeat, GPUFilterLinear, 0.99, 0.5, 0, 0, 1},
		{"repeat linear rows v=0", rows, GPUAddressRepeat, GPUFilterLinear, 0.5, 0, 0, 0, 0.5},
		{"repeat linear rows v=1", rows, GPUAddressRepeat, GPUFilterLinear, 0.5, 1, 0, 0, 0.5},
		{"clamp linear rows v=0", rows, GPUAddressClampToEdge, GPUFilterLinear, 0.5, 0, 0, 0, 0},
		{"repeat linear rows offY", rows, GPUAddressRepeat, GPUFilterLinear, 0.5, 0.5, 0, -1, 0.5},
		{"mirror linear rows v=0", rows, GPUAddressMirrorRepeat, GPUFilterLinear, 0.5, 0, 0, 0, 0},
		{"mirror linear rows v=1", rows, GPUAddressMirrorRepeat, GPUFilterLinear, 0.5, 1, 0, 0, 1},
		{"repeat nearest u=1", depth, GPUAddressRepeat, GPUFilterNearest, 1, 0.5, 0, 0, 0},
		{"clamp nearest u=1", depth, GPUAddressClampToEdge, GPUFilterNearest, 1, 0.5, 0, 0, 1},
		{"mirror nearest u=1", depth, GPUAddressMirrorRepeat, GPUFilterNearest, 1, 0.5, 0, 0, 1},
		{"repeat nearest offX", depth, GPUAddressRepeat, GPUFilterNearest, 0.5, 0.5, -1, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			desc := GPUSamplerDesc{
				Compare: GPUCompareLessEqual, MagFilter: tc.filter, MinFilter: tc.filter,
				AddressU: tc.mode, AddressV: tc.mode,
			}
			got := vmFor(tc.tex, desc).evalTextureSampleCompare(0, 1, irVal{f: [16]float32{tc.u, tc.v}}, 0.5, tc.offX, tc.offY)
			if d := got.f[0] - tc.want; d > 1e-5 || d < -1e-5 {
				t.Errorf("evalTextureSampleCompare(...) = %v, want %v", got.f[0], tc.want)
			}
		})
	}
}

// A comparison on the software device follows IEEE 754 and WGSL: with a NaN every ordered comparison is false and only != is true, and a bool compares its value (#2335).
func TestSoftwareDeviceComparesNaNAndBools(t *testing.T) {
	vm := &irVM{}
	floatVal := func(v float32) irVal {
		return irVal{typ: shaderir.Type{Main: shaderir.Float}, f: [16]float32{v}}
	}
	intVal := func(v int32) irVal {
		return irVal{typ: shaderir.Type{Main: shaderir.Int}, i: [4]int32{v}, f: [16]float32{float32(v)}}
	}
	uintVal := func(v uint32) irVal {
		return irVal{typ: shaderir.Type{Main: shaderir.Uint}, u: [4]uint32{v}, f: [16]float32{float32(v)}}
	}
	vec2Val := func(x, y float32) irVal {
		return irVal{typ: shaderir.Type{Main: shaderir.Vec2}, f: [16]float32{x, y}}
	}
	boolVal := func(v bool) irVal {
		return irVal{typ: shaderir.Type{Main: shaderir.Bool}, b: v}
	}
	nan := floatVal(float32(math.NaN()))
	one := floatVal(1)
	cases := []struct {
		op   shaderir.Op
		a, b irVal
		want bool
	}{
		{shaderir.EqualOp, nan, nan, false},
		{shaderir.LessThanOp, nan, one, false},
		{shaderir.LessThanEqualOp, nan, one, false},
		{shaderir.GreaterThanOp, nan, one, false},
		{shaderir.GreaterThanEqualOp, nan, one, false},
		{shaderir.NotEqualOp, nan, nan, true},
		{shaderir.EqualOp, one, one, true},
		{shaderir.LessThanOp, one, floatVal(2), true},
		{shaderir.EqualOp, boolVal(true), boolVal(false), false},
		{shaderir.NotEqualOp, boolVal(true), boolVal(false), true},
		{shaderir.EqualOp, boolVal(true), boolVal(true), true},
		{shaderir.LessThanOp, intVal(-1), intVal(0), true},
		{shaderir.GreaterThanEqualOp, uintVal(3), uintVal(3), true},
		{shaderir.VectorEqualOp, vec2Val(1, 2), vec2Val(1, 2), true},
		{shaderir.VectorEqualOp, vec2Val(1, 2), vec2Val(1, 3), false},
		{shaderir.VectorNotEqualOp, vec2Val(1, 2), vec2Val(1, 3), true},
		{shaderir.VectorEqualOp, vec2Val(float32(math.NaN()), 2), vec2Val(float32(math.NaN()), 2), false},
		{shaderir.VectorNotEqualOp, vec2Val(float32(math.NaN()), 2), vec2Val(float32(math.NaN()), 2), true},
	}
	for _, c := range cases {
		if got := vm.evalBinary(c.op, c.a, c.b); got.b != c.want {
			t.Errorf("%v = %v, want %v", c.op, got.b, c.want)
		}
	}
}

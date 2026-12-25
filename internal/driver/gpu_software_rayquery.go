package driver

import (
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// evalRayQueryCall runs a WGSL ray query built-in against the software
// device's BVH. The query's variable, the call's first argument, holds a
// GPURayQuery from its first rayQueryInitialize on.
func (vm *irVM) evalRayQueryCall(e shaderir.Expr, fn shaderir.BuiltinFunc) irVal {
	if len(e.Exprs) < 2 {
		return irVal{}
	}
	qv := vm.evalPtr(e.Exprs[1])
	if qv == nil {
		return irVal{}
	}
	switch fn {
	case shaderir.RayQueryInitialize:
		if len(e.Exprs) < 4 {
			return irVal{}
		}
		as := vm.evalExpr(e.Exprs[2])
		desc := vm.evalExpr(e.Exprs[3])
		if qv.rq == nil {
			qv.rq = &GPURayQuery{}
		}
		vm.ctx.dev.resetRayQuery(qv.rq, vm.boundTLAS(as), rayDescOf(desc))
		return irVal{}
	case shaderir.RayQueryProceed:
		return irVal{typ: shaderir.Type{Main: shaderir.Bool}, b: qv.rq.Proceed()}
	case shaderir.RayQueryConfirmIntersection:
		qv.rq.ConfirmIntersection()
		return irVal{}
	case shaderir.RayQueryTerminate:
		qv.rq.Terminate()
		return irVal{}
	case shaderir.RayQueryGetCommittedIntersection:
		return rayIntersectionVal(qv.rq.Committed())
	case shaderir.RayQueryGetCandidateIntersection:
		return rayIntersectionVal(qv.rq.Candidate())
	}
	return irVal{}
}

// boundTLAS returns the TLAS bound where as, an acceleration structure value, names its binding.
func (vm *irVM) boundTLAS(as irVal) GPUID {
	idx := int(as.u[0]) - 1
	if idx < 0 || idx >= len(vm.ctx.prog.Bindings) {
		return 0
	}
	b := vm.ctx.prog.Bindings[idx]
	bound := vm.ctx.bindGroups[b.Group]
	if bound.bg == nil {
		return 0
	}
	entry, ok := bound.bg.entries[b.Binding]
	if !ok {
		return 0
	}
	return entry.AccelerationStructure
}

// rayDescOf reads a WGSL RayDesc value (shaderir.RayDescType).
func rayDescOf(v irVal) GPURayDesc {
	if len(v.fields) < 6 {
		return GPURayDesc{}
	}
	f := v.fields
	return GPURayDesc{
		Flags:     GPURayFlags(f[0].u[0]),
		CullMask:  uint8(f[1].u[0]),
		TMin:      f[2].f[0],
		TMax:      f[3].f[0],
		Origin:    [3]float32{f[4].f[0], f[4].f[1], f[4].f[2]},
		Direction: [3]float32{f[5].f[0], f[5].f[1], f[5].f[2]},
	}
}

// rayIntersectionVal makes a WGSL RayIntersection value (shaderir.RayIntersectionType) of hit.
func rayIntersectionVal(hit GPURayHit) irVal {
	v := zeroIRVal(shaderir.RayIntersectionType())
	if hit.Kind == GPURayHitNone {
		return v
	}
	u := func(x uint32) irVal {
		return irVal{typ: shaderir.Type{Main: shaderir.Uint}, u: [4]uint32{x}, f: [16]float32{float32(x)}}
	}
	mat := func(m [3][4]float32) irVal {
		out := irVal{typ: shaderir.Type{Main: shaderir.Mat4x3}}
		for c := range 4 {
			for r := range 3 {
				out.f[c*3+r] = m[r][c]
			}
		}
		return out
	}
	f := v.fields
	f[shaderir.RayIntersectionKind] = u(uint32(hit.Kind))
	f[shaderir.RayIntersectionT] = irVal{typ: shaderir.Type{Main: shaderir.Float}, f: [16]float32{hit.T}}
	f[shaderir.RayIntersectionInstanceCustomData] = u(hit.CustomIndex)
	f[shaderir.RayIntersectionInstanceIndex] = u(hit.InstanceIndex)
	f[shaderir.RayIntersectionGeometryIndex] = u(hit.GeometryIndex)
	f[shaderir.RayIntersectionPrimitiveIndex] = u(hit.PrimitiveIndex)
	f[shaderir.RayIntersectionBarycentrics] = irVal{typ: shaderir.Type{Main: shaderir.Vec2}, f: [16]float32{hit.Barycentrics[0], hit.Barycentrics[1]}}
	f[shaderir.RayIntersectionFrontFace] = irVal{typ: shaderir.Type{Main: shaderir.Bool}, b: hit.FrontFace}
	f[shaderir.RayIntersectionObjectToWorld] = mat(hit.ObjectToWorld)
	f[shaderir.RayIntersectionWorldToObject] = mat(hit.WorldToObject)
	return v
}

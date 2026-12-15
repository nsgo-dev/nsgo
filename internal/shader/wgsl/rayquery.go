package wgsl

import (
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// rayQuerySource declares what enable wgpu_ray_query brings into a module's
// scope, following the WebGPU ray tracing proposal as wgpu implements it: the
// ray a query casts, the intersection it reports, and the flags and kinds
// both use. RayIntersection's fields match shaderir.RayIntersectionType.
const rayQuerySource = `
struct RayDesc {
	flags: u32,
	cull_mask: u32,
	t_min: f32,
	t_max: f32,
	origin: vec3<f32>,
	dir: vec3<f32>,
}

struct RayIntersection {
	kind: u32,
	t: f32,
	instance_custom_data: u32,
	instance_index: u32,
	sbt_record_offset: u32,
	geometry_index: u32,
	primitive_index: u32,
	barycentrics: vec2<f32>,
	front_face: bool,
	object_to_world: mat4x3<f32>,
	world_to_object: mat4x3<f32>,
}

const RAY_FLAG_NONE = 0x00u;
const RAY_FLAG_FORCE_OPAQUE = 0x01u;
const RAY_FLAG_FORCE_NO_OPAQUE = 0x02u;
const RAY_FLAG_TERMINATE_ON_FIRST_HIT = 0x04u;
const RAY_FLAG_SKIP_CLOSEST_HIT_SHADER = 0x08u;
const RAY_FLAG_CULL_BACK_FACING = 0x10u;
const RAY_FLAG_CULL_FRONT_FACING = 0x20u;
const RAY_FLAG_CULL_OPAQUE = 0x40u;
const RAY_FLAG_CULL_NO_OPAQUE = 0x80u;
const RAY_FLAG_SKIP_TRIANGLES = 0x100u;
const RAY_FLAG_SKIP_AABBS = 0x200u;

const RAY_QUERY_INTERSECTION_NONE = 0u;
const RAY_QUERY_INTERSECTION_TRIANGLE = 1u;
const RAY_QUERY_INTERSECTION_GENERATED = 2u;
const RAY_QUERY_INTERSECTION_AABB = 3u;
`

// enableRayQuery puts rayQuerySource's declarations ahead of m's own, so the
// app's declarations may use them. Their positions lie past the app's
// source, where the built-ins' do.
func enableRayQuery(m *module) {
	if !m.rayQuery {
		return
	}
	rq, err := parseWithOffset(rayQuerySource, true, 2*maxPipelineSourceBytes+2)
	if err != nil {
		panic("wgsl: invalid ray query declarations: " + err.Error())
	}
	m.structs = append(rq.structs, m.structs...)
	m.globals = append(rq.globals, m.globals...)
	m.order = append(rq.order, m.order...)
}

// rayQueryType returns the struct the ray query declarations name, which
// enableRayQuery put in the module's scope.
func (c *checker) rayQueryType(name string) ty {
	sym := c.global.names[name]
	if sym == nil || sym.kind != symType {
		fail(0, "%s is not declared", name)
	}
	return sym.t
}

// pipelineRayQueryBuiltin checks a call of a ray query built-in. Each takes
// a pointer to the query's var first, and lowers to the IR's built-in of the
// same name with the var itself as its first argument.
func (c *checker) pipelineRayQueryBuiltin(name string, x *callExpr, out *[]shaderir.Stmt) (value, bool) {
	var irFn shaderir.BuiltinFunc
	wantArgs := 1
	switch name {
	case "rayQueryInitialize":
		irFn, wantArgs = shaderir.RayQueryInitialize, 3
	case "rayQueryProceed":
		irFn = shaderir.RayQueryProceed
	case "rayQueryConfirmIntersection":
		irFn = shaderir.RayQueryConfirmIntersection
	case "rayQueryTerminate":
		irFn = shaderir.RayQueryTerminate
	case "rayQueryGetCommittedIntersection":
		irFn = shaderir.RayQueryGetCommittedIntersection
	case "rayQueryGetCandidateIntersection":
		irFn = shaderir.RayQueryGetCandidateIntersection
	case "rayQueryGenerateIntersection":
		if !c.m.rayQuery {
			return value{}, false
		}
		fail(x.at(), "%s reports a hit on a bounding box, and acceleration structures hold only triangles", name)
	default:
		return value{}, false
	}
	if !c.m.rayQuery {
		fail(x.at(), "%s needs the wgpu_ray_query extension: write enable wgpu_ray_query; first", name)
	}
	if c.cur == nil {
		fail(x.at(), "the call is not a constant")
	}
	if len(x.args) != wantArgs {
		fail(x.at(), "%s takes %d argument(s), not %d", name, wantArgs, len(x.args))
	}
	q := c.expr(x.args[0], out)
	if q.t.k != kPtr || q.t.arr == nil || q.t.arr.k != kRayQuery {
		fail(x.args[0].at(), "%s takes a ptr<function, ray_query> first, not %s", name, q.t)
	}
	switch irFn {
	case shaderir.RayQueryInitialize:
		as := c.expr(x.args[1], out)
		if as.t.k != kAccelerationStructure {
			fail(x.args[1].at(), "%s takes an acceleration_structure second, not %s", name, as.t)
		}
		desc := c.convert(c.expr(x.args[2], out), c.rayQueryType("RayDesc"), x.args[2].at())
		return value{t: tNone, e: builtinCall(irFn, tNone, q.e, c.ir(as), c.ir(desc))}, true
	case shaderir.RayQueryConfirmIntersection, shaderir.RayQueryTerminate:
		return value{t: tNone, e: builtinCall(irFn, tNone, q.e)}, true
	}
	// The rest return a value and change or read the query's state, so each
	// runs where it is written, in order with the calls around it.
	rt := tBool
	if irFn != shaderir.RayQueryProceed {
		rt = c.rayQueryType("RayIntersection")
	}
	idx := c.newLocal(rt)
	*out = append(*out, assign(local(idx, rt), builtinCall(irFn, rt, q.e)))
	return value{t: rt, e: local(idx, rt)}, true
}

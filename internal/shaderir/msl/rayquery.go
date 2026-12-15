package msl

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// rayQueryPrelude declares the query a WGSL ray_query lowers to. Metal's
// intersection_query steps through candidates as WGSL's ray_query does:
// next() is rayQueryProceed, commit_triangle_intersection()
// rayQueryConfirmIntersection and abort() rayQueryTerminate.
const rayQueryPrelude = `#include <metal_raytracing>

typedef raytracing::intersection_query<raytracing::triangle_data, raytracing::instancing> __nsgo_ray_query;`

// rayQueryHelpers emits the functions that start a query from a RayDesc and
// read its intersections into a RayIntersection, once the program's structs
// are declared.
func (w *pipeWriter) rayQueryHelpers() []string {
	desc := w.structName(shaderir.RayDescType())
	hit := w.structName(shaderir.RayIntersectionType())
	lines := []string{
		// The ray flags are WGSL's (RAY_FLAG_*), which Metal sets through intersection_params.
		// Do not call assume_geometry_type(geometry_type::triangle): on Apple9 (M4) hardware RT,
		// combining it with forced_opacity::opaque in an intersection_query drops every opaque hit.
		// Also keep force_opacity and set_opacity_cull_mode mutually exclusive as Metal requires:
		// a ray that forces an opacity and then culls that same opacity hits nothing (mask 0).
		fmt.Sprintf("static inline void __nsgo_rq_init(thread __nsgo_ray_query& q, raytracing::instance_acceleration_structure as, %s d) {", desc),
		"\tuint flags = d.M0;",
		"\tuint mask = (flags & 0x100u) != 0u ? 0u : (d.M1 & 0xFFu);",
		"\traytracing::intersection_params p;",
		"\tif ((flags & 0x01u) != 0u) {",
		"\t\tif ((flags & 0x40u) != 0u) { mask = 0u; }",
		"\t\tp.force_opacity(raytracing::forced_opacity::opaque);",
		"\t} else if ((flags & 0x02u) != 0u) {",
		"\t\tif ((flags & 0x80u) != 0u) { mask = 0u; }",
		"\t\tp.force_opacity(raytracing::forced_opacity::non_opaque);",
		"\t} else if ((flags & 0x40u) != 0u) {",
		"\t\tif ((flags & 0x80u) != 0u) { mask = 0u; }",
		"\t\tp.set_opacity_cull_mode(raytracing::opacity_cull_mode::opaque);",
		"\t} else if ((flags & 0x80u) != 0u) {",
		"\t\tp.set_opacity_cull_mode(raytracing::opacity_cull_mode::non_opaque);",
		"\t}",
		"\tp.accept_any_intersection((flags & 0x04u) != 0u);",
		"\tif ((flags & 0x10u) != 0u) {",
		"\t\tp.set_triangle_cull_mode(raytracing::triangle_cull_mode::back);",
		"\t} else if ((flags & 0x20u) != 0u) {",
		"\t\tp.set_triangle_cull_mode(raytracing::triangle_cull_mode::front);",
		"\t}",
		"\tq.reset(raytracing::ray(d.M4, d.M5, d.M2, d.M3), as, mask, p);",
		"}",
		"",
	}
	for _, which := range []struct{ name, get, distance, is string }{
		{"committed", "get_committed_", "get_committed_distance", "is_committed_"},
		{"candidate", "get_candidate_", "get_candidate_triangle_distance", "is_candidate_"},
	} {
		lines = append(lines,
			fmt.Sprintf("static inline %s __nsgo_rq_%s(thread __nsgo_ray_query& q) {", hit, which.name),
			fmt.Sprintf("\t%s r = {};", hit),
			fmt.Sprintf("\tif (q.%sintersection_type() != raytracing::intersection_type::triangle) {", which.get),
			"\t\treturn r;",
			"\t}",
			fmt.Sprintf("\tr.M%d = 1u;", shaderir.RayIntersectionKind),
			fmt.Sprintf("\tr.M%d = q.%s();", shaderir.RayIntersectionT, which.distance),
			fmt.Sprintf("\tr.M%d = q.%suser_instance_id();", shaderir.RayIntersectionInstanceCustomData, which.get),
			fmt.Sprintf("\tr.M%d = q.%sinstance_id();", shaderir.RayIntersectionInstanceIndex, which.get),
			fmt.Sprintf("\tr.M%d = q.%sgeometry_id();", shaderir.RayIntersectionGeometryIndex, which.get),
			fmt.Sprintf("\tr.M%d = q.%sprimitive_id();", shaderir.RayIntersectionPrimitiveIndex, which.get),
			fmt.Sprintf("\tr.M%d = q.%striangle_barycentric_coord();", shaderir.RayIntersectionBarycentrics, which.get),
			fmt.Sprintf("\tr.M%d = q.%striangle_front_facing();", shaderir.RayIntersectionFrontFace, which.is),
			fmt.Sprintf("\tr.M%d = q.%sobject_to_world_transform();", shaderir.RayIntersectionObjectToWorld, which.get),
			fmt.Sprintf("\tr.M%d = q.%sworld_to_object_transform();", shaderir.RayIntersectionWorldToObject, which.get),
			"\treturn r;",
			"}",
			"",
		)
	}
	return lines
}

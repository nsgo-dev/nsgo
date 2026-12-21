//go:build linux && !android

package ffi

import "unsafe"

// gskSymbols holds the addresses of GSK and graphene's functions.
type gskSymbols struct {
	GskCairoRendererNew          uintptr // gsk_cairo_renderer_new
	GskPathBuilderClose          uintptr // gsk_path_builder_close
	GskPathBuilderCubicTo        uintptr // gsk_path_builder_cubic_to
	GskPathBuilderFreeToPath     uintptr // gsk_path_builder_free_to_path
	GskPathBuilderLineTo         uintptr // gsk_path_builder_line_to
	GskPathBuilderMoveTo         uintptr // gsk_path_builder_move_to
	GskPathBuilderNew            uintptr // gsk_path_builder_new
	GskPathUnref                 uintptr // gsk_path_unref
	GskRenderNodeDraw            uintptr // gsk_render_node_draw
	GskRenderNodeGetBounds       uintptr // gsk_render_node_get_bounds
	GskRenderNodeRef             uintptr // gsk_render_node_ref
	GskRenderNodeUnref           uintptr // gsk_render_node_unref
	GskRenderReplayFilterNode    uintptr // gsk_render_replay_filter_node
	GskRenderReplayFree          uintptr // gsk_render_replay_free
	GskRenderReplayNew           uintptr // gsk_render_replay_new
	GskRenderReplaySetFontFilter uintptr // gsk_render_replay_set_font_filter
	GskRendererRealizeForDisplay uintptr // gsk_renderer_realize_for_display
	GskRendererRenderTexture     uintptr // gsk_renderer_render_texture
	GskStrokeFree                uintptr // gsk_stroke_free
	GskStrokeNew                 uintptr // gsk_stroke_new
	GskStrokeSetDash             uintptr // gsk_stroke_set_dash
	GskStrokeSetLineCap          uintptr // gsk_stroke_set_line_cap
	GskTextNodeNew               uintptr // gsk_text_node_new
	GskTransformMatrix           uintptr // gsk_transform_matrix
	GskTransformRotate           uintptr // gsk_transform_rotate
	GskTransformScale            uintptr // gsk_transform_scale
	GskTransformSkew             uintptr // gsk_transform_skew
	GskTransformTranslate        uintptr // gsk_transform_translate
	GskTransformUnref            uintptr // gsk_transform_unref
}

// gskCalls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type gskCalls interface {
	// gsk_render_replay_filter_node calls the replay's font filter, which can be Go's (editorFont).
	//c0:fn Sym.GskRenderReplayFilterNode
	GskRenderReplayFilterNode(a0 uintptr, a1 uintptr) uintptr
	//c0:fn Sym.GskCairoRendererNew
	GskCairoRendererNew() uintptr
	//c0:fn Sym.GskRendererRealizeForDisplay
	GskRendererRealizeForDisplay(renderer uintptr, display uintptr, err *uintptr) int32
	//c0:fn Sym.GskRendererRenderTexture
	GskRendererRenderTexture(renderer uintptr, node uintptr, viewport unsafe.Pointer) uintptr
}

// gskNodes are leaves: GSK builds, reads and frees render nodes, paths and transforms, which hold no object an NSGo class implements.
//
//c0:c noreenter
type gskNodes interface {
	//c0:fn Sym.GskPathBuilderClose
	GskPathBuilderClose(a0 uintptr)
	//c0:fn Sym.GskPathBuilderCubicTo
	GskPathBuilderCubicTo(a0 uintptr, a1 float32, a2 float32, a3 float32, a4 float32, a5 float32, a6 float32)
	//c0:fn Sym.GskPathBuilderFreeToPath
	GskPathBuilderFreeToPath(a0 uintptr) uintptr
	//c0:fn Sym.GskPathBuilderLineTo
	GskPathBuilderLineTo(a0 uintptr, a1 float32, a2 float32)
	//c0:fn Sym.GskPathBuilderMoveTo
	GskPathBuilderMoveTo(a0 uintptr, a1 float32, a2 float32)
	//c0:fn Sym.GskPathBuilderNew
	GskPathBuilderNew() uintptr
	//c0:fn Sym.GskPathUnref
	GskPathUnref(a0 uintptr)
	//c0:fn Sym.GskRenderNodeDraw
	GskRenderNodeDraw(a0 uintptr, a1 uintptr)
	//c0:fn Sym.GskRenderNodeGetBounds
	GskRenderNodeGetBounds(a0 uintptr, a1 unsafe.Pointer)
	//c0:fn Sym.GskRenderNodeRef
	GskRenderNodeRef(a0 uintptr) uintptr
	//c0:fn Sym.GskRenderNodeUnref
	GskRenderNodeUnref(a0 uintptr)
	//c0:fn Sym.GskRenderReplayFree
	GskRenderReplayFree(a0 uintptr)
	//c0:fn Sym.GskRenderReplayNew
	GskRenderReplayNew() uintptr
	//c0:fn Sym.GskRenderReplaySetFontFilter
	GskRenderReplaySetFontFilter(a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr)
	//c0:fn Sym.GskStrokeFree
	GskStrokeFree(a0 uintptr)
	//c0:fn Sym.GskStrokeNew
	GskStrokeNew(a0 float32) uintptr
	//c0:fn Sym.GskStrokeSetDash
	GskStrokeSetDash(a0 uintptr, a1 *float32, a2 uintptr)
	//c0:fn Sym.GskStrokeSetLineCap
	GskStrokeSetLineCap(a0 uintptr, a1 int32)
	//c0:fn Sym.GskTextNodeNew
	GskTextNodeNew(a0 uintptr, a1 uintptr, a2 unsafe.Pointer, a3 unsafe.Pointer) uintptr
	//c0:fn Sym.GskTransformMatrix
	GskTransformMatrix(a0 uintptr, a1 unsafe.Pointer) uintptr
	//c0:fn Sym.GskTransformRotate
	GskTransformRotate(a0 uintptr, a1 float32) uintptr
	//c0:fn Sym.GskTransformScale
	GskTransformScale(a0 uintptr, a1 float32, a2 float32) uintptr
	//c0:fn Sym.GskTransformSkew
	GskTransformSkew(a0 uintptr, a1 float32, a2 float32) uintptr
	//c0:fn Sym.GskTransformTranslate
	GskTransformTranslate(a0 uintptr, a1 unsafe.Pointer) uintptr
	//c0:fn Sym.GskTransformUnref
	GskTransformUnref(a0 uintptr)
}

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
	GskRenderReplayFilterNode(self uintptr, node uintptr) uintptr
	//c0:fn Sym.GskCairoRendererNew
	GskCairoRendererNew() uintptr
	//c0:fn Sym.GskRendererRealizeForDisplay
	GskRendererRealizeForDisplay(renderer uintptr, display uintptr, errorArg *uintptr) int32
	//c0:fn Sym.GskRendererRenderTexture
	GskRendererRenderTexture(renderer uintptr, root uintptr, viewport unsafe.Pointer) uintptr
}

// gskNodes are leaves: GSK builds, reads and frees render nodes, paths and transforms, which hold no object an NSGo class implements.
//
//c0:c noreenter
type gskNodes interface {
	//c0:fn Sym.GskPathBuilderClose
	GskPathBuilderClose(self uintptr)
	//c0:fn Sym.GskPathBuilderCubicTo
	GskPathBuilderCubicTo(self uintptr, x1 float32, y1 float32, x2 float32, y2 float32, x3 float32, y3 float32)
	//c0:fn Sym.GskPathBuilderFreeToPath
	GskPathBuilderFreeToPath(self uintptr) uintptr
	//c0:fn Sym.GskPathBuilderLineTo
	GskPathBuilderLineTo(self uintptr, x float32, y float32)
	//c0:fn Sym.GskPathBuilderMoveTo
	GskPathBuilderMoveTo(self uintptr, x float32, y float32)
	//c0:fn Sym.GskPathBuilderNew
	GskPathBuilderNew() uintptr
	//c0:fn Sym.GskPathUnref
	GskPathUnref(self uintptr)
	//c0:fn Sym.GskRenderNodeDraw
	GskRenderNodeDraw(node uintptr, cr uintptr)
	//c0:fn Sym.GskRenderNodeGetBounds
	GskRenderNodeGetBounds(node uintptr, bounds unsafe.Pointer)
	//c0:fn Sym.GskRenderNodeRef
	GskRenderNodeRef(node uintptr) uintptr
	//c0:fn Sym.GskRenderNodeUnref
	GskRenderNodeUnref(node uintptr)
	//c0:fn Sym.GskRenderReplayFree
	GskRenderReplayFree(self uintptr)
	//c0:fn Sym.GskRenderReplayNew
	GskRenderReplayNew() uintptr
	//c0:fn Sym.GskRenderReplaySetFontFilter
	GskRenderReplaySetFontFilter(self uintptr, filter uintptr, userData uintptr, userDestroy uintptr)
	//c0:fn Sym.GskStrokeFree
	GskStrokeFree(self uintptr)
	//c0:fn Sym.GskStrokeNew
	GskStrokeNew(lineWidth float32) uintptr
	//c0:fn Sym.GskStrokeSetDash
	GskStrokeSetDash(self uintptr, dash *float32, nDash uintptr)
	//c0:fn Sym.GskStrokeSetLineCap
	GskStrokeSetLineCap(self uintptr, lineCap int32)
	//c0:fn Sym.GskTextNodeNew
	GskTextNodeNew(font uintptr, glyphs uintptr, color unsafe.Pointer, offset unsafe.Pointer) uintptr
	//c0:fn Sym.GskTransformMatrix
	GskTransformMatrix(next uintptr, matrix unsafe.Pointer) uintptr
	//c0:fn Sym.GskTransformRotate
	GskTransformRotate(next uintptr, angle float32) uintptr
	//c0:fn Sym.GskTransformScale
	GskTransformScale(next uintptr, factorX float32, factorY float32) uintptr
	//c0:fn Sym.GskTransformSkew
	GskTransformSkew(next uintptr, skewX float32, skewY float32) uintptr
	//c0:fn Sym.GskTransformTranslate
	GskTransformTranslate(next uintptr, point unsafe.Pointer) uintptr
	//c0:fn Sym.GskTransformUnref
	GskTransformUnref(self uintptr)
}

//go:build linux && !android

package ffi

import "unsafe"

// cairoSymbols holds the addresses of Cairo's functions.
type cairoSymbols struct {
	CairoAppendPath                    uintptr // cairo_append_path
	CairoArc                           uintptr // cairo_arc
	CairoArcNegative                   uintptr // cairo_arc_negative
	CairoClip                          uintptr // cairo_clip
	CairoClipExtents                   uintptr // cairo_clip_extents
	CairoClosePath                     uintptr // cairo_close_path
	CairoCopyPath                      uintptr // cairo_copy_path
	CairoCreate                        uintptr // cairo_create
	CairoCurveTo                       uintptr // cairo_curve_to
	CairoDestroy                       uintptr // cairo_destroy
	CairoFill                          uintptr // cairo_fill
	CairoFillPreserve                  uintptr // cairo_fill_preserve
	CairoFontOptionsCreate             uintptr // cairo_font_options_create
	CairoFontOptionsGetHintMetrics     uintptr // cairo_font_options_get_hint_metrics
	CairoFontOptionsGetHintStyle       uintptr // cairo_font_options_get_hint_style
	CairoFontOptionsSetHintMetrics     uintptr // cairo_font_options_set_hint_metrics
	CairoFontOptionsSetHintStyle       uintptr // cairo_font_options_set_hint_style
	CairoGetCurrentPoint               uintptr // cairo_get_current_point
	CairoGetMatrix                     uintptr // cairo_get_matrix
	CairoGetSource                     uintptr // cairo_get_source
	CairoGetTarget                     uintptr // cairo_get_target
	CairoIdentityMatrix                uintptr // cairo_identity_matrix
	CairoImageSurfaceCreate            uintptr // cairo_image_surface_create
	CairoImageSurfaceCreateForData     uintptr // cairo_image_surface_create_for_data
	CairoImageSurfaceGetData           uintptr // cairo_image_surface_get_data
	CairoImageSurfaceGetStride         uintptr // cairo_image_surface_get_stride
	CairoLineTo                        uintptr // cairo_line_to
	CairoMask                          uintptr // cairo_mask
	CairoMaskSurface                   uintptr // cairo_mask_surface
	CairoMeshPatternBeginPatch         uintptr // cairo_mesh_pattern_begin_patch
	CairoMeshPatternCurveTo            uintptr // cairo_mesh_pattern_curve_to
	CairoMeshPatternEndPatch           uintptr // cairo_mesh_pattern_end_patch
	CairoMeshPatternLineTo             uintptr // cairo_mesh_pattern_line_to
	CairoMeshPatternMoveTo             uintptr // cairo_mesh_pattern_move_to
	CairoMeshPatternSetCornerColorRgba uintptr // cairo_mesh_pattern_set_corner_color_rgba
	CairoMoveTo                        uintptr // cairo_move_to
	CairoNewPath                       uintptr // cairo_new_path
	CairoNewSubPath                    uintptr // cairo_new_sub_path
	CairoPaint                         uintptr // cairo_paint
	CairoPaintWithAlpha                uintptr // cairo_paint_with_alpha
	CairoPathDestroy                   uintptr // cairo_path_destroy
	CairoPatternAddColorStopRgba       uintptr // cairo_pattern_add_color_stop_rgba
	CairoPatternCreateForSurface       uintptr // cairo_pattern_create_for_surface
	CairoPatternCreateLinear           uintptr // cairo_pattern_create_linear
	CairoPatternCreateMesh             uintptr // cairo_pattern_create_mesh
	CairoPatternCreateRadial           uintptr // cairo_pattern_create_radial
	CairoPatternDestroy                uintptr // cairo_pattern_destroy
	CairoPatternSetExtend              uintptr // cairo_pattern_set_extend
	CairoPatternSetFilter              uintptr // cairo_pattern_set_filter
	CairoPatternSetMatrix              uintptr // cairo_pattern_set_matrix
	CairoPopGroup                      uintptr // cairo_pop_group
	CairoPopGroupToSource              uintptr // cairo_pop_group_to_source
	CairoPushGroup                     uintptr // cairo_push_group
	CairoRectangle                     uintptr // cairo_rectangle
	CairoRegionCreate                  uintptr // cairo_region_create
	CairoRegionDestroy                 uintptr // cairo_region_destroy
	CairoRegionUnionRectangle          uintptr // cairo_region_union_rectangle
	CairoRestore                       uintptr // cairo_restore
	CairoRotate                        uintptr // cairo_rotate
	CairoSave                          uintptr // cairo_save
	CairoScale                         uintptr // cairo_scale
	CairoSetDash                       uintptr // cairo_set_dash
	CairoSetFillRule                   uintptr // cairo_set_fill_rule
	CairoSetLineCap                    uintptr // cairo_set_line_cap
	CairoSetLineJoin                   uintptr // cairo_set_line_join
	CairoSetLineWidth                  uintptr // cairo_set_line_width
	CairoSetMatrix                     uintptr // cairo_set_matrix
	CairoSetMiterLimit                 uintptr // cairo_set_miter_limit
	CairoSetOperator                   uintptr // cairo_set_operator
	CairoSetSource                     uintptr // cairo_set_source
	CairoSetSourceRgba                 uintptr // cairo_set_source_rgba
	CairoSetSourceSurface              uintptr // cairo_set_source_surface
	CairoStroke                        uintptr // cairo_stroke
	CairoStrokePreserve                uintptr // cairo_stroke_preserve
	CairoSurfaceDestroy                uintptr // cairo_surface_destroy
	CairoSurfaceFlush                  uintptr // cairo_surface_flush
	CairoSurfaceGetDeviceOffset        uintptr // cairo_surface_get_device_offset
	CairoSurfaceGetDeviceScale         uintptr // cairo_surface_get_device_scale
	CairoSurfaceMarkDirty              uintptr // cairo_surface_mark_dirty
	CairoSurfaceSetDeviceScale         uintptr // cairo_surface_set_device_scale
	CairoSurfaceStatus                 uintptr // cairo_surface_status
	CairoSurfaceWriteToPng             uintptr // cairo_surface_write_to_png
	CairoTransform                     uintptr // cairo_transform
	CairoTranslate                     uintptr // cairo_translate
}

// cairoLeaves are leaves: Cairo draws into its surfaces, and NSGo sets no user data with a Go destroy function on them.
//
//c0:c noreenter
type cairoLeaves interface {
	//c0:fn Sym.CairoAppendPath
	CairoAppendPath(cr uintptr, path uintptr)
	//c0:fn Sym.CairoArc
	CairoArc(cr uintptr, xc float64, yc float64, radius float64, angle1 float64, angle2 float64)
	//c0:fn Sym.CairoArcNegative
	CairoArcNegative(cr uintptr, xc float64, yc float64, radius float64, angle1 float64, angle2 float64)
	//c0:fn Sym.CairoClip
	CairoClip(cr uintptr)
	//c0:fn Sym.CairoClipExtents
	CairoClipExtents(cr uintptr, x1 *float64, y1 *float64, x2 *float64, y2 *float64)
	//c0:fn Sym.CairoClosePath
	CairoClosePath(cr uintptr)
	//c0:fn Sym.CairoCopyPath
	CairoCopyPath(cr uintptr) uintptr
	//c0:fn Sym.CairoCreate
	CairoCreate(target uintptr) uintptr
	//c0:fn Sym.CairoCurveTo
	CairoCurveTo(cr uintptr, x1 float64, y1 float64, x2 float64, y2 float64, x3 float64, y3 float64)
	//c0:fn Sym.CairoDestroy
	CairoDestroy(cr uintptr)
	//c0:fn Sym.CairoFill
	CairoFill(cr uintptr)
	//c0:fn Sym.CairoFillPreserve
	CairoFillPreserve(cr uintptr)
	//c0:fn Sym.CairoFontOptionsCreate
	CairoFontOptionsCreate() uintptr
	//c0:fn Sym.CairoFontOptionsGetHintMetrics
	CairoFontOptionsGetHintMetrics(options uintptr) int32
	//c0:fn Sym.CairoFontOptionsGetHintStyle
	CairoFontOptionsGetHintStyle(options uintptr) int32
	//c0:fn Sym.CairoFontOptionsSetHintMetrics
	CairoFontOptionsSetHintMetrics(options uintptr, hintMetrics int32)
	//c0:fn Sym.CairoFontOptionsSetHintStyle
	CairoFontOptionsSetHintStyle(options uintptr, hintStyle int32)
	//c0:fn Sym.CairoGetCurrentPoint
	CairoGetCurrentPoint(cr uintptr, x *float64, y *float64)
	//c0:fn Sym.CairoGetMatrix
	CairoGetMatrix(cr uintptr, matrix unsafe.Pointer)
	//c0:fn Sym.CairoGetSource
	CairoGetSource(cr uintptr) uintptr
	//c0:fn Sym.CairoGetTarget
	CairoGetTarget(cr uintptr) uintptr
	//c0:fn Sym.CairoIdentityMatrix
	CairoIdentityMatrix(cr uintptr)
	//c0:fn Sym.CairoImageSurfaceCreate
	CairoImageSurfaceCreate(format int32, width int32, height int32) uintptr
	//c0:fn Sym.CairoImageSurfaceCreateForData
	CairoImageSurfaceCreateForData(data unsafe.Pointer, format int32, width int32, height int32, stride int32) uintptr
	//c0:fn Sym.CairoImageSurfaceGetData
	CairoImageSurfaceGetData(surface uintptr) uintptr
	//c0:fn Sym.CairoImageSurfaceGetStride
	CairoImageSurfaceGetStride(surface uintptr) int32
	//c0:fn Sym.CairoLineTo
	CairoLineTo(cr uintptr, x float64, y float64)
	//c0:fn Sym.CairoMask
	CairoMask(cr uintptr, pattern uintptr)
	//c0:fn Sym.CairoMaskSurface
	CairoMaskSurface(cr uintptr, surface uintptr, surfaceX float64, surfaceY float64)
	//c0:fn Sym.CairoMeshPatternBeginPatch
	CairoMeshPatternBeginPatch(pattern uintptr)
	//c0:fn Sym.CairoMeshPatternCurveTo
	CairoMeshPatternCurveTo(pattern uintptr, x1 float64, y1 float64, x2 float64, y2 float64, x3 float64, y3 float64)
	//c0:fn Sym.CairoMeshPatternEndPatch
	CairoMeshPatternEndPatch(pattern uintptr)
	//c0:fn Sym.CairoMeshPatternLineTo
	CairoMeshPatternLineTo(pattern uintptr, x float64, y float64)
	//c0:fn Sym.CairoMeshPatternMoveTo
	CairoMeshPatternMoveTo(pattern uintptr, x float64, y float64)
	//c0:fn Sym.CairoMeshPatternSetCornerColorRgba
	CairoMeshPatternSetCornerColorRgba(pattern uintptr, cornerNum uint32, red float64, green float64, blue float64, alpha float64)
	//c0:fn Sym.CairoMoveTo
	CairoMoveTo(cr uintptr, x float64, y float64)
	//c0:fn Sym.CairoNewPath
	CairoNewPath(cr uintptr)
	//c0:fn Sym.CairoNewSubPath
	CairoNewSubPath(cr uintptr)
	//c0:fn Sym.CairoPaint
	CairoPaint(cr uintptr)
	//c0:fn Sym.CairoPaintWithAlpha
	CairoPaintWithAlpha(cr uintptr, alpha float64)
	//c0:fn Sym.CairoPathDestroy
	CairoPathDestroy(path uintptr)
	//c0:fn Sym.CairoPatternAddColorStopRgba
	CairoPatternAddColorStopRgba(pattern uintptr, offset float64, red float64, green float64, blue float64, alpha float64)
	//c0:fn Sym.CairoPatternCreateForSurface
	CairoPatternCreateForSurface(surface uintptr) uintptr
	//c0:fn Sym.CairoPatternCreateLinear
	CairoPatternCreateLinear(x0 float64, y0 float64, x1 float64, y1 float64) uintptr
	//c0:fn Sym.CairoPatternCreateMesh
	CairoPatternCreateMesh() uintptr
	//c0:fn Sym.CairoPatternCreateRadial
	CairoPatternCreateRadial(cx0 float64, cy0 float64, radius0 float64, cx1 float64, cy1 float64, radius1 float64) uintptr
	//c0:fn Sym.CairoPatternDestroy
	CairoPatternDestroy(pattern uintptr)
	//c0:fn Sym.CairoPatternSetExtend
	CairoPatternSetExtend(pattern uintptr, extend int32)
	//c0:fn Sym.CairoPatternSetFilter
	CairoPatternSetFilter(pattern uintptr, filter int32)
	//c0:fn Sym.CairoPatternSetMatrix
	CairoPatternSetMatrix(pattern uintptr, matrix unsafe.Pointer)
	//c0:fn Sym.CairoPopGroup
	CairoPopGroup(cr uintptr) uintptr
	//c0:fn Sym.CairoPopGroupToSource
	CairoPopGroupToSource(cr uintptr)
	//c0:fn Sym.CairoPushGroup
	CairoPushGroup(cr uintptr)
	//c0:fn Sym.CairoRectangle
	CairoRectangle(cr uintptr, x float64, y float64, width float64, height float64)
	//c0:fn Sym.CairoRegionCreate
	CairoRegionCreate() uintptr
	//c0:fn Sym.CairoRegionDestroy
	CairoRegionDestroy(region uintptr)
	//c0:fn Sym.CairoRegionUnionRectangle
	CairoRegionUnionRectangle(dst uintptr, rectangle unsafe.Pointer) int32
	//c0:fn Sym.CairoRestore
	CairoRestore(cr uintptr)
	//c0:fn Sym.CairoRotate
	CairoRotate(cr uintptr, angle float64)
	//c0:fn Sym.CairoSave
	CairoSave(cr uintptr)
	//c0:fn Sym.CairoScale
	CairoScale(cr uintptr, sx float64, sy float64)
	//c0:fn Sym.CairoSetDash
	CairoSetDash(cr uintptr, dashes *float64, numDashes int32, offset float64)
	//c0:fn Sym.CairoSetFillRule
	CairoSetFillRule(cr uintptr, fillRule int32)
	//c0:fn Sym.CairoSetLineCap
	CairoSetLineCap(cr uintptr, lineCap int32)
	//c0:fn Sym.CairoSetLineJoin
	CairoSetLineJoin(cr uintptr, lineJoin int32)
	//c0:fn Sym.CairoSetLineWidth
	CairoSetLineWidth(cr uintptr, width float64)
	//c0:fn Sym.CairoSetMatrix
	CairoSetMatrix(cr uintptr, matrix unsafe.Pointer)
	//c0:fn Sym.CairoSetMiterLimit
	CairoSetMiterLimit(cr uintptr, limit float64)
	//c0:fn Sym.CairoSetOperator
	CairoSetOperator(cr uintptr, op int32)
	//c0:fn Sym.CairoSetSource
	CairoSetSource(cr uintptr, source uintptr)
	//c0:fn Sym.CairoSetSourceRgba
	CairoSetSourceRgba(cr uintptr, red float64, green float64, blue float64, alpha float64)
	//c0:fn Sym.CairoSetSourceSurface
	CairoSetSourceSurface(cr uintptr, surface uintptr, x float64, y float64)
	//c0:fn Sym.CairoStroke
	CairoStroke(cr uintptr)
	//c0:fn Sym.CairoStrokePreserve
	CairoStrokePreserve(cr uintptr)
	//c0:fn Sym.CairoSurfaceDestroy
	CairoSurfaceDestroy(surface uintptr)
	//c0:fn Sym.CairoSurfaceFlush
	CairoSurfaceFlush(surface uintptr)
	//c0:fn Sym.CairoSurfaceGetDeviceOffset
	CairoSurfaceGetDeviceOffset(surface uintptr, xOffset *float64, yOffset *float64)
	//c0:fn Sym.CairoSurfaceGetDeviceScale
	CairoSurfaceGetDeviceScale(surface uintptr, xScale *float64, yScale *float64)
	//c0:fn Sym.CairoSurfaceMarkDirty
	CairoSurfaceMarkDirty(surface uintptr)
	//c0:fn Sym.CairoSurfaceSetDeviceScale
	CairoSurfaceSetDeviceScale(surface uintptr, xScale float64, yScale float64)
	//c0:fn Sym.CairoSurfaceStatus
	CairoSurfaceStatus(surface uintptr) int32
	//c0:fn Sym.CairoSurfaceWriteToPng
	CairoSurfaceWriteToPng(surface uintptr, filename *byte) int32
	//c0:fn Sym.CairoTransform
	CairoTransform(cr uintptr, matrix unsafe.Pointer)
	//c0:fn Sym.CairoTranslate
	CairoTranslate(cr uintptr, tx float64, ty float64)
}

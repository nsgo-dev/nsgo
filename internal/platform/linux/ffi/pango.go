//go:build linux && !android

package ffi

import "unsafe"

// pangoSymbols holds the addresses of Pango and HarfBuzz's functions.
type pangoSymbols struct {
	HbBlobDestroy                             uintptr // hb_blob_destroy
	HbBlobGetLength                           uintptr // hb_blob_get_length
	HbFontGetFace                             uintptr // hb_font_get_face
	HbOtColorGlyphGetLayers                   uintptr // hb_ot_color_glyph_get_layers
	HbOtColorGlyphHasPaint                    uintptr // hb_ot_color_glyph_has_paint
	HbOtColorGlyphReferenceSvg                uintptr // hb_ot_color_glyph_reference_svg
	HbOtColorHasLayers                        uintptr // hb_ot_color_has_layers
	HbOtColorHasPaint                         uintptr // hb_ot_color_has_paint
	HbOtColorHasPng                           uintptr // hb_ot_color_has_png
	HbOtColorHasSvg                           uintptr // hb_ot_color_has_svg
	HbVersionString                           uintptr // hb_version_string
	PangoAttrAllowBreaksNew                   uintptr // pango_attr_allow_breaks_new
	PangoAttrFamilyNew                        uintptr // pango_attr_family_new
	PangoAttrFontDescNew                      uintptr // pango_attr_font_desc_new
	PangoAttrFontFeaturesNew                  uintptr // pango_attr_font_features_new
	PangoAttrForegroundAlphaNew               uintptr // pango_attr_foreground_alpha_new
	PangoAttrForegroundNew                    uintptr // pango_attr_foreground_new
	PangoAttrLanguageNew                      uintptr // pango_attr_language_new
	PangoAttrLetterSpacingNew                 uintptr // pango_attr_letter_spacing_new
	PangoAttrLineHeightNew                    uintptr // pango_attr_line_height_new
	PangoAttrLineHeightNewAbsolute            uintptr // pango_attr_line_height_new_absolute
	PangoAttrListInsert                       uintptr // pango_attr_list_insert
	PangoAttrListNew                          uintptr // pango_attr_list_new
	PangoAttrListUnref                        uintptr // pango_attr_list_unref
	PangoAttrRiseNew                          uintptr // pango_attr_rise_new
	PangoAttrShapeNew                         uintptr // pango_attr_shape_new
	PangoAttrSizeNewAbsolute                  uintptr // pango_attr_size_new_absolute
	PangoAttrStrikethroughColorNew            uintptr // pango_attr_strikethrough_color_new
	PangoAttrStrikethroughNew                 uintptr // pango_attr_strikethrough_new
	PangoAttrStyleNew                         uintptr // pango_attr_style_new
	PangoAttrUnderlineNew                     uintptr // pango_attr_underline_new
	PangoAttrWeightNew                        uintptr // pango_attr_weight_new
	PangoCairoContextSetFontOptions           uintptr // pango_cairo_context_set_font_options
	PangoCairoCreateLayout                    uintptr // pango_cairo_create_layout
	PangoCairoFontMapGetDefault               uintptr // pango_cairo_font_map_get_default
	PangoCairoFontMapNew                      uintptr // pango_cairo_font_map_new
	PangoCairoGlyphStringPath                 uintptr // pango_cairo_glyph_string_path
	PangoCairoLayoutPath                      uintptr // pango_cairo_layout_path
	PangoCairoShowGlyphItem                   uintptr // pango_cairo_show_glyph_item
	PangoCairoShowLayout                      uintptr // pango_cairo_show_layout
	PangoCairoUpdateContext                   uintptr // pango_cairo_update_context
	PangoCairoUpdateLayout                    uintptr // pango_cairo_update_layout
	PangoContextGetBaseDir                    uintptr // pango_context_get_base_dir
	PangoContextGetFontMap                    uintptr // pango_context_get_font_map
	PangoContextGetMetrics                    uintptr // pango_context_get_metrics
	PangoContextSetBaseDir                    uintptr // pango_context_set_base_dir
	PangoContextSetRoundGlyphPositions        uintptr // pango_context_set_round_glyph_positions
	PangoFcFontMapConfigChanged               uintptr // pango_fc_font_map_config_changed
	PangoFontDescribeWithAbsoluteSize         uintptr // pango_font_describe_with_absolute_size
	PangoFontDescriptionFree                  uintptr // pango_font_description_free
	PangoFontDescriptionFromString            uintptr // pango_font_description_from_string
	PangoFontDescriptionGetFamily             uintptr // pango_font_description_get_family
	PangoFontDescriptionNew                   uintptr // pango_font_description_new
	PangoFontDescriptionSetAbsoluteSize       uintptr // pango_font_description_set_absolute_size
	PangoFontDescriptionSetFamily             uintptr // pango_font_description_set_family
	PangoFontDescriptionSetStyle              uintptr // pango_font_description_set_style
	PangoFontDescriptionSetVariations         uintptr // pango_font_description_set_variations
	PangoFontDescriptionSetWeight             uintptr // pango_font_description_set_weight
	PangoFontDescriptionToString              uintptr // pango_font_description_to_string
	PangoFontGetFontMap                       uintptr // pango_font_get_font_map
	PangoFontGetHbFont                        uintptr // pango_font_get_hb_font
	PangoFontGetMetrics                       uintptr // pango_font_get_metrics
	PangoFontMapCreateContext                 uintptr // pango_font_map_create_context
	PangoFontMapLoadFont                      uintptr // pango_font_map_load_font
	PangoFontMapReloadFont                    uintptr // pango_font_map_reload_font
	PangoFontMetricsGetDescent                uintptr // pango_font_metrics_get_descent
	PangoFontMetricsGetStrikethroughPosition  uintptr // pango_font_metrics_get_strikethrough_position
	PangoFontMetricsGetStrikethroughThickness uintptr // pango_font_metrics_get_strikethrough_thickness
	PangoFontMetricsGetUnderlinePosition      uintptr // pango_font_metrics_get_underline_position
	PangoFontMetricsGetUnderlineThickness     uintptr // pango_font_metrics_get_underline_thickness
	PangoFontMetricsUnref                     uintptr // pango_font_metrics_unref
	PangoGlyphStringFree                      uintptr // pango_glyph_string_free
	PangoGlyphStringNew                       uintptr // pango_glyph_string_new
	PangoGlyphStringSetSize                   uintptr // pango_glyph_string_set_size
	PangoItemGetCharOffset                    uintptr // pango_item_get_char_offset
	PangoLanguageFromString                   uintptr // pango_language_from_string
	PangoLayoutContextChanged                 uintptr // pango_layout_context_changed
	PangoLayoutGetBaseline                    uintptr // pango_layout_get_baseline
	PangoLayoutGetContext                     uintptr // pango_layout_get_context
	PangoLayoutGetExtents                     uintptr // pango_layout_get_extents
	PangoLayoutGetIter                        uintptr // pango_layout_get_iter
	PangoLayoutGetLineCount                   uintptr // pango_layout_get_line_count
	PangoLayoutGetSize                        uintptr // pango_layout_get_size
	PangoLayoutGetText                        uintptr // pango_layout_get_text
	PangoLayoutIndexToPos                     uintptr // pango_layout_index_to_pos
	PangoLayoutIterFree                       uintptr // pango_layout_iter_free
	PangoLayoutIterGetBaseline                uintptr // pango_layout_iter_get_baseline
	PangoLayoutIterGetClusterExtents          uintptr // pango_layout_iter_get_cluster_extents
	PangoLayoutIterGetIndex                   uintptr // pango_layout_iter_get_index
	PangoLayoutIterGetLineExtents             uintptr // pango_layout_iter_get_line_extents
	PangoLayoutIterGetLineReadonly            uintptr // pango_layout_iter_get_line_readonly
	PangoLayoutIterGetRunBaseline             uintptr // pango_layout_iter_get_run_baseline
	PangoLayoutIterGetRunExtents              uintptr // pango_layout_iter_get_run_extents
	PangoLayoutIterGetRunReadonly             uintptr // pango_layout_iter_get_run_readonly
	PangoLayoutIterNextCluster                uintptr // pango_layout_iter_next_cluster
	PangoLayoutIterNextLine                   uintptr // pango_layout_iter_next_line
	PangoLayoutIterNextRun                    uintptr // pango_layout_iter_next_run
	PangoLayoutLineGetXRanges                 uintptr // pango_layout_line_get_x_ranges
	PangoLayoutNew                            uintptr // pango_layout_new
	PangoLayoutSetAlignment                   uintptr // pango_layout_set_alignment
	PangoLayoutSetAttributes                  uintptr // pango_layout_set_attributes
	PangoLayoutSetAutoDir                     uintptr // pango_layout_set_auto_dir
	PangoLayoutSetEllipsize                   uintptr // pango_layout_set_ellipsize
	PangoLayoutSetFontDescription             uintptr // pango_layout_set_font_description
	PangoLayoutSetHeight                      uintptr // pango_layout_set_height
	PangoLayoutSetIndent                      uintptr // pango_layout_set_indent
	PangoLayoutSetJustify                     uintptr // pango_layout_set_justify
	PangoLayoutSetSpacing                     uintptr // pango_layout_set_spacing
	PangoLayoutSetText                        uintptr // pango_layout_set_text
	PangoLayoutSetWidth                       uintptr // pango_layout_set_width
	PangoLayoutSetWrap                        uintptr // pango_layout_set_wrap
	PangoLayoutXyToIndex                      uintptr // pango_layout_xy_to_index
}

// pangoLeaves are leaves: Pango shapes and measures with HarfBuzz, Fontconfig and Cairo, and NSGo implements none of its classes.
//
//c0:c noreenter
type pangoLeaves interface {
	//c0:fn Sym.HbBlobDestroy
	HbBlobDestroy(blob uintptr)
	//c0:fn Sym.HbBlobGetLength
	HbBlobGetLength(blob uintptr) uint32
	//c0:fn Sym.HbFontGetFace
	HbFontGetFace(font uintptr) uintptr
	//c0:fn Sym.HbOtColorGlyphGetLayers
	HbOtColorGlyphGetLayers(face uintptr, glyph uint32, start uint32, count *uint32, layers uintptr) uint32
	//c0:fn Sym.HbOtColorGlyphHasPaint
	HbOtColorGlyphHasPaint(face uintptr, glyph uint32) int32
	//c0:fn Sym.HbOtColorGlyphReferenceSvg
	HbOtColorGlyphReferenceSvg(face uintptr, glyph uint32) uintptr
	//c0:fn Sym.HbOtColorHasLayers
	HbOtColorHasLayers(face uintptr) int32
	//c0:fn Sym.HbOtColorHasPaint
	HbOtColorHasPaint(face uintptr) int32
	//c0:fn Sym.HbOtColorHasPng
	HbOtColorHasPng(face uintptr) int32
	//c0:fn Sym.HbOtColorHasSvg
	HbOtColorHasSvg(face uintptr) int32
	//c0:fn Sym.HbVersionString
	HbVersionString() uintptr
	//c0:fn Sym.PangoAttrAllowBreaksNew
	PangoAttrAllowBreaksNew(a0 int32) uintptr
	//c0:fn Sym.PangoAttrFamilyNew
	PangoAttrFamilyNew(a0 *byte) uintptr
	//c0:fn Sym.PangoAttrFontDescNew
	PangoAttrFontDescNew(a0 uintptr) uintptr
	//c0:fn Sym.PangoAttrFontFeaturesNew
	PangoAttrFontFeaturesNew(a0 *byte) uintptr
	//c0:fn Sym.PangoAttrForegroundAlphaNew
	PangoAttrForegroundAlphaNew(a0 uint16) uintptr
	//c0:fn Sym.PangoAttrForegroundNew
	PangoAttrForegroundNew(a0 uint16, a1 uint16, a2 uint16) uintptr
	//c0:fn Sym.PangoAttrLanguageNew
	PangoAttrLanguageNew(a0 uintptr) uintptr
	//c0:fn Sym.PangoAttrLetterSpacingNew
	PangoAttrLetterSpacingNew(a0 int32) uintptr
	//c0:fn Sym.PangoAttrLineHeightNew
	PangoAttrLineHeightNew(a0 int32) uintptr
	//c0:fn Sym.PangoAttrLineHeightNewAbsolute
	PangoAttrLineHeightNewAbsolute(a0 int32) uintptr
	//c0:fn Sym.PangoAttrListInsert
	PangoAttrListInsert(a0 uintptr, a1 uintptr)
	//c0:fn Sym.PangoAttrListNew
	PangoAttrListNew() uintptr
	//c0:fn Sym.PangoAttrListUnref
	PangoAttrListUnref(a0 uintptr)
	//c0:fn Sym.PangoAttrRiseNew
	PangoAttrRiseNew(a0 int32) uintptr
	//c0:fn Sym.PangoAttrShapeNew
	PangoAttrShapeNew(a0 unsafe.Pointer, a1 unsafe.Pointer) uintptr
	//c0:fn Sym.PangoAttrSizeNewAbsolute
	PangoAttrSizeNewAbsolute(a0 int32) uintptr
	//c0:fn Sym.PangoAttrStrikethroughColorNew
	PangoAttrStrikethroughColorNew(a0 uint16, a1 uint16, a2 uint16) uintptr
	//c0:fn Sym.PangoAttrStrikethroughNew
	PangoAttrStrikethroughNew(a0 int32) uintptr
	//c0:fn Sym.PangoAttrStyleNew
	PangoAttrStyleNew(a0 int32) uintptr
	//c0:fn Sym.PangoAttrUnderlineNew
	PangoAttrUnderlineNew(a0 int32) uintptr
	//c0:fn Sym.PangoAttrWeightNew
	PangoAttrWeightNew(a0 int32) uintptr
	//c0:fn Sym.PangoCairoContextSetFontOptions
	PangoCairoContextSetFontOptions(context uintptr, options uintptr)
	//c0:fn Sym.PangoCairoCreateLayout
	PangoCairoCreateLayout(a0 uintptr) uintptr
	//c0:fn Sym.PangoCairoFontMapGetDefault
	PangoCairoFontMapGetDefault() uintptr
	//c0:fn Sym.PangoCairoFontMapNew
	PangoCairoFontMapNew() uintptr
	//c0:fn Sym.PangoCairoGlyphStringPath
	PangoCairoGlyphStringPath(cr uintptr, font uintptr, glyphs uintptr)
	//c0:fn Sym.PangoCairoLayoutPath
	PangoCairoLayoutPath(cr uintptr, layout uintptr)
	//c0:fn Sym.PangoCairoShowGlyphItem
	PangoCairoShowGlyphItem(a0 uintptr, a1 uintptr, a2 uintptr)
	//c0:fn Sym.PangoCairoShowLayout
	PangoCairoShowLayout(a0 uintptr, a1 uintptr)
	//c0:fn Sym.PangoCairoUpdateContext
	PangoCairoUpdateContext(a0 uintptr, a1 uintptr)
	//c0:fn Sym.PangoCairoUpdateLayout
	PangoCairoUpdateLayout(a0 uintptr, a1 uintptr)
	//c0:fn Sym.PangoContextGetBaseDir
	PangoContextGetBaseDir(context uintptr) int32
	//c0:fn Sym.PangoContextGetFontMap
	PangoContextGetFontMap(context uintptr) uintptr
	//c0:fn Sym.PangoContextGetMetrics
	PangoContextGetMetrics(context uintptr, desc uintptr, language uintptr) uintptr
	//c0:fn Sym.PangoContextSetBaseDir
	PangoContextSetBaseDir(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoContextSetRoundGlyphPositions
	PangoContextSetRoundGlyphPositions(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoFcFontMapConfigChanged
	PangoFcFontMapConfigChanged(fontMap uintptr)
	//c0:fn Sym.PangoFontDescribeWithAbsoluteSize
	PangoFontDescribeWithAbsoluteSize(a0 uintptr) uintptr
	//c0:fn Sym.PangoFontDescriptionFree
	PangoFontDescriptionFree(a0 uintptr)
	//c0:fn Sym.PangoFontDescriptionFromString
	PangoFontDescriptionFromString(a0 *byte) uintptr
	//c0:fn Sym.PangoFontDescriptionGetFamily
	PangoFontDescriptionGetFamily(a0 uintptr) uintptr
	//c0:fn Sym.PangoFontDescriptionNew
	PangoFontDescriptionNew() uintptr
	//c0:fn Sym.PangoFontDescriptionSetAbsoluteSize
	PangoFontDescriptionSetAbsoluteSize(a0 uintptr, a1 float64)
	//c0:fn Sym.PangoFontDescriptionSetFamily
	PangoFontDescriptionSetFamily(a0 uintptr, a1 *byte)
	//c0:fn Sym.PangoFontDescriptionSetStyle
	PangoFontDescriptionSetStyle(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoFontDescriptionSetVariations
	PangoFontDescriptionSetVariations(a0 uintptr, a1 *byte)
	//c0:fn Sym.PangoFontDescriptionSetWeight
	PangoFontDescriptionSetWeight(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoFontDescriptionToString
	PangoFontDescriptionToString(a0 uintptr) uintptr
	//c0:fn Sym.PangoFontGetFontMap
	PangoFontGetFontMap(a0 uintptr) uintptr
	//c0:fn Sym.PangoFontGetHbFont
	PangoFontGetHbFont(font uintptr) uintptr
	//c0:fn Sym.PangoFontGetMetrics
	PangoFontGetMetrics(font uintptr, language uintptr) uintptr
	//c0:fn Sym.PangoFontMapCreateContext
	PangoFontMapCreateContext(a0 uintptr) uintptr
	//c0:fn Sym.PangoFontMapLoadFont
	PangoFontMapLoadFont(a0 uintptr, a1 uintptr, a2 uintptr) uintptr
	//c0:fn Sym.PangoFontMapReloadFont
	PangoFontMapReloadFont(a0 uintptr, a1 uintptr, a2 float64, a3 uintptr, a4 uintptr) uintptr
	//c0:fn Sym.PangoFontMetricsGetDescent
	PangoFontMetricsGetDescent(a0 uintptr) int32
	//c0:fn Sym.PangoFontMetricsGetStrikethroughPosition
	PangoFontMetricsGetStrikethroughPosition(a0 uintptr) int32
	//c0:fn Sym.PangoFontMetricsGetStrikethroughThickness
	PangoFontMetricsGetStrikethroughThickness(a0 uintptr) int32
	//c0:fn Sym.PangoFontMetricsGetUnderlinePosition
	PangoFontMetricsGetUnderlinePosition(a0 uintptr) int32
	//c0:fn Sym.PangoFontMetricsGetUnderlineThickness
	PangoFontMetricsGetUnderlineThickness(a0 uintptr) int32
	//c0:fn Sym.PangoFontMetricsUnref
	PangoFontMetricsUnref(a0 uintptr)
	//c0:fn Sym.PangoGlyphStringFree
	PangoGlyphStringFree(a0 uintptr)
	//c0:fn Sym.PangoGlyphStringNew
	PangoGlyphStringNew() uintptr
	//c0:fn Sym.PangoGlyphStringSetSize
	PangoGlyphStringSetSize(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoItemGetCharOffset
	PangoItemGetCharOffset(a0 unsafe.Pointer) int32
	//c0:fn Sym.PangoLanguageFromString
	PangoLanguageFromString(a0 *byte) uintptr
	//c0:fn Sym.PangoLayoutContextChanged
	PangoLayoutContextChanged(a0 uintptr)
	//c0:fn Sym.PangoLayoutGetBaseline
	PangoLayoutGetBaseline(a0 uintptr) int32
	//c0:fn Sym.PangoLayoutGetContext
	PangoLayoutGetContext(a0 uintptr) uintptr
	//c0:fn Sym.PangoLayoutGetExtents
	PangoLayoutGetExtents(a0 uintptr, a1 unsafe.Pointer, a2 unsafe.Pointer)
	//c0:fn Sym.PangoLayoutGetIter
	PangoLayoutGetIter(a0 uintptr) uintptr
	//c0:fn Sym.PangoLayoutGetLineCount
	PangoLayoutGetLineCount(a0 uintptr) int32
	//c0:fn Sym.PangoLayoutGetSize
	PangoLayoutGetSize(a0 uintptr, a1 *int32, a2 *int32)
	//c0:fn Sym.PangoLayoutGetText
	PangoLayoutGetText(a0 uintptr) uintptr
	//c0:fn Sym.PangoLayoutIndexToPos
	PangoLayoutIndexToPos(a0 uintptr, a1 int32, a2 unsafe.Pointer)
	//c0:fn Sym.PangoLayoutIterFree
	PangoLayoutIterFree(a0 uintptr)
	//c0:fn Sym.PangoLayoutIterGetBaseline
	PangoLayoutIterGetBaseline(a0 uintptr) int32
	//c0:fn Sym.PangoLayoutIterGetClusterExtents
	PangoLayoutIterGetClusterExtents(a0 uintptr, a1 unsafe.Pointer, a2 unsafe.Pointer)
	//c0:fn Sym.PangoLayoutIterGetIndex
	PangoLayoutIterGetIndex(a0 uintptr) int32
	//c0:fn Sym.PangoLayoutIterGetLineExtents
	PangoLayoutIterGetLineExtents(a0 uintptr, a1 unsafe.Pointer, a2 unsafe.Pointer)
	//c0:fn Sym.PangoLayoutIterGetLineReadonly
	PangoLayoutIterGetLineReadonly(a0 uintptr) uintptr
	//c0:fn Sym.PangoLayoutIterGetRunBaseline
	PangoLayoutIterGetRunBaseline(a0 uintptr) int32
	//c0:fn Sym.PangoLayoutIterGetRunExtents
	PangoLayoutIterGetRunExtents(a0 uintptr, a1 unsafe.Pointer, a2 unsafe.Pointer)
	//c0:fn Sym.PangoLayoutIterGetRunReadonly
	PangoLayoutIterGetRunReadonly(a0 uintptr) uintptr
	//c0:fn Sym.PangoLayoutIterNextCluster
	PangoLayoutIterNextCluster(a0 uintptr) int32
	//c0:fn Sym.PangoLayoutIterNextLine
	PangoLayoutIterNextLine(a0 uintptr) int32
	//c0:fn Sym.PangoLayoutIterNextRun
	PangoLayoutIterNextRun(a0 uintptr) int32
	//c0:fn Sym.PangoLayoutLineGetXRanges
	PangoLayoutLineGetXRanges(a0 uintptr, a1 int32, a2 int32, a3 *uintptr, a4 *int32)
	//c0:fn Sym.PangoLayoutNew
	PangoLayoutNew(a0 uintptr) uintptr
	//c0:fn Sym.PangoLayoutSetAlignment
	PangoLayoutSetAlignment(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoLayoutSetAttributes
	PangoLayoutSetAttributes(a0 uintptr, a1 uintptr)
	//c0:fn Sym.PangoLayoutSetAutoDir
	PangoLayoutSetAutoDir(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoLayoutSetEllipsize
	PangoLayoutSetEllipsize(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoLayoutSetFontDescription
	PangoLayoutSetFontDescription(a0 uintptr, a1 uintptr)
	//c0:fn Sym.PangoLayoutSetHeight
	PangoLayoutSetHeight(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoLayoutSetIndent
	PangoLayoutSetIndent(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoLayoutSetJustify
	PangoLayoutSetJustify(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoLayoutSetSpacing
	PangoLayoutSetSpacing(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoLayoutSetText
	PangoLayoutSetText(a0 uintptr, a1 *byte, a2 int32)
	//c0:fn Sym.PangoLayoutSetWidth
	PangoLayoutSetWidth(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoLayoutSetWrap
	PangoLayoutSetWrap(a0 uintptr, a1 int32)
	//c0:fn Sym.PangoLayoutXyToIndex
	PangoLayoutXyToIndex(a0 uintptr, a1 int32, a2 int32, a3 *int32, a4 *int32) int32
}

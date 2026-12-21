//go:build linux && !android

package ffi

import "unsafe"

// atspiSymbols holds the addresses of AT-SPI's functions.
type atspiSymbols struct {
	AtspiAccessibleClearCache      uintptr // atspi_accessible_clear_cache
	AtspiAccessibleGetAttributes   uintptr // atspi_accessible_get_attributes
	AtspiAccessibleGetChildAtIndex uintptr // atspi_accessible_get_child_at_index
	AtspiAccessibleGetChildCount   uintptr // atspi_accessible_get_child_count
	AtspiAccessibleGetDescription  uintptr // atspi_accessible_get_description
	AtspiAccessibleGetName         uintptr // atspi_accessible_get_name
	AtspiAccessibleGetRelationSet  uintptr // atspi_accessible_get_relation_set
	AtspiAccessibleGetRoleName     uintptr // atspi_accessible_get_role_name
	AtspiAccessibleGetStateSet     uintptr // atspi_accessible_get_state_set
	AtspiAccessibleGetTextIface    uintptr // atspi_accessible_get_text_iface
	AtspiComponentGetExtents       uintptr // atspi_component_get_extents
	AtspiGetDesktop                uintptr // atspi_get_desktop
	AtspiInit                      uintptr // atspi_init
	AtspiRelationGetNTargets       uintptr // atspi_relation_get_n_targets
	AtspiRelationGetRelationType   uintptr // atspi_relation_get_relation_type
	AtspiRelationGetTarget         uintptr // atspi_relation_get_target
	AtspiStateSetContains          uintptr // atspi_state_set_contains
	AtspiTextGetCaretOffset        uintptr // atspi_text_get_caret_offset
	AtspiTextGetCharacterCount     uintptr // atspi_text_get_character_count
	AtspiTextGetNSelections        uintptr // atspi_text_get_n_selections
	AtspiTextGetRangeExtents       uintptr // atspi_text_get_range_extents
	AtspiTextGetSelection          uintptr // atspi_text_get_selection
	AtspiTextGetStringAtOffset     uintptr // atspi_text_get_string_at_offset
	AtspiTextGetText               uintptr // atspi_text_get_text
}

// atspiCalls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type atspiCalls interface {
	//c0:fn Sym.AtspiAccessibleClearCache
	AtspiAccessibleClearCache(a0 uintptr)
	//c0:fn Sym.AtspiAccessibleGetAttributes
	AtspiAccessibleGetAttributes(a0 uintptr, a1 *uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetChildAtIndex
	AtspiAccessibleGetChildAtIndex(a0 uintptr, a1 int32, a2 *uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetChildCount
	AtspiAccessibleGetChildCount(a0 uintptr, a1 *uintptr) int32
	//c0:fn Sym.AtspiAccessibleGetDescription
	AtspiAccessibleGetDescription(a0 uintptr, a1 *uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetName
	AtspiAccessibleGetName(a0 uintptr, a1 *uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetRelationSet
	AtspiAccessibleGetRelationSet(a0 uintptr, a1 *uintptr) unsafe.Pointer
	//c0:fn Sym.AtspiAccessibleGetRoleName
	AtspiAccessibleGetRoleName(a0 uintptr, a1 *uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetStateSet
	AtspiAccessibleGetStateSet(a0 uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetTextIface
	AtspiAccessibleGetTextIface(a0 uintptr) uintptr
	//c0:fn Sym.AtspiComponentGetExtents
	AtspiComponentGetExtents(a0 uintptr, a1 int32, a2 *uintptr) unsafe.Pointer
	//c0:fn Sym.AtspiGetDesktop
	AtspiGetDesktop(a0 int32) uintptr
	//c0:fn Sym.AtspiInit
	AtspiInit() int32
	//c0:fn Sym.AtspiRelationGetNTargets
	AtspiRelationGetNTargets(a0 uintptr) int32
	//c0:fn Sym.AtspiRelationGetRelationType
	AtspiRelationGetRelationType(a0 uintptr) int32
	//c0:fn Sym.AtspiRelationGetTarget
	AtspiRelationGetTarget(a0 uintptr, a1 int32) uintptr
	//c0:fn Sym.AtspiStateSetContains
	AtspiStateSetContains(a0 uintptr, a1 int32) int32
	//c0:fn Sym.AtspiTextGetCaretOffset
	AtspiTextGetCaretOffset(a0 uintptr, a1 *uintptr) int32
	//c0:fn Sym.AtspiTextGetCharacterCount
	AtspiTextGetCharacterCount(a0 uintptr, a1 *uintptr) int32
	//c0:fn Sym.AtspiTextGetNSelections
	AtspiTextGetNSelections(a0 uintptr, a1 *uintptr) int32
	//c0:fn Sym.AtspiTextGetRangeExtents
	AtspiTextGetRangeExtents(a0 uintptr, a1 int32, a2 int32, a3 int32, a4 *uintptr) *[4]int32
	//c0:fn Sym.AtspiTextGetSelection
	AtspiTextGetSelection(a0 uintptr, a1 int32, a2 *uintptr) *[2]int32
	//c0:fn Sym.AtspiTextGetStringAtOffset
	AtspiTextGetStringAtOffset(a0 uintptr, a1 int32, a2 int32, a3 *uintptr) unsafe.Pointer
	//c0:fn Sym.AtspiTextGetText
	AtspiTextGetText(a0 uintptr, a1 int32, a2 int32, a3 *uintptr) uintptr
}

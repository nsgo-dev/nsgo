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
	AtspiAccessibleClearCache(obj uintptr)
	//c0:fn Sym.AtspiAccessibleGetAttributes
	AtspiAccessibleGetAttributes(obj uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetChildAtIndex
	AtspiAccessibleGetChildAtIndex(obj uintptr, childIndex int32, errorArg *uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetChildCount
	AtspiAccessibleGetChildCount(obj uintptr, errorArg *uintptr) int32
	//c0:fn Sym.AtspiAccessibleGetDescription
	AtspiAccessibleGetDescription(obj uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetName
	AtspiAccessibleGetName(obj uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetRelationSet
	AtspiAccessibleGetRelationSet(obj uintptr, errorArg *uintptr) unsafe.Pointer
	//c0:fn Sym.AtspiAccessibleGetRoleName
	AtspiAccessibleGetRoleName(obj uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetStateSet
	AtspiAccessibleGetStateSet(obj uintptr) uintptr
	//c0:fn Sym.AtspiAccessibleGetTextIface
	AtspiAccessibleGetTextIface(obj uintptr) uintptr
	//c0:fn Sym.AtspiComponentGetExtents
	AtspiComponentGetExtents(obj uintptr, ctype int32, errorArg *uintptr) unsafe.Pointer
	//c0:fn Sym.AtspiGetDesktop
	AtspiGetDesktop(i int32) uintptr
	//c0:fn Sym.AtspiInit
	AtspiInit() int32
	//c0:fn Sym.AtspiRelationGetNTargets
	AtspiRelationGetNTargets(obj uintptr) int32
	//c0:fn Sym.AtspiRelationGetRelationType
	AtspiRelationGetRelationType(obj uintptr) int32
	//c0:fn Sym.AtspiRelationGetTarget
	AtspiRelationGetTarget(obj uintptr, i int32) uintptr
	//c0:fn Sym.AtspiStateSetContains
	AtspiStateSetContains(set uintptr, state int32) int32
	//c0:fn Sym.AtspiTextGetCaretOffset
	AtspiTextGetCaretOffset(obj uintptr, errorArg *uintptr) int32
	//c0:fn Sym.AtspiTextGetCharacterCount
	AtspiTextGetCharacterCount(obj uintptr, errorArg *uintptr) int32
	//c0:fn Sym.AtspiTextGetNSelections
	AtspiTextGetNSelections(obj uintptr, errorArg *uintptr) int32
	//c0:fn Sym.AtspiTextGetRangeExtents
	AtspiTextGetRangeExtents(obj uintptr, startOffset int32, endOffset int32, typ int32, errorArg *uintptr) *[4]int32
	//c0:fn Sym.AtspiTextGetSelection
	AtspiTextGetSelection(obj uintptr, selectionNum int32, errorArg *uintptr) *[2]int32
	//c0:fn Sym.AtspiTextGetStringAtOffset
	AtspiTextGetStringAtOffset(obj uintptr, offset int32, granularity int32, errorArg *uintptr) unsafe.Pointer
	//c0:fn Sym.AtspiTextGetText
	AtspiTextGetText(obj uintptr, startOffset int32, endOffset int32, errorArg *uintptr) uintptr
}

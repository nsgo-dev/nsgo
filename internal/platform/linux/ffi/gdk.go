//go:build linux && !android

package ffi

import "unsafe"

// gdkSymbols holds the addresses of GDK's functions.
type gdkSymbols struct {
	GdkButtonEventGetButton            uintptr // gdk_button_event_get_button
	GdkClipboardGetContent             uintptr // gdk_clipboard_get_content
	GdkClipboardGetFormats             uintptr // gdk_clipboard_get_formats
	GdkClipboardReadAsync              uintptr // gdk_clipboard_read_async
	GdkClipboardReadFinish             uintptr // gdk_clipboard_read_finish
	GdkClipboardReadTextAsync          uintptr // gdk_clipboard_read_text_async
	GdkClipboardReadTextFinish         uintptr // gdk_clipboard_read_text_finish
	GdkClipboardReadTextureAsync       uintptr // gdk_clipboard_read_texture_async
	GdkClipboardReadTextureFinish      uintptr // gdk_clipboard_read_texture_finish
	GdkClipboardReadValueAsync         uintptr // gdk_clipboard_read_value_async
	GdkClipboardReadValueFinish        uintptr // gdk_clipboard_read_value_finish
	GdkClipboardSetContent             uintptr // gdk_clipboard_set_content
	GdkClipboardSetText                uintptr // gdk_clipboard_set_text
	GdkClipboardSetTexture             uintptr // gdk_clipboard_set_texture
	GdkContentFormatsContainGtype      uintptr // gdk_content_formats_contain_gtype
	GdkContentFormatsContainMimeType   uintptr // gdk_content_formats_contain_mime_type
	GdkContentFormatsGetMimeTypes      uintptr // gdk_content_formats_get_mime_types
	GdkContentProviderNewForBytes      uintptr // gdk_content_provider_new_for_bytes
	GdkContentProviderNewForValue      uintptr // gdk_content_provider_new_for_value
	GdkContentProviderNewUnion         uintptr // gdk_content_provider_new_union
	GdkCursorGetName                   uintptr // gdk_cursor_get_name
	GdkCursorNewFromName               uintptr // gdk_cursor_new_from_name
	GdkCursorNewFromTexture            uintptr // gdk_cursor_new_from_texture
	GdkDeviceGetActiveLayoutIndex      uintptr // gdk_device_get_active_layout_index
	GdkDeviceGetSource                 uintptr // gdk_device_get_source
	GdkDeviceGetSurfaceAtPosition      uintptr // gdk_device_get_surface_at_position
	GdkDeviceToolGetToolType           uintptr // gdk_device_tool_get_tool_type
	GdkDisplayCreateGlContext          uintptr // gdk_display_create_gl_context
	GdkDisplayGetClipboard             uintptr // gdk_display_get_clipboard
	GdkDisplayGetDefault               uintptr // gdk_display_get_default
	GdkDisplayGetDefaultSeat           uintptr // gdk_display_get_default_seat
	GdkDisplayGetMonitorAtSurface      uintptr // gdk_display_get_monitor_at_surface
	GdkDisplayGetMonitors              uintptr // gdk_display_get_monitors
	GdkDisplayIsComposited             uintptr // gdk_display_is_composited
	GdkDisplayIsRgba                   uintptr // gdk_display_is_rgba
	GdkDisplayManagerGet               uintptr // gdk_display_manager_get
	GdkDisplayManagerSetDefaultDisplay uintptr // gdk_display_manager_set_default_display
	GdkDisplayMapKeyval                uintptr // gdk_display_map_keyval
	GdkDisplayOpen                     uintptr // gdk_display_open
	GdkDisplaySync                     uintptr // gdk_display_sync
	GdkDisplayTranslateKey             uintptr // gdk_display_translate_key
	GdkDragBegin                       uintptr // gdk_drag_begin
	GdkDragDropDone                    uintptr // gdk_drag_drop_done
	GdkDragGetSelectedAction           uintptr // gdk_drag_get_selected_action
	GdkDropFinish                      uintptr // gdk_drop_finish
	GdkDropGetActions                  uintptr // gdk_drop_get_actions
	GdkDropGetDrag                     uintptr // gdk_drop_get_drag
	GdkDropGetFormats                  uintptr // gdk_drop_get_formats
	GdkDropReadAsync                   uintptr // gdk_drop_read_async
	GdkDropReadFinish                  uintptr // gdk_drop_read_finish
	GdkEventGetAxis                    uintptr // gdk_event_get_axis
	GdkEventGetDevice                  uintptr // gdk_event_get_device
	GdkEventGetDeviceTool              uintptr // gdk_event_get_device_tool
	GdkEventGetEventSequence           uintptr // gdk_event_get_event_sequence
	GdkEventGetEventType               uintptr // gdk_event_get_event_type
	GdkEventGetHistory                 uintptr // gdk_event_get_history
	GdkEventGetModifierState           uintptr // gdk_event_get_modifier_state
	GdkEventGetPosition                uintptr // gdk_event_get_position
	GdkEventGetSurface                 uintptr // gdk_event_get_surface
	GdkEventGetTime                    uintptr // gdk_event_get_time
	GdkEventRef                        uintptr // gdk_event_ref
	GdkEventUnref                      uintptr // gdk_event_unref
	GdkFileListGetFiles                uintptr // gdk_file_list_get_files
	GdkFileListGetType                 uintptr // gdk_file_list_get_type
	GdkFileListNewFromArray            uintptr // gdk_file_list_new_from_array
	GdkFrameClockGetFrameCounter       uintptr // gdk_frame_clock_get_frame_counter
	GdkFrameClockGetFrameTime          uintptr // gdk_frame_clock_get_frame_time
	GdkFrameClockGetRefreshInfo        uintptr // gdk_frame_clock_get_refresh_info
	GdkGlContextClearCurrent           uintptr // gdk_gl_context_clear_current
	GdkGlContextGetCurrent             uintptr // gdk_gl_context_get_current
	GdkGlContextGetUseEs               uintptr // gdk_gl_context_get_use_es
	GdkGlContextMakeCurrent            uintptr // gdk_gl_context_make_current
	GdkGlContextRealize                uintptr // gdk_gl_context_realize
	GdkGlContextSetAllowedApis         uintptr // gdk_gl_context_set_allowed_apis
	GdkKeyEventGetKeycode              uintptr // gdk_key_event_get_keycode
	GdkKeyEventGetLayout               uintptr // gdk_key_event_get_layout
	GdkKeyvalToUnicode                 uintptr // gdk_keyval_to_unicode
	GdkMemoryTextureNew                uintptr // gdk_memory_texture_new
	GdkMonitorGetConnector             uintptr // gdk_monitor_get_connector
	GdkMonitorGetGeometry              uintptr // gdk_monitor_get_geometry
	GdkMonitorGetRefreshRate           uintptr // gdk_monitor_get_refresh_rate
	GdkMonitorGetScale                 uintptr // gdk_monitor_get_scale
	GdkMonitorGetScaleFactor           uintptr // gdk_monitor_get_scale_factor
	GdkPaintableGetIntrinsicHeight     uintptr // gdk_paintable_get_intrinsic_height
	GdkPaintableGetIntrinsicWidth      uintptr // gdk_paintable_get_intrinsic_width
	GdkPaintableGetType                uintptr // gdk_paintable_get_type
	GdkPaintableInvalidateContents     uintptr // gdk_paintable_invalidate_contents
	GdkPaintableInvalidateSize         uintptr // gdk_paintable_invalidate_size
	GdkPaintableSnapshot               uintptr // gdk_paintable_snapshot
	GdkPopupGetPositionX               uintptr // gdk_popup_get_position_x
	GdkPopupGetPositionY               uintptr // gdk_popup_get_position_y
	GdkPopupGetRectAnchor              uintptr // gdk_popup_get_rect_anchor
	GdkScrollEventGetDeltas            uintptr // gdk_scroll_event_get_deltas
	GdkScrollEventGetDirection         uintptr // gdk_scroll_event_get_direction
	GdkScrollEventGetUnit              uintptr // gdk_scroll_event_get_unit
	GdkScrollEventIsStop               uintptr // gdk_scroll_event_is_stop
	GdkSeatGetKeyboard                 uintptr // gdk_seat_get_keyboard
	GdkSeatGetPointer                  uintptr // gdk_seat_get_pointer
	GdkSurfaceGetCursor                uintptr // gdk_surface_get_cursor
	GdkSurfaceGetDisplay               uintptr // gdk_surface_get_display
	GdkSurfaceGetFrameClock            uintptr // gdk_surface_get_frame_clock
	GdkSurfaceGetHeight                uintptr // gdk_surface_get_height
	GdkSurfaceGetScale                 uintptr // gdk_surface_get_scale
	GdkSurfaceGetWidth                 uintptr // gdk_surface_get_width
	GdkSurfaceSetCursor                uintptr // gdk_surface_set_cursor
	GdkSurfaceSetInputRegion           uintptr // gdk_surface_set_input_region
	GdkTextureDownload                 uintptr // gdk_texture_download
	GdkTextureGetHeight                uintptr // gdk_texture_get_height
	GdkTextureGetType                  uintptr // gdk_texture_get_type
	GdkTextureGetWidth                 uintptr // gdk_texture_get_width
	GdkTextureNewFromBytes             uintptr // gdk_texture_new_from_bytes
	GdkTextureSaveToPngBytes           uintptr // gdk_texture_save_to_png_bytes
	GdkToplevelBeginMove               uintptr // gdk_toplevel_begin_move
	GdkToplevelBeginResize             uintptr // gdk_toplevel_begin_resize
	GdkToplevelGetCapabilities         uintptr // gdk_toplevel_get_capabilities
	GdkToplevelGetState                uintptr // gdk_toplevel_get_state
	GdkToplevelLower                   uintptr // gdk_toplevel_lower
	GdkToplevelShowWindowMenu          uintptr // gdk_toplevel_show_window_menu
	GdkTouchpadEventGetGesturePhase    uintptr // gdk_touchpad_event_get_gesture_phase
	GdkWaylandDeviceGetWlPointer       uintptr // gdk_wayland_device_get_wl_pointer
	GdkWaylandDisplayGetType           uintptr // gdk_wayland_display_get_type
	GdkWaylandDisplayGetWlDisplay      uintptr // gdk_wayland_display_get_wl_display
	GdkWaylandMonitorGetType           uintptr // gdk_wayland_monitor_get_type
	GdkWaylandMonitorGetWlOutput       uintptr // gdk_wayland_monitor_get_wl_output
	GdkWaylandSurfaceGetType           uintptr // gdk_wayland_surface_get_type
	GdkWaylandSurfaceGetWlSurface      uintptr // gdk_wayland_surface_get_wl_surface
	GdkWaylandToplevelExportHandle     uintptr // gdk_wayland_toplevel_export_handle
	GdkWaylandToplevelSetApplicationId uintptr // gdk_wayland_toplevel_set_application_id
	GdkX11DisplayErrorTrapPop          uintptr // gdk_x11_display_error_trap_pop
	GdkX11DisplayErrorTrapPush         uintptr // gdk_x11_display_error_trap_push
	GdkX11DisplayGetScreen             uintptr // gdk_x11_display_get_screen
	GdkX11DisplayGetType               uintptr // gdk_x11_display_get_type
	GdkX11DisplayGetXdisplay           uintptr // gdk_x11_display_get_xdisplay
	GdkX11MonitorGetType               uintptr // gdk_x11_monitor_get_type
	GdkX11MonitorGetWorkarea           uintptr // gdk_x11_monitor_get_workarea
	GdkX11ScreenGetCurrentDesktop      uintptr // gdk_x11_screen_get_current_desktop
	GdkX11ScreenSupportsNetWmHint      uintptr // gdk_x11_screen_supports_net_wm_hint
	GdkX11SurfaceGetXid                uintptr // gdk_x11_surface_get_xid
	GdkX11SurfaceLookupForDisplay      uintptr // gdk_x11_surface_lookup_for_display
	GdkX11SurfaceMoveToDesktop         uintptr // gdk_x11_surface_move_to_desktop
	GdkX11SurfaceSetSkipTaskbarHint    uintptr // gdk_x11_surface_set_skip_taskbar_hint
}

// gdkCalls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type gdkCalls interface {
	//c0:fn Sym.GdkClipboardGetContent
	GdkClipboardGetContent(clip uintptr) uintptr
	//c0:fn Sym.GdkClipboardGetFormats
	GdkClipboardGetFormats(a0 uintptr) uintptr
	//c0:fn Sym.GdkClipboardReadAsync
	GdkClipboardReadAsync(a0 uintptr, a1 uintptr, a2 int32, a3 uintptr, a4 uintptr, a5 uintptr)
	//c0:fn Sym.GdkClipboardReadFinish
	GdkClipboardReadFinish(a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr) uintptr
	//c0:fn Sym.GdkClipboardReadTextAsync
	GdkClipboardReadTextAsync(a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr)
	//c0:fn Sym.GdkClipboardReadTextFinish
	GdkClipboardReadTextFinish(a0 uintptr, a1 uintptr, a2 uintptr) uintptr
	//c0:fn Sym.GdkClipboardReadTextureAsync
	GdkClipboardReadTextureAsync(a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr)
	//c0:fn Sym.GdkClipboardReadTextureFinish
	GdkClipboardReadTextureFinish(a0 uintptr, a1 uintptr, a2 uintptr) uintptr
	//c0:fn Sym.GdkClipboardReadValueAsync
	GdkClipboardReadValueAsync(a0 uintptr, a1 uintptr, a2 int32, a3 uintptr, a4 uintptr, a5 uintptr)
	//c0:fn Sym.GdkClipboardReadValueFinish
	GdkClipboardReadValueFinish(a0 uintptr, a1 uintptr, a2 uintptr) uintptr
	//c0:fn Sym.GdkClipboardSetContent
	GdkClipboardSetContent(a0 uintptr, a1 uintptr) int32
	//c0:fn Sym.GdkClipboardSetText
	GdkClipboardSetText(a0 uintptr, a1 *byte)
	//c0:fn Sym.GdkClipboardSetTexture
	GdkClipboardSetTexture(clip uintptr, texture uintptr)
	//c0:fn Sym.GdkContentFormatsContainGtype
	GdkContentFormatsContainGtype(a0 uintptr, a1 uintptr) int32
	//c0:fn Sym.GdkContentFormatsContainMimeType
	GdkContentFormatsContainMimeType(a0 uintptr, a1 *byte) int32
	//c0:fn Sym.GdkContentFormatsGetMimeTypes
	GdkContentFormatsGetMimeTypes(a0 uintptr, a1 *uintptr) uintptr
	//c0:fn Sym.GdkContentProviderNewForBytes
	GdkContentProviderNewForBytes(a0 *byte, a1 uintptr) uintptr
	//c0:fn Sym.GdkContentProviderNewForValue
	GdkContentProviderNewForValue(a0 unsafe.Pointer) uintptr
	//c0:fn Sym.GdkContentProviderNewUnion
	GdkContentProviderNewUnion(a0 *uintptr, a1 uintptr) uintptr
	//c0:fn Sym.GdkCursorGetName
	GdkCursorGetName(a0 uintptr) uintptr
	//c0:fn Sym.GdkCursorNewFromName
	GdkCursorNewFromName(a0 *byte, a1 uintptr) uintptr
	//c0:fn Sym.GdkCursorNewFromTexture
	GdkCursorNewFromTexture(a0 uintptr, a1 int32, a2 int32, a3 uintptr) uintptr
	//c0:fn Sym.GdkDeviceGetActiveLayoutIndex
	GdkDeviceGetActiveLayoutIndex(a0 uintptr) int32
	//c0:fn Sym.GdkDeviceGetSource
	GdkDeviceGetSource(a0 uintptr) int32
	//c0:fn Sym.GdkDeviceGetSurfaceAtPosition
	GdkDeviceGetSurfaceAtPosition(a0 uintptr, a1 *float64, a2 *float64) uintptr
	//c0:fn Sym.GdkDeviceToolGetToolType
	GdkDeviceToolGetToolType(a0 uintptr) int32
	//c0:fn Sym.GdkDisplayCreateGlContext
	GdkDisplayCreateGlContext(display uintptr, err *uintptr) uintptr
	//c0:fn Sym.GdkDisplayGetClipboard
	GdkDisplayGetClipboard(a0 uintptr) uintptr
	//c0:fn Sym.GdkDisplayGetDefault
	GdkDisplayGetDefault() uintptr
	//c0:fn Sym.GdkDisplayGetDefaultSeat
	GdkDisplayGetDefaultSeat(display uintptr) uintptr
	//c0:fn Sym.GdkDisplayGetMonitorAtSurface
	GdkDisplayGetMonitorAtSurface(a0 uintptr, a1 uintptr) uintptr
	//c0:fn Sym.GdkDisplayGetMonitors
	GdkDisplayGetMonitors(a0 uintptr) uintptr
	//c0:fn Sym.GdkDisplayIsComposited
	GdkDisplayIsComposited(display uintptr) int32
	//c0:fn Sym.GdkDisplayIsRgba
	GdkDisplayIsRgba(display uintptr) int32
	//c0:fn Sym.GdkDisplayManagerGet
	GdkDisplayManagerGet() uintptr
	//c0:fn Sym.GdkDisplayManagerSetDefaultDisplay
	GdkDisplayManagerSetDefaultDisplay(a0 uintptr, a1 uintptr)
	//c0:fn Sym.GdkDisplayMapKeyval
	GdkDisplayMapKeyval(display uintptr, keyval uint32, keys unsafe.Pointer, nKeys *int32) int32
	//c0:fn Sym.GdkDisplayOpen
	GdkDisplayOpen(a0 *byte) uintptr
	//c0:fn Sym.GdkDisplaySync
	GdkDisplaySync(display uintptr)
	//c0:fn Sym.GdkDisplayTranslateKey
	GdkDisplayTranslateKey(a0 uintptr, a1 uint32, a2 uint32, a3 int32, a4 *uint32, a5 *int32, a6 *int32, a7 *uint32) int32
	//c0:fn Sym.GdkDragBegin
	GdkDragBegin(surface uintptr, device uintptr, content uintptr, actions uint32, dx float64, dy float64) uintptr
	//c0:fn Sym.GdkDragDropDone
	GdkDragDropDone(drag uintptr, success int32)
	//c0:fn Sym.GdkDragGetSelectedAction
	GdkDragGetSelectedAction(a0 uintptr) uint32
	//c0:fn Sym.GdkDropFinish
	GdkDropFinish(a0 uintptr, a1 uint32)
	//c0:fn Sym.GdkDropGetActions
	GdkDropGetActions(a0 uintptr) uint32
	//c0:fn Sym.GdkDropGetDrag
	GdkDropGetDrag(a0 uintptr) uintptr
	//c0:fn Sym.GdkDropGetFormats
	GdkDropGetFormats(a0 uintptr) uintptr
	//c0:fn Sym.GdkDropReadAsync
	GdkDropReadAsync(a0 uintptr, a1 uintptr, a2 int32, a3 uintptr, a4 uintptr, a5 uintptr)
	//c0:fn Sym.GdkDropReadFinish
	GdkDropReadFinish(a0 uintptr, a1 uintptr, a2 uintptr, a3 uintptr) uintptr
	//c0:fn Sym.GdkFileListGetFiles
	GdkFileListGetFiles(a0 uintptr) uintptr
	//c0:fn Sym.GdkFileListGetType
	GdkFileListGetType() uintptr
	//c0:fn Sym.GdkFileListNewFromArray
	GdkFileListNewFromArray(a0 *uintptr, a1 uintptr) uintptr
	//c0:fn Sym.GdkFrameClockGetFrameCounter
	GdkFrameClockGetFrameCounter(a0 uintptr) int64
	//c0:fn Sym.GdkFrameClockGetFrameTime
	GdkFrameClockGetFrameTime(clock uintptr) int64
	//c0:fn Sym.GdkFrameClockGetRefreshInfo
	GdkFrameClockGetRefreshInfo(clock uintptr, base int64, interval *int64, presentation *int64)
	//c0:fn Sym.GdkGlContextClearCurrent
	GdkGlContextClearCurrent()
	//c0:fn Sym.GdkGlContextGetCurrent
	GdkGlContextGetCurrent() uintptr
	//c0:fn Sym.GdkGlContextGetUseEs
	GdkGlContextGetUseEs(a0 uintptr) int32
	//c0:fn Sym.GdkGlContextMakeCurrent
	GdkGlContextMakeCurrent(ctx uintptr)
	//c0:fn Sym.GdkGlContextRealize
	GdkGlContextRealize(ctx uintptr, err *uintptr) int32
	//c0:fn Sym.GdkGlContextSetAllowedApis
	GdkGlContextSetAllowedApis(ctx uintptr, apis uint32)
	//c0:fn Sym.GdkPaintableGetIntrinsicHeight
	GdkPaintableGetIntrinsicHeight(a0 uintptr) int32
	//c0:fn Sym.GdkPaintableGetIntrinsicWidth
	GdkPaintableGetIntrinsicWidth(a0 uintptr) int32
	//c0:fn Sym.GdkPaintableGetType
	GdkPaintableGetType() uintptr
	//c0:fn Sym.GdkPaintableInvalidateContents
	GdkPaintableInvalidateContents(a0 uintptr)
	//c0:fn Sym.GdkPaintableInvalidateSize
	GdkPaintableInvalidateSize(a0 uintptr)
	//c0:fn Sym.GdkPaintableSnapshot
	GdkPaintableSnapshot(a0 uintptr, a1 uintptr, a2 float64, a3 float64)
	//c0:fn Sym.GdkPopupGetPositionX
	GdkPopupGetPositionX(a0 uintptr) int32
	//c0:fn Sym.GdkPopupGetPositionY
	GdkPopupGetPositionY(a0 uintptr) int32
	//c0:fn Sym.GdkPopupGetRectAnchor
	GdkPopupGetRectAnchor(a0 uintptr) int32
	//c0:fn Sym.GdkScrollEventIsStop
	GdkScrollEventIsStop(a0 uintptr) int32
	//c0:fn Sym.GdkSeatGetKeyboard
	GdkSeatGetKeyboard(a0 uintptr) uintptr
	//c0:fn Sym.GdkSeatGetPointer
	GdkSeatGetPointer(seat uintptr) uintptr
	//c0:fn Sym.GdkSurfaceGetCursor
	GdkSurfaceGetCursor(a0 uintptr) uintptr
	//c0:fn Sym.GdkSurfaceGetDisplay
	GdkSurfaceGetDisplay(surface uintptr) uintptr
	//c0:fn Sym.GdkSurfaceGetFrameClock
	GdkSurfaceGetFrameClock(a0 uintptr) uintptr
	//c0:fn Sym.GdkSurfaceSetCursor
	GdkSurfaceSetCursor(a0 uintptr, a1 uintptr)
	//c0:fn Sym.GdkSurfaceSetInputRegion
	GdkSurfaceSetInputRegion(surface uintptr, region uintptr)
	//c0:fn Sym.GdkTextureDownload
	GdkTextureDownload(texture uintptr, data unsafe.Pointer, stride uintptr)
	//c0:fn Sym.GdkTextureNewFromBytes
	GdkTextureNewFromBytes(bytes uintptr, err uintptr) uintptr
	//c0:fn Sym.GdkTextureSaveToPngBytes
	GdkTextureSaveToPngBytes(a0 uintptr) uintptr
	//c0:fn Sym.GdkToplevelBeginMove
	GdkToplevelBeginMove(a0 uintptr, a1 uintptr, a2 int32, a3 float64, a4 float64, a5 uint32)
	//c0:fn Sym.GdkToplevelBeginResize
	GdkToplevelBeginResize(a0 uintptr, a1 int32, a2 uintptr, a3 int32, a4 float64, a5 float64, a6 uint32)
	//c0:fn Sym.GdkToplevelGetCapabilities
	GdkToplevelGetCapabilities(a0 uintptr) uint32
	//c0:fn Sym.GdkToplevelGetState
	GdkToplevelGetState(a0 uintptr) uint32
	//c0:fn Sym.GdkToplevelLower
	GdkToplevelLower(a0 uintptr) int32
	//c0:fn Sym.GdkToplevelShowWindowMenu
	GdkToplevelShowWindowMenu(a0 uintptr, a1 uintptr) int32
	//c0:fn Sym.GdkWaylandDeviceGetWlPointer
	GdkWaylandDeviceGetWlPointer(a0 uintptr) uintptr
	//c0:fn Sym.GdkWaylandDisplayGetType
	GdkWaylandDisplayGetType() uintptr
	//c0:fn Sym.GdkWaylandDisplayGetWlDisplay
	GdkWaylandDisplayGetWlDisplay(a0 uintptr) uintptr
	//c0:fn Sym.GdkWaylandMonitorGetType
	GdkWaylandMonitorGetType() uintptr
	//c0:fn Sym.GdkWaylandMonitorGetWlOutput
	GdkWaylandMonitorGetWlOutput(a0 uintptr) uintptr
	//c0:fn Sym.GdkWaylandSurfaceGetType
	GdkWaylandSurfaceGetType() uintptr
	//c0:fn Sym.GdkWaylandSurfaceGetWlSurface
	GdkWaylandSurfaceGetWlSurface(a0 uintptr) uintptr
	//c0:fn Sym.GdkWaylandToplevelExportHandle
	GdkWaylandToplevelExportHandle(toplevel uintptr, callback uintptr, data uintptr, destroy uintptr) int32
	//c0:fn Sym.GdkWaylandToplevelSetApplicationId
	GdkWaylandToplevelSetApplicationId(a0 uintptr, a1 *byte)
	//c0:fn Sym.GdkX11DisplayErrorTrapPop
	GdkX11DisplayErrorTrapPop(display uintptr) int32
	//c0:fn Sym.GdkX11DisplayErrorTrapPush
	GdkX11DisplayErrorTrapPush(display uintptr)
	//c0:fn Sym.GdkX11DisplayGetScreen
	GdkX11DisplayGetScreen(display uintptr) uintptr
	//c0:fn Sym.GdkX11DisplayGetType
	GdkX11DisplayGetType() uintptr
	//c0:fn Sym.GdkX11DisplayGetXdisplay
	GdkX11DisplayGetXdisplay(display uintptr) uintptr
	//c0:fn Sym.GdkX11MonitorGetType
	GdkX11MonitorGetType() uintptr
	//c0:fn Sym.GdkX11MonitorGetWorkarea
	GdkX11MonitorGetWorkarea(a0 uintptr, a1 unsafe.Pointer)
	//c0:fn Sym.GdkX11ScreenGetCurrentDesktop
	GdkX11ScreenGetCurrentDesktop(screen uintptr) uint32
	//c0:fn Sym.GdkX11ScreenSupportsNetWmHint
	GdkX11ScreenSupportsNetWmHint(screen uintptr, property *byte) int32
	//c0:fn Sym.GdkX11SurfaceGetXid
	GdkX11SurfaceGetXid(surface uintptr) uintptr
	//c0:fn Sym.GdkX11SurfaceLookupForDisplay
	GdkX11SurfaceLookupForDisplay(display uintptr, xid uintptr) uintptr
	//c0:fn Sym.GdkX11SurfaceMoveToDesktop
	GdkX11SurfaceMoveToDesktop(surface uintptr, desktop uint32)
	//c0:fn Sym.GdkX11SurfaceSetSkipTaskbarHint
	GdkX11SurfaceSetSkipTaskbarHint(surface uintptr, skip int32)
}

// gdkGetters are leaves: GDK's events, colors, rectangles, key values, textures, surfaces' scale and size and monitors' geometry are read without a round trip to the display server.
//
//c0:c noreenter
type gdkGetters interface {
	//c0:fn Sym.GdkButtonEventGetButton
	GdkButtonEventGetButton(a0 uintptr) uint32
	//c0:fn Sym.GdkEventGetAxis
	GdkEventGetAxis(a0 uintptr, a1 int32, a2 *float64) int32
	//c0:fn Sym.GdkEventGetDevice
	GdkEventGetDevice(a0 uintptr) uintptr
	//c0:fn Sym.GdkEventGetDeviceTool
	GdkEventGetDeviceTool(a0 uintptr) uintptr
	//c0:fn Sym.GdkEventGetEventSequence
	GdkEventGetEventSequence(a0 uintptr) uintptr
	//c0:fn Sym.GdkEventGetEventType
	GdkEventGetEventType(a0 uintptr) int32
	//c0:fn Sym.GdkEventGetHistory
	GdkEventGetHistory(a0 uintptr, a1 *uint32) uintptr
	//c0:fn Sym.GdkEventGetModifierState
	GdkEventGetModifierState(a0 uintptr) uint32
	//c0:fn Sym.GdkEventGetPosition
	GdkEventGetPosition(a0 uintptr, a1 *float64, a2 *float64) int32
	//c0:fn Sym.GdkEventGetSurface
	GdkEventGetSurface(a0 uintptr) uintptr
	//c0:fn Sym.GdkEventGetTime
	GdkEventGetTime(a0 uintptr) uint32
	//c0:fn Sym.GdkEventRef
	GdkEventRef(a0 uintptr) uintptr
	//c0:fn Sym.GdkEventUnref
	GdkEventUnref(a0 uintptr)
	//c0:fn Sym.GdkKeyEventGetKeycode
	GdkKeyEventGetKeycode(a0 uintptr) uint32
	//c0:fn Sym.GdkKeyEventGetLayout
	GdkKeyEventGetLayout(a0 uintptr) uint32
	//c0:fn Sym.GdkKeyvalToUnicode
	GdkKeyvalToUnicode(a0 uint32) uint32
	//c0:fn Sym.GdkMemoryTextureNew
	GdkMemoryTextureNew(w int32, h int32, format int32, bytes uintptr, stride uintptr) uintptr
	//c0:fn Sym.GdkMonitorGetConnector
	GdkMonitorGetConnector(a0 uintptr) uintptr
	//c0:fn Sym.GdkMonitorGetGeometry
	GdkMonitorGetGeometry(a0 uintptr, a1 unsafe.Pointer)
	//c0:fn Sym.GdkMonitorGetRefreshRate
	GdkMonitorGetRefreshRate(a0 uintptr) int32
	//c0:fn Sym.GdkMonitorGetScale
	GdkMonitorGetScale(a0 uintptr) float64
	//c0:fn Sym.GdkMonitorGetScaleFactor
	GdkMonitorGetScaleFactor(a0 uintptr) int32
	//c0:fn Sym.GdkScrollEventGetDeltas
	GdkScrollEventGetDeltas(a0 uintptr, a1 *float64, a2 *float64)
	//c0:fn Sym.GdkScrollEventGetDirection
	GdkScrollEventGetDirection(a0 uintptr) int32
	//c0:fn Sym.GdkScrollEventGetUnit
	GdkScrollEventGetUnit(a0 uintptr) int32
	//c0:fn Sym.GdkSurfaceGetHeight
	GdkSurfaceGetHeight(a0 uintptr) int32
	//c0:fn Sym.GdkSurfaceGetScale
	GdkSurfaceGetScale(a0 uintptr) float64
	//c0:fn Sym.GdkSurfaceGetWidth
	GdkSurfaceGetWidth(a0 uintptr) int32
	//c0:fn Sym.GdkTextureGetHeight
	GdkTextureGetHeight(a0 uintptr) int32
	//c0:fn Sym.GdkTextureGetType
	GdkTextureGetType() uintptr
	//c0:fn Sym.GdkTextureGetWidth
	GdkTextureGetWidth(a0 uintptr) int32
	//c0:fn Sym.GdkTouchpadEventGetGesturePhase
	GdkTouchpadEventGetGesturePhase(a0 uintptr) int32
}

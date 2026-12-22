//go:build linux && !android

package linux

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// The libraries NSGo needs. GTK 4 merged GDK into itself; Cairo and Pango
// are reached directly for drawing and text layout.
var (
	gtkLib        uintptr
	glibLib       uintptr
	gobjectLib    uintptr
	gioLib        uintptr
	pangoLib      uintptr
	pangocairoLib uintptr
	cairoLib      uintptr
)

var (
	canvasLibsOnce sync.Once
	canvasLibsErr  error
	libsOnce       sync.Once
	libsErr        error
)

func loadSharedLib(name string, candidates ...string) (uintptr, error) {
	var last error
	for _, candidate := range candidates {
		h, err := purego.Dlopen(candidate, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			return h, nil
		}
		last = err
	}
	return 0, fmt.Errorf("%s: %w", name, last)
}

// openCanvasLibs loads only GLib, GObject, Pango, PangoCairo and Cairo,
// without GTK or a display connection, for windowless text and canvas rendering.
func openCanvasLibs() error {
	canvasLibsOnce.Do(func() {
		var err error
		if glibLib, err = loadSharedLib("GLib", "libglib-2.0.so.0", "libglib-2.0.so"); err != nil {
			canvasLibsErr = err
			return
		}
		if gobjectLib, err = loadSharedLib("GObject", "libgobject-2.0.so.0", "libgobject-2.0.so"); err != nil {
			canvasLibsErr = err
			return
		}
		if pangoLib, err = loadSharedLib("Pango", "libpango-1.0.so.0", "libpango-1.0.so"); err != nil {
			canvasLibsErr = err
			return
		}
		if pangocairoLib, err = loadSharedLib("PangoCairo", "libpangocairo-1.0.so.0", "libpangocairo-1.0.so"); err != nil {
			canvasLibsErr = err
			return
		}
		if cairoLib, err = loadSharedLib("Cairo", "libcairo.so.2", "libcairo.so"); err != nil {
			canvasLibsErr = err
			return
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					canvasLibsErr = fmt.Errorf("Pango and Cairo are required: %v", r)
				}
			}()
			bindCanvasLibs()
		}()
	})
	return canvasLibsErr
}

// gtkDisplayReady checks the display as well as GTK's initialization flag: gtk_init_check may return true after its earlier display connection failed. A host that subsequently supplies GDK's default display can still start.
func gtkDisplayReady() bool { return ffi.GtkInitCheck() != 0 && ffi.GdkDisplayGetDefault() != 0 }

// openLibs loads the libraries, reporting which one is missing.
func openLibs() error {
	libsOnce.Do(func() {
		// Its Wayland shim must precede GTK's libwayland dependency.
		_ = loadLayerShell()
		var err error
		if err = openCanvasLibs(); err != nil {
			libsErr = err
			return
		}
		if gtkLib, err = loadSharedLib("GTK 4", "libgtk-4.so.1", "libgtk-4.so.0", "libgtk-4.so"); err != nil {
			libsErr = err
			return
		}
		if gioLib, err = loadSharedLib("GIO", "libgio-2.0.so.0", "libgio-2.0.so"); err != nil {
			libsErr = err
			return
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					libsErr = fmt.Errorf("GTK 4.14, Pango and Cairo are required: %v", r)
				}
			}()
			bind()
		}()
	})
	return libsErr
}

// The GLib source functions tests replace, set to their ffi declarations
// when the libraries load.
var (
	gTimeoutAdd   func(uint32, uintptr, uintptr) uint32
	gSourceRemove func(uint32)
	gIdleAdd      func(uintptr, uintptr) uint32
	gIdleAddFull  func(int32, uintptr, uintptr, uintptr) uint32
	gFree         func(uintptr)
	gObjectUnref  func(uintptr)
	gObjectGet    func(uintptr, *byte, unsafe.Pointer, uintptr)

	gtkWindowGetFocus          func(uintptr) uintptr
	gtkWindowDestroy           func(uintptr)
	gtkWindowClose             func(uintptr)
	gtkWindowIsFullscreen      func(uintptr) int32
	gtkWindowIsMaximized       func(uintptr) int32
	gtkWindowIsActive          func(uintptr) int32
	gtkWidgetQueueDraw         func(uintptr)
	gtkWidgetGetWidth          func(uintptr) int32
	gtkWidgetGetHeight         func(uintptr) int32
	gtkWidgetGetNative         func(uintptr) uintptr
	gtkWidgetSetHalign         func(uintptr, int32)
	gtkWidgetSetValign         func(uintptr, int32)
	gtkWidgetSetCursor         func(uintptr, uintptr)
	gtkWidgetSetCursorFromName func(uintptr, *byte)
	gtkNativeGetSurface        func(uintptr) uintptr
	gtkSettingsGetDefault      func() uintptr

	gdkToplevelBeginResize func(uintptr, int32, uintptr, int32, float64, float64, uint32)

	pangoLayoutXyToIndex func(uintptr, int32, int32, *int32, *int32) int32
)

// The widget-tree reads tests replace.
var (
	gtkWidgetGetParent = ffi.GtkWidgetGetParent
	gtkWidgetGetMapped = ffi.GtkWidgetGetMapped
	gtkWidgetGetRoot   = ffi.GtkWidgetGetRoot
)

// Pango's absolute sizes are in Pango units of a logical pixel, the units of every NSGo size, where its point sizes would scale by the context's resolution.

type gdkMonitorRectangle struct{ X, Y, Width, Height int32 }

// cPointer turns a C address into a Go pointer. It reads the uintptr
// through an unsafe.Pointer so the conversion is explicit to go vet.
func cPointer(p uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&p))
}

// Windows and views travel to C callbacks as integer handles, so no Go
// pointer is handed to C.
var (
	windowHandles sync.Map // uintptr -> *window
	nextHandle    atomic.Uintptr
)

// registerWindow gives w a handle C callbacks find it by.
func registerWindow(w *window) uintptr {
	h := nextHandle.Add(1)
	windowHandles.Store(h, w)
	return h
}

// windowOf returns the window a handler's data names, or nil.
func windowOf(data uintptr) *window {
	// An overlay's popup's input is its window's (overlaypopup.go).
	if p := overlayPopups[data]; p != nil {
		return p.w
	}
	v, ok := windowHandles.Load(data)
	if !ok {
		return nil
	}
	return v.(*window)
}

// gSignalConnect connects fn, a callback's address from
// internal/platform/linux/ffi, to instance's signal.
func gSignalConnect(instance uintptr, signal string, fn uintptr, data uintptr) uint64 {
	return ffi.GSignalConnectData(instance, cstr(signal), fn, data, 0, 0)
}

// cstr returns s as a NUL-terminated C string.
func cstr(s string) *byte {
	b := append([]byte(s), 0)
	return &b[0]
}

// setProgramIdentity names the process after the app's ID, which its desktop entry's name and StartupWMClass are, so docks match its windows to the entry. GTK 4 has no program class of its own: X11 windows take the program name as both parts of WM_CLASS, and Wayland toplevels take it as their app ID. It runs before gtk_init_check, as GDK's X11 client leader window reads it when the display opens.
func setProgramIdentity(id string) {
	if id == "" {
		return
	}
	ffi.GSetPrgname(cstr(id))
}

// cStrings is a NULL-terminated array of C strings and the Go memory
// holding them: the array keeps only their addresses, which the collector
// does not follow, so bufs keeps the strings alive while it is reachable.
type cStrings struct {
	ptrs []uintptr
	bufs [][]byte
}

// stringArray returns ss as C strings. Callers keep the result reachable,
// with runtime.KeepAlive, while the C side reads it.
func stringArray(ss []string) *cStrings {
	c := &cStrings{ptrs: make([]uintptr, len(ss)+1), bufs: make([][]byte, len(ss))}
	for i, s := range ss {
		c.bufs[i] = append([]byte(s), 0)
		c.ptrs[i] = uintptr(unsafe.Pointer(&c.bufs[i][0]))
	}
	return c
}

// array is the address of the array's first element.
func (c *cStrings) array() uintptr { return uintptr(unsafe.Pointer(&c.ptrs[0])) }

// bind registers every symbol once the libraries are open.
func bind() {
	// GLib.
	bindSym(&ffi.Sym.GMainContextIteration, glibLib, "g_main_context_iteration")
	bindSym(&ffi.Sym.GMainContextWakeup, glibLib, "g_main_context_wakeup")
	bindSym(&ffi.Sym.GTimeoutAdd, glibLib, "g_timeout_add")
	gTimeoutAdd = ffi.GTimeoutAdd
	bindSym(&ffi.Sym.GGetMonotonicTime, glibLib, "g_get_monotonic_time")
	bindSym(&ffi.Sym.GSourceRemove, glibLib, "g_source_remove")
	gSourceRemove = ffi.GSourceRemove
	bindSym(&ffi.Sym.GIdleAdd, glibLib, "g_idle_add")
	gIdleAdd = ffi.GIdleAdd
	bindSym(&ffi.Sym.GIdleAddFull, glibLib, "g_idle_add_full")
	if ffi.Sym.GIdleAddFull != 0 {
		gIdleAddFull = ffi.GIdleAddFull
	}
	bindSym(&ffi.Sym.GErrorFree, glibLib, "g_error_free")
	bindSym(&ffi.Sym.GSetPrgname, glibLib, "g_set_prgname")
	bindSym(&ffi.Sym.GStrfreev, glibLib, "g_strfreev")
	bindSym(&ffi.Sym.GVariantNewString, glibLib, "g_variant_new_string")
	bindSym(&ffi.Sym.GVariantNewBoolean, glibLib, "g_variant_new_boolean")
	bindSym(&ffi.Sym.GVariantUnref, glibLib, "g_variant_unref")
	bindSym(&ffi.Sym.GObjectGetData, gobjectLib, "g_object_get_data")
	bindSym(&ffi.Sym.GObjectSetData, gobjectLib, "g_object_set_data")
	bindSym(&ffi.Sym.GTypeCheckInstanceIsA, gobjectLib, "g_type_check_instance_is_a")
	bindSym(&ffi.Sym.GObjectRefSink, gobjectLib, "g_object_ref_sink")
	bindSym(&ffi.Sym.GSignalConnectData, gobjectLib, "g_signal_connect_data")
	bindSym(&ffi.Sym.GSignalConnectObject, gobjectLib, "g_signal_connect_object")
	bindSym(&ffi.Sym.GSignalEmitByName, gobjectLib, "g_signal_emit_by_name")
	bindSym(&ffi.Sym.GSignalEmitByName, gobjectLib, "g_signal_emit_by_name")
	bindSym(&ffi.Sym.GSignalEmitByName, gobjectLib, "g_signal_emit_by_name")
	bindSym(&ffi.Sym.GSignalEmitByName, gobjectLib, "g_signal_emit_by_name")
	bindSym(&ffi.Sym.GObjectGet, gobjectLib, "g_object_get")
	gObjectGet = ffi.GObjectGet
	bindSym(&ffi.Sym.GObjectSetProperty, gobjectLib, "g_object_set_property")
	bindSym(&ffi.Sym.GObjectNotify, gobjectLib, "g_object_notify")

	// GTK.
	bindSym(&ffi.Sym.GtkInitCheck, gtkLib, "gtk_init_check")
	bindSym(&ffi.Sym.GtkWindowNew, gtkLib, "gtk_window_new")
	bindSym(&ffi.Sym.GtkWindowSetTitle, gtkLib, "gtk_window_set_title")
	bindSym(&ffi.Sym.GtkWindowGetTitle, gtkLib, "gtk_window_get_title")
	bindSym(&ffi.Sym.GtkWindowSetDefaultSize, gtkLib, "gtk_window_set_default_size")
	bindSym(&ffi.Sym.GtkWindowSetResizable, gtkLib, "gtk_window_set_resizable")
	bindSym(&ffi.Sym.GtkWindowGetDefaultSize, gtkLib, "gtk_window_get_default_size")
	bindSym(&ffi.Sym.GtkWindowSetChild, gtkLib, "gtk_window_set_child")
	bindSym(&ffi.Sym.GtkWindowSetFocus, gtkLib, "gtk_window_set_focus")
	bindSym(&ffi.Sym.GtkWindowGetFocus, gtkLib, "gtk_window_get_focus")
	if ffi.Sym.GtkWindowGetFocus != 0 {
		gtkWindowGetFocus = ffi.GtkWindowGetFocus
	}
	bindSym(&ffi.Sym.GtkWindowPresent, gtkLib, "gtk_window_present")
	bindSym(&ffi.Sym.GtkWindowDestroy, gtkLib, "gtk_window_destroy")
	gtkWindowDestroy = ffi.GtkWindowDestroy
	bindSym(&ffi.Sym.GtkWindowClose, gtkLib, "gtk_window_close")
	gtkWindowClose = ffi.GtkWindowClose
	bindSym(&ffi.Sym.GtkWindowSetDecorated, gtkLib, "gtk_window_set_decorated")
	bindSym(&ffi.Sym.GtkWindowMinimize, gtkLib, "gtk_window_minimize")
	bindSym(&ffi.Sym.GtkWindowMaximize, gtkLib, "gtk_window_maximize")
	bindSym(&ffi.Sym.GtkWindowUnmaximize, gtkLib, "gtk_window_unmaximize")
	bindSym(&ffi.Sym.GtkWindowFullscreen, gtkLib, "gtk_window_fullscreen")
	bindSym(&ffi.Sym.GtkWindowFullscreenOnMonitor, gtkLib, "gtk_window_fullscreen_on_monitor")
	bindSym(&ffi.Sym.GtkWindowUnfullscreen, gtkLib, "gtk_window_unfullscreen")
	bindSym(&ffi.Sym.GtkWindowSetTransientFor, gtkLib, "gtk_window_set_transient_for")
	bindSym(&ffi.Sym.GtkWindowIsFullscreen, gtkLib, "gtk_window_is_fullscreen")
	gtkWindowIsFullscreen = ffi.GtkWindowIsFullscreen
	bindSym(&ffi.Sym.GtkWindowIsMaximized, gtkLib, "gtk_window_is_maximized")
	gtkWindowIsMaximized = ffi.GtkWindowIsMaximized
	bindSym(&ffi.Sym.GtkWindowIsActive, gtkLib, "gtk_window_is_active")
	gtkWindowIsActive = ffi.GtkWindowIsActive
	bindSym(&ffi.Sym.GdkToplevelGetState, gtkLib, "gdk_toplevel_get_state")
	bindSym(&ffi.Sym.GtkWidgetShow, gtkLib, "gtk_widget_show")
	bindSym(&ffi.Sym.GtkWidgetSetVisible, gtkLib, "gtk_widget_set_visible")
	bindSym(&ffi.Sym.GtkWidgetGetVisible, gtkLib, "gtk_widget_get_visible")
	bindSym(&ffi.Sym.GtkWidgetAddController, gtkLib, "gtk_widget_add_controller")
	bindSym(&ffi.Sym.GtkWidgetQueueDraw, gtkLib, "gtk_widget_queue_draw")
	if ffi.Sym.GtkWidgetQueueDraw != 0 {
		gtkWidgetQueueDraw = ffi.GtkWidgetQueueDraw
	}
	bindSym(&ffi.Sym.GtkWidgetAddTickCallback, gtkLib, "gtk_widget_add_tick_callback")
	bindSym(&ffi.Sym.GtkWidgetRemoveTickCallback, gtkLib, "gtk_widget_remove_tick_callback")
	bindSym(&ffi.Sym.GtkWidgetQueueAllocate, gtkLib, "gtk_widget_queue_allocate")
	bindSym(&ffi.Sym.GtkWidgetGetMapped, gtkLib, "gtk_widget_get_mapped")
	bindSym(&ffi.Sym.GtkWidgetGetFrameClock, gtkLib, "gtk_widget_get_frame_clock")
	bindSym(&ffi.Sym.GtkWidgetGrabFocus, gtkLib, "gtk_widget_grab_focus")
	bindSym(&ffi.Sym.GtkWidgetGetRoot, gtkLib, "gtk_widget_get_root")
	bindSym(&ffi.Sym.GtkWidgetSetFocusable, gtkLib, "gtk_widget_set_focusable")
	bindSym(&ffi.Sym.GtkWidgetGetFocusable, gtkLib, "gtk_widget_get_focusable")
	bindSym(&ffi.Sym.GtkWidgetGetWidth, gtkLib, "gtk_widget_get_width")
	gtkWidgetGetWidth = ffi.GtkWidgetGetWidth
	bindSym(&ffi.Sym.GtkWidgetGetHeight, gtkLib, "gtk_widget_get_height")
	gtkWidgetGetHeight = ffi.GtkWidgetGetHeight
	bindSym(&ffi.Sym.GtkWidgetGetNative, gtkLib, "gtk_widget_get_native")
	if ffi.Sym.GtkWidgetGetNative != 0 {
		gtkWidgetGetNative = ffi.GtkWidgetGetNative
	}
	bindSym(&ffi.Sym.GtkWidgetGetDisplay, gtkLib, "gtk_widget_get_display")
	bindSym(&ffi.Sym.GtkWidgetGetScaleFactor, gtkLib, "gtk_widget_get_scale_factor")
	bindSym(&ffi.Sym.GtkWidgetGetStyleContext, gtkLib, "gtk_widget_get_style_context")
	bindSym(&ffi.Sym.GtkWidgetGetParent, gtkLib, "gtk_widget_get_parent")
	bindSym(&ffi.Sym.GtkWidgetHasFocus, gtkLib, "gtk_widget_has_focus")
	bindSym(&ffi.Sym.GtkWidgetActivateAction, gtkLib, "gtk_widget_activate_action")
	bindSym(&ffi.Sym.GtkWidgetGetDefaultDirection, gtkLib, "gtk_widget_get_default_direction")
	bindSym(&ffi.Sym.GtkWidgetSetDefaultDirection, gtkLib, "gtk_widget_set_default_direction")
	bindSym(&ffi.Sym.GtkWidgetGetDirection, gtkLib, "gtk_widget_get_direction")
	bindSym(&ffi.Sym.GtkWidgetSetDirection, gtkLib, "gtk_widget_set_direction")
	bindSym(&ffi.Sym.GtkWidgetSetSizeRequest, gtkLib, "gtk_widget_set_size_request")
	bindSym(&ffi.Sym.GtkWidgetSetHexpand, gtkLib, "gtk_widget_set_hexpand")
	bindSym(&ffi.Sym.GtkWidgetSetVexpand, gtkLib, "gtk_widget_set_vexpand")
	bindSym(&ffi.Sym.GtkWidgetSetHalign, gtkLib, "gtk_widget_set_halign")
	gtkWidgetSetHalign = ffi.GtkWidgetSetHalign
	bindSym(&ffi.Sym.GtkWidgetSetValign, gtkLib, "gtk_widget_set_valign")
	gtkWidgetSetValign = ffi.GtkWidgetSetValign
	bindSym(&ffi.Sym.GtkWidgetSetOverflow, gtkLib, "gtk_widget_set_overflow")
	bindSym(&ffi.Sym.GtkWidgetSetSensitive, gtkLib, "gtk_widget_set_sensitive")
	bindSym(&ffi.Sym.GtkWidgetSetCursor, gtkLib, "gtk_widget_set_cursor")
	gtkWidgetSetCursor = ffi.GtkWidgetSetCursor
	bindSym(&ffi.Sym.GtkWidgetSetCursorFromName, gtkLib, "gtk_widget_set_cursor_from_name")
	gtkWidgetSetCursorFromName = ffi.GtkWidgetSetCursorFromName
	bindSym(&ffi.Sym.GdkCursorNewFromTexture, gtkLib, "gdk_cursor_new_from_texture")
	bindSym(&ffi.Sym.GdkCursorNewFromName, gtkLib, "gdk_cursor_new_from_name")
	bindSym(&ffi.Sym.GtkWidgetActivate, gtkLib, "gtk_widget_activate")
	bindSym(&ffi.Sym.GtkNativeGetSurface, gtkLib, "gtk_native_get_surface")
	gtkNativeGetSurface = ffi.GtkNativeGetSurface
	bindSym(&ffi.Sym.GtkBoxNew, gtkLib, "gtk_box_new")
	bindSym(&ffi.Sym.GtkBoxAppend, gtkLib, "gtk_box_append")
	bindSym(&ffi.Sym.GtkBoxPrepend, gtkLib, "gtk_box_prepend")
	bindSym(&ffi.Sym.GtkBoxRemove, gtkLib, "gtk_box_remove")
	bindSym(&ffi.Sym.GtkEntryNew, gtkLib, "gtk_entry_new")
	bindSym(&ffi.Sym.GtkEntryGrabFocusWithoutSelecting, gtkLib, "gtk_entry_grab_focus_without_selecting")
	bindSym(&ffi.Sym.GtkEditableSetText, gtkLib, "gtk_editable_set_text")
	bindSym(&ffi.Sym.GtkEditableGetText, gtkLib, "gtk_editable_get_text")
	bindSym(&ffi.Sym.GtkEditableSetEditable, gtkLib, "gtk_editable_set_editable")
	bindSym(&ffi.Sym.GtkEditableSelectRegion, gtkLib, "gtk_editable_select_region")
	bindSym(&ffi.Sym.GtkEditableDeleteSelection, gtkLib, "gtk_editable_delete_selection")
	bindSym(&ffi.Sym.GtkEntrySetPlaceholderText, gtkLib, "gtk_entry_set_placeholder_text")
	bindSym(&ffi.Sym.GtkEntrySetVisibility, gtkLib, "gtk_entry_set_visibility")
	bindSym(&ffi.Sym.GtkEntrySetAlignment, gtkLib, "gtk_entry_set_alignment")
	bindSym(&ffi.Sym.GtkGestureClickNew, gtkLib, "gtk_gesture_click_new")
	bindSym(&ffi.Sym.GtkGestureSingleSetButton, gtkLib, "gtk_gesture_single_set_button")
	bindSym(&ffi.Sym.GtkGestureDragNew, gtkLib, "gtk_gesture_drag_new")
	bindSym(&ffi.Sym.GtkGestureZoomNew, gtkLib, "gtk_gesture_zoom_new")
	bindSym(&ffi.Sym.GtkGestureRotateNew, gtkLib, "gtk_gesture_rotate_new")
	bindSym(&ffi.Sym.GtkGestureGetBoundingBoxCenter, gtkLib, "gtk_gesture_get_bounding_box_center")
	bindSym(&ffi.Sym.GtkGestureSingleGetCurrentButton, gtkLib, "gtk_gesture_single_get_current_button")
	bindSym(&ffi.Sym.GtkEventControllerMotionNew, gtkLib, "gtk_event_controller_motion_new")
	bindSym(&ffi.Sym.GtkEventControllerKeyNew, gtkLib, "gtk_event_controller_key_new")
	bindSym(&ffi.Sym.GtkEventControllerScrollNew, gtkLib, "gtk_event_controller_scroll_new")
	bindSym(&ffi.Sym.GtkEventControllerScrollSetFlags, gtkLib, "gtk_event_controller_scroll_set_flags")
	if _, err := purego.Dlsym(gtkLib, "gtk_event_controller_scroll_get_unit"); err == nil {
		bindSym(&ffi.Sym.GtkEventControllerScrollGetUnit, gtkLib, "gtk_event_controller_scroll_get_unit")
	}
	bindSym(&ffi.Sym.GtkEventControllerFocusNew, gtkLib, "gtk_event_controller_focus_new")
	bindSym(&ffi.Sym.GtkEventControllerSetPropagationPhase, gtkLib, "gtk_event_controller_set_propagation_phase")
	bindSym(&ffi.Sym.GtkEventControllerGetCurrentEventState, gtkLib, "gtk_event_controller_get_current_event_state")
	bindSym(&ffi.Sym.GtkEventControllerGetCurrentEvent, gtkLib, "gtk_event_controller_get_current_event")
	bindSym(&ffi.Sym.GtkCssProviderNew, gtkLib, "gtk_css_provider_new")
	bindSym(&ffi.Sym.GtkCssProviderLoadFromString, gtkLib, "gtk_css_provider_load_from_string")
	bindSym(&ffi.Sym.GtkStyleContextAddProvider, gtkLib, "gtk_style_context_add_provider")
	bindSym(&ffi.Sym.GtkSettingsGetDefault, gtkLib, "gtk_settings_get_default")
	if ffi.Sym.GtkSettingsGetDefault != 0 {
		gtkSettingsGetDefault = ffi.GtkSettingsGetDefault
	}
	bindSym(&ffi.Sym.GtkSettingsResetProperty, gtkLib, "gtk_settings_reset_property")
	bindSym(&ffi.Sym.GtkAlertDialogNew, gtkLib, "gtk_alert_dialog_new")
	bindSym(&ffi.Sym.GtkAlertDialogSetMessage, gtkLib, "gtk_alert_dialog_set_message")
	bindSym(&ffi.Sym.GtkAlertDialogSetDetail, gtkLib, "gtk_alert_dialog_set_detail")
	bindSym(&ffi.Sym.GtkAlertDialogSetButtons, gtkLib, "gtk_alert_dialog_set_buttons")
	bindSym(&ffi.Sym.GtkAlertDialogSetCancelButton, gtkLib, "gtk_alert_dialog_set_cancel_button")
	bindSym(&ffi.Sym.GtkAlertDialogSetDefaultButton, gtkLib, "gtk_alert_dialog_set_default_button")
	bindSym(&ffi.Sym.GtkAlertDialogChoose, gtkLib, "gtk_alert_dialog_choose")
	bindSym(&ffi.Sym.GtkAlertDialogChooseFinish, gtkLib, "gtk_alert_dialog_choose_finish")
	bindSym(&ffi.Sym.GtkPopoverMenuBarNewFromModel, gtkLib, "gtk_popover_menu_bar_new_from_model")
	bindSym(&ffi.Sym.GtkGestureGetDevice, gtkLib, "gtk_gesture_get_device")

	// GDK.
	bindSym(&ffi.Sym.GdkFrameClockGetFrameTime, gtkLib, "gdk_frame_clock_get_frame_time")
	bindSym(&ffi.Sym.GdkDisplayGetDefault, gtkLib, "gdk_display_get_default")
	bindSym(&ffi.Sym.GdkDisplayGetMonitors, gtkLib, "gdk_display_get_monitors")
	bindSym(&ffi.Sym.GdkDisplayGetMonitorAtSurface, gtkLib, "gdk_display_get_monitor_at_surface")
	bindSym(&ffi.Sym.GdkMonitorGetRefreshRate, gtkLib, "gdk_monitor_get_refresh_rate")
	bindSym(&ffi.Sym.GdkDisplayGetClipboard, gtkLib, "gdk_display_get_clipboard")
	bindSym(&ffi.Sym.GdkClipboardSetText, gtkLib, "gdk_clipboard_set_text")
	bindSym(&ffi.Sym.GdkClipboardSetContent, gtkLib, "gdk_clipboard_set_content")
	bindSym(&ffi.Sym.GdkContentProviderNewForBytes, gtkLib, "gdk_content_provider_new_for_bytes")
	bindSym(&ffi.Sym.GdkContentProviderNewUnion, gtkLib, "gdk_content_provider_new_union")
	bindSym(&ffi.Sym.GdkClipboardReadTextAsync, gtkLib, "gdk_clipboard_read_text_async")
	bindSym(&ffi.Sym.GdkClipboardReadTextFinish, gtkLib, "gdk_clipboard_read_text_finish")
	bindSym(&ffi.Sym.GdkSurfaceGetScale, gtkLib, "gdk_surface_get_scale")
	bindSym(&ffi.Sym.GdkMonitorGetGeometry, gtkLib, "gdk_monitor_get_geometry")
	bindSym(&ffi.Sym.GdkMonitorGetScaleFactor, gtkLib, "gdk_monitor_get_scale_factor")
	bindSym(&ffi.Sym.GdkMonitorGetConnector, gtkLib, "gdk_monitor_get_connector")
	if _, err := purego.Dlsym(gtkLib, "gdk_monitor_get_scale"); err == nil {
		bindSym(&ffi.Sym.GdkMonitorGetScale, gtkLib, "gdk_monitor_get_scale")
	}
	if _, err := purego.Dlsym(gtkLib, "gdk_x11_display_get_type"); err == nil {
		bindSym(&ffi.Sym.GdkX11DisplayGetType, gtkLib, "gdk_x11_display_get_type")
	}
	if _, err := purego.Dlsym(gtkLib, "gdk_wayland_display_get_type"); err == nil {
		bindSym(&ffi.Sym.GdkWaylandDisplayGetType, gtkLib, "gdk_wayland_display_get_type")
	}
	if _, err := purego.Dlsym(gtkLib, "gdk_x11_monitor_get_workarea"); err == nil {
		if _, err := purego.Dlsym(gtkLib, "gdk_x11_monitor_get_type"); err == nil {
			bindSym(&ffi.Sym.GdkX11MonitorGetType, gtkLib, "gdk_x11_monitor_get_type")
			bindSym(&ffi.Sym.GdkX11MonitorGetWorkarea, gtkLib, "gdk_x11_monitor_get_workarea")
		}
	}
	bindSym(&ffi.Sym.GdkToplevelBeginMove, gtkLib, "gdk_toplevel_begin_move")
	bindSym(&ffi.Sym.GdkToplevelBeginResize, gtkLib, "gdk_toplevel_begin_resize")
	gdkToplevelBeginResize = ffi.GdkToplevelBeginResize
	bindSym(&ffi.Sym.GdkToplevelLower, gtkLib, "gdk_toplevel_lower")
	bindSym(&ffi.Sym.GdkToplevelShowWindowMenu, gtkLib, "gdk_toplevel_show_window_menu")

	// GIO.
	bindSym(&ffi.Sym.GMenuNew, gioLib, "g_menu_new")
	bindSym(&ffi.Sym.GMenuAppend, gioLib, "g_menu_append")
	bindSym(&ffi.Sym.GMenuAppendSubmenu, gioLib, "g_menu_append_submenu")
	bindSym(&ffi.Sym.GMenuAppendItem, gioLib, "g_menu_append_item")
	bindSym(&ffi.Sym.GMenuAppendSection, gioLib, "g_menu_append_section")
	bindSym(&ffi.Sym.GMenuInsertSubmenu, gioLib, "g_menu_insert_submenu")
	bindSym(&ffi.Sym.GMenuInsertItem, gioLib, "g_menu_insert_item")
	bindSym(&ffi.Sym.GMenuInsertSection, gioLib, "g_menu_insert_section")
	bindSym(&ffi.Sym.GMenuRemove, gioLib, "g_menu_remove")
	bindSym(&ffi.Sym.GMenuItemNew, gioLib, "g_menu_item_new")
	bindSym(&ffi.Sym.GMenuItemNewSubmenu, gioLib, "g_menu_item_new_submenu")
	bindSym(&ffi.Sym.GMenuItemSetIcon, gioLib, "g_menu_item_set_icon")
	bindSym(&ffi.Sym.GMenuItemSetAttributeValue, gioLib, "g_menu_item_set_attribute_value")
	bindSym(&ffi.Sym.GBytesIconNew, gioLib, "g_bytes_icon_new")
	bindSym(&ffi.Sym.GBytesIconGetType, gioLib, "g_bytes_icon_get_type")
	bindSym(&ffi.Sym.GtkImageGetType, gtkLib, "gtk_image_get_type")
	bindSym(&ffi.Sym.GtkImageGetGicon, gtkLib, "gtk_image_get_gicon")
	bindSym(&ffi.Sym.GSimpleActionNew, gioLib, "g_simple_action_new")
	bindSym(&ffi.Sym.GSimpleActionNewStateful, gioLib, "g_simple_action_new_stateful")
	bindSym(&ffi.Sym.GSimpleActionSetEnabled, gioLib, "g_simple_action_set_enabled")
	bindSym(&ffi.Sym.GSimpleActionSetState, gioLib, "g_simple_action_set_state")
	bindSym(&ffi.Sym.GActionMapAddAction, gioLib, "g_action_map_add_action")
	bindSym(&ffi.Sym.GSimpleActionGroupNew, gioLib, "g_simple_action_group_new")
	bindSym(&ffi.Sym.GtkWidgetInsertActionGroup, gtkLib, "gtk_widget_insert_action_group")
	bindSym(&ffi.Sym.GActionMapRemoveAction, gioLib, "g_action_map_remove_action")

	bindNative()
	bindWidget()
	bindRasterGTK()
	bindDecor()
	bindCaptionIcons()
	bindFileDrop()
	bindValueDrag()
	bindValueDrop()
	bindFileDrag()
	bindPaste()
	bindEditCommands()
	bindSystem()
	bindEditing()
	bindAccess()
	bindTouchScroll()
	bindTouches()
	bindWindowPointer()
}

// bindCanvasLibs binds the GLib, GObject, Pango and Cairo symbols needed by
// text layout and canvas playback without GTK or a display.
func bindCanvasLibs() {
	bindSym(&ffi.Sym.GFree, glibLib, "g_free")
	gFree = ffi.GFree
	bindSym(&ffi.Sym.GObjectRef, gobjectLib, "g_object_ref")
	bindSym(&ffi.Sym.GObjectUnref, gobjectLib, "g_object_unref")
	if ffi.Sym.GObjectUnref != 0 {
		gObjectUnref = ffi.GObjectUnref
	}

	// Pango.
	bindSym(&ffi.Sym.PangoCairoFontMapNew, pangocairoLib, "pango_cairo_font_map_new")
	bindSym(&ffi.Sym.PangoCairoFontMapGetDefault, pangocairoLib, "pango_cairo_font_map_get_default")
	// Pango's fontconfig font maps, the default one among them.
	if ft2, err := purego.Dlopen("libpangoft2-1.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
		bindSym(&ffi.Sym.PangoFcFontMapConfigChanged, ft2, "pango_fc_font_map_config_changed")
	}
	bindSym(&ffi.Sym.PangoFontMapCreateContext, pangoLib, "pango_font_map_create_context")
	bindSym(&ffi.Sym.PangoFontMapLoadFont, pangoLib, "pango_font_map_load_font")
	bindSym(&ffi.Sym.GObjectUnref, gobjectLib, "g_object_unref") // PangoFontMap is a GObject
	bindSym(&ffi.Sym.PangoFontDescribeWithAbsoluteSize, pangoLib, "pango_font_describe_with_absolute_size")
	bindSym(&ffi.Sym.PangoFontDescriptionToString, pangoLib, "pango_font_description_to_string")
	bindSym(&ffi.Sym.PangoGlyphStringNew, pangoLib, "pango_glyph_string_new")
	bindSym(&ffi.Sym.PangoGlyphStringSetSize, pangoLib, "pango_glyph_string_set_size")
	bindSym(&ffi.Sym.PangoGlyphStringFree, pangoLib, "pango_glyph_string_free")
	bindSym(&ffi.Sym.PangoLayoutNew, pangoLib, "pango_layout_new")
	bindSym(&ffi.Sym.PangoLayoutSetAutoDir, pangoLib, "pango_layout_set_auto_dir")
	bindSym(&ffi.Sym.PangoLayoutGetContext, pangoLib, "pango_layout_get_context")
	bindSym(&ffi.Sym.PangoContextSetBaseDir, pangoLib, "pango_context_set_base_dir")
	bindSym(&ffi.Sym.PangoContextSetRoundGlyphPositions, pangoLib, "pango_context_set_round_glyph_positions")
	bindSym(&ffi.Sym.PangoLayoutSetText, pangoLib, "pango_layout_set_text")
	bindSym(&ffi.Sym.PangoLayoutGetText, pangoLib, "pango_layout_get_text")
	bindSym(&ffi.Sym.PangoLayoutSetWidth, pangoLib, "pango_layout_set_width")
	bindSym(&ffi.Sym.PangoLayoutSetHeight, pangoLib, "pango_layout_set_height")
	bindSym(&ffi.Sym.PangoLayoutSetWrap, pangoLib, "pango_layout_set_wrap")
	bindSym(&ffi.Sym.PangoLayoutSetEllipsize, pangoLib, "pango_layout_set_ellipsize")
	bindSym(&ffi.Sym.PangoLayoutSetAlignment, pangoLib, "pango_layout_set_alignment")
	bindSym(&ffi.Sym.PangoLayoutSetJustify, pangoLib, "pango_layout_set_justify")
	bindSym(&ffi.Sym.PangoLayoutSetIndent, pangoLib, "pango_layout_set_indent")
	bindSym(&ffi.Sym.PangoLayoutSetSpacing, pangoLib, "pango_layout_set_spacing")
	bindSym(&ffi.Sym.PangoLayoutSetFontDescription, pangoLib, "pango_layout_set_font_description")
	bindSym(&ffi.Sym.PangoLayoutSetAttributes, pangoLib, "pango_layout_set_attributes")
	bindSym(&ffi.Sym.PangoLayoutContextChanged, pangoLib, "pango_layout_context_changed")
	bindSym(&ffi.Sym.PangoLayoutGetSize, pangoLib, "pango_layout_get_size")
	bindSym(&ffi.Sym.PangoLayoutGetLineCount, pangoLib, "pango_layout_get_line_count")
	bindSym(&ffi.Sym.PangoLayoutGetBaseline, pangoLib, "pango_layout_get_baseline")
	bindSym(&ffi.Sym.PangoLayoutXyToIndex, pangoLib, "pango_layout_xy_to_index")
	pangoLayoutXyToIndex = ffi.PangoLayoutXyToIndex
	bindSym(&ffi.Sym.PangoLayoutIndexToPos, pangoLib, "pango_layout_index_to_pos")
	bindSym(&ffi.Sym.PangoLayoutIterNextCluster, pangoLib, "pango_layout_iter_next_cluster")
	bindSym(&ffi.Sym.PangoLayoutIterGetIndex, pangoLib, "pango_layout_iter_get_index")
	bindSym(&ffi.Sym.PangoLayoutIterGetClusterExtents, pangoLib, "pango_layout_iter_get_cluster_extents")
	bindSym(&ffi.Sym.PangoFontDescriptionFromString, pangoLib, "pango_font_description_from_string")
	bindSym(&ffi.Sym.PangoFontDescriptionGetFamily, pangoLib, "pango_font_description_get_family")
	bindSym(&ffi.Sym.PangoFontDescriptionNew, pangoLib, "pango_font_description_new")
	bindSym(&ffi.Sym.PangoFontDescriptionFree, pangoLib, "pango_font_description_free")
	bindSym(&ffi.Sym.PangoFontDescriptionSetFamily, pangoLib, "pango_font_description_set_family")
	bindSym(&ffi.Sym.PangoFontDescriptionSetAbsoluteSize, pangoLib, "pango_font_description_set_absolute_size")
	bindSym(&ffi.Sym.PangoFontDescriptionSetWeight, pangoLib, "pango_font_description_set_weight")
	bindSym(&ffi.Sym.PangoFontDescriptionSetStyle, pangoLib, "pango_font_description_set_style")
	bindSym(&ffi.Sym.PangoFontDescriptionSetVariations, pangoLib, "pango_font_description_set_variations")
	bindSym(&ffi.Sym.PangoAttrListNew, pangoLib, "pango_attr_list_new")
	bindSym(&ffi.Sym.PangoAttrListInsert, pangoLib, "pango_attr_list_insert")
	bindSym(&ffi.Sym.PangoAttrListUnref, pangoLib, "pango_attr_list_unref")
	bindSym(&ffi.Sym.PangoAttrFontDescNew, pangoLib, "pango_attr_font_desc_new")
	bindSym(&ffi.Sym.PangoAttrFamilyNew, pangoLib, "pango_attr_family_new")
	bindSym(&ffi.Sym.PangoLanguageFromString, pangoLib, "pango_language_from_string")
	bindSym(&ffi.Sym.PangoAttrLanguageNew, pangoLib, "pango_attr_language_new")
	bindSym(&ffi.Sym.PangoAttrAllowBreaksNew, pangoLib, "pango_attr_allow_breaks_new")
	bindSym(&ffi.Sym.PangoAttrSizeNewAbsolute, pangoLib, "pango_attr_size_new_absolute")
	bindSym(&ffi.Sym.PangoAttrWeightNew, pangoLib, "pango_attr_weight_new")
	bindSym(&ffi.Sym.PangoAttrStyleNew, pangoLib, "pango_attr_style_new")
	bindSym(&ffi.Sym.PangoAttrForegroundNew, pangoLib, "pango_attr_foreground_new")
	bindSym(&ffi.Sym.PangoAttrForegroundAlphaNew, pangoLib, "pango_attr_foreground_alpha_new")
	bindSym(&ffi.Sym.PangoAttrLetterSpacingNew, pangoLib, "pango_attr_letter_spacing_new")
	bindSym(&ffi.Sym.PangoAttrLineHeightNew, pangoLib, "pango_attr_line_height_new")
	bindSym(&ffi.Sym.PangoAttrLineHeightNewAbsolute, pangoLib, "pango_attr_line_height_new_absolute")
	bindSym(&ffi.Sym.PangoAttrUnderlineNew, pangoLib, "pango_attr_underline_new")
	bindSym(&ffi.Sym.PangoAttrStrikethroughNew, pangoLib, "pango_attr_strikethrough_new")
	bindSym(&ffi.Sym.PangoAttrRiseNew, pangoLib, "pango_attr_rise_new")
	bindSym(&ffi.Sym.PangoAttrStrikethroughColorNew, pangoLib, "pango_attr_strikethrough_color_new")
	bindSym(&ffi.Sym.PangoAttrShapeNew, pangoLib, "pango_attr_shape_new")
	bindSym(&ffi.Sym.PangoAttrFontFeaturesNew, pangoLib, "pango_attr_font_features_new")
	bindSym(&ffi.Sym.PangoContextGetMetrics, pangoLib, "pango_context_get_metrics")
	bindSym(&ffi.Sym.PangoFontMetricsUnref, pangoLib, "pango_font_metrics_unref")
	bindSym(&ffi.Sym.PangoFontGetMetrics, pangoLib, "pango_font_get_metrics")
	bindSym(&ffi.Sym.PangoFontMetricsGetDescent, pangoLib, "pango_font_metrics_get_descent")
	bindSym(&ffi.Sym.PangoFontMetricsGetUnderlinePosition, pangoLib, "pango_font_metrics_get_underline_position")
	bindSym(&ffi.Sym.PangoFontMetricsGetUnderlineThickness, pangoLib, "pango_font_metrics_get_underline_thickness")
	bindSym(&ffi.Sym.PangoFontMetricsGetStrikethroughPosition, pangoLib, "pango_font_metrics_get_strikethrough_position")
	bindSym(&ffi.Sym.PangoFontMetricsGetStrikethroughThickness, pangoLib, "pango_font_metrics_get_strikethrough_thickness")
	bindSym(&ffi.Sym.PangoLayoutGetExtents, pangoLib, "pango_layout_get_extents")
	bindSym(&ffi.Sym.PangoLayoutGetIter, pangoLib, "pango_layout_get_iter")
	bindSym(&ffi.Sym.PangoLayoutIterFree, pangoLib, "pango_layout_iter_free")
	bindSym(&ffi.Sym.PangoLayoutIterNextLine, pangoLib, "pango_layout_iter_next_line")
	bindSym(&ffi.Sym.PangoLayoutIterNextRun, pangoLib, "pango_layout_iter_next_run")
	bindSym(&ffi.Sym.PangoLayoutIterGetLineReadonly, pangoLib, "pango_layout_iter_get_line_readonly")
	bindSym(&ffi.Sym.PangoLayoutIterGetRunReadonly, pangoLib, "pango_layout_iter_get_run_readonly")
	bindSym(&ffi.Sym.PangoLayoutIterGetBaseline, pangoLib, "pango_layout_iter_get_baseline")
	bindSym(&ffi.Sym.PangoLayoutIterGetRunBaseline, pangoLib, "pango_layout_iter_get_run_baseline")
	bindSym(&ffi.Sym.PangoLayoutIterGetRunExtents, pangoLib, "pango_layout_iter_get_run_extents")
	bindSym(&ffi.Sym.PangoLayoutIterGetLineExtents, pangoLib, "pango_layout_iter_get_line_extents")
	bindSym(&ffi.Sym.PangoLayoutLineGetXRanges, pangoLib, "pango_layout_line_get_x_ranges")
	bindSym(&ffi.Sym.PangoCairoCreateLayout, pangocairoLib, "pango_cairo_create_layout")
	bindSym(&ffi.Sym.PangoCairoShowLayout, pangocairoLib, "pango_cairo_show_layout")
	bindSym(&ffi.Sym.PangoCairoShowGlyphItem, pangocairoLib, "pango_cairo_show_glyph_item")
	bindSym(&ffi.Sym.PangoCairoUpdateLayout, pangocairoLib, "pango_cairo_update_layout")
	bindSym(&ffi.Sym.PangoCairoUpdateContext, pangocairoLib, "pango_cairo_update_context")

	// Cairo.
	bindSym(&ffi.Sym.CairoImageSurfaceCreate, cairoLib, "cairo_image_surface_create")
	bindSym(&ffi.Sym.CairoCreate, cairoLib, "cairo_create")
	bindSym(&ffi.Sym.CairoDestroy, cairoLib, "cairo_destroy")
	bindSym(&ffi.Sym.CairoSurfaceDestroy, cairoLib, "cairo_surface_destroy")
	bindSym(&ffi.Sym.CairoSurfaceFlush, cairoLib, "cairo_surface_flush")
	bindSym(&ffi.Sym.CairoSurfaceMarkDirty, cairoLib, "cairo_surface_mark_dirty")
	bindSym(&ffi.Sym.CairoImageSurfaceGetData, cairoLib, "cairo_image_surface_get_data")
	bindSym(&ffi.Sym.CairoImageSurfaceGetStride, cairoLib, "cairo_image_surface_get_stride")
	bindSym(&ffi.Sym.CairoSetSourceRgba, cairoLib, "cairo_set_source_rgba")
	bindSym(&ffi.Sym.CairoPaint, cairoLib, "cairo_paint")
	bindSym(&ffi.Sym.CairoPaintWithAlpha, cairoLib, "cairo_paint_with_alpha")
	bindSym(&ffi.Sym.CairoRectangle, cairoLib, "cairo_rectangle")
	bindSym(&ffi.Sym.CairoArc, cairoLib, "cairo_arc")
	bindSym(&ffi.Sym.CairoArcNegative, cairoLib, "cairo_arc_negative")
	bindSym(&ffi.Sym.CairoSetFillRule, cairoLib, "cairo_set_fill_rule")
	bindSym(&ffi.Sym.CairoIdentityMatrix, cairoLib, "cairo_identity_matrix")
	bindSym(&ffi.Sym.CairoNewSubPath, cairoLib, "cairo_new_sub_path")
	bindSym(&ffi.Sym.CairoNewPath, cairoLib, "cairo_new_path")
	bindSym(&ffi.Sym.CairoGetCurrentPoint, cairoLib, "cairo_get_current_point")
	bindSym(&ffi.Sym.CairoClosePath, cairoLib, "cairo_close_path")
	bindSym(&ffi.Sym.CairoFill, cairoLib, "cairo_fill")
	bindSym(&ffi.Sym.CairoFillPreserve, cairoLib, "cairo_fill_preserve")
	bindSym(&ffi.Sym.CairoStroke, cairoLib, "cairo_stroke")
	bindSym(&ffi.Sym.CairoSave, cairoLib, "cairo_save")
	bindSym(&ffi.Sym.CairoRestore, cairoLib, "cairo_restore")
	bindSym(&ffi.Sym.CairoTranslate, cairoLib, "cairo_translate")
	bindSym(&ffi.Sym.CairoScale, cairoLib, "cairo_scale")
	bindSym(&ffi.Sym.CairoRotate, cairoLib, "cairo_rotate")
	bindSym(&ffi.Sym.CairoClip, cairoLib, "cairo_clip")
	bindSym(&ffi.Sym.CairoMoveTo, cairoLib, "cairo_move_to")
	bindSym(&ffi.Sym.CairoLineTo, cairoLib, "cairo_line_to")
	bindSym(&ffi.Sym.CairoCurveTo, cairoLib, "cairo_curve_to")
	bindSym(&ffi.Sym.CairoSetLineWidth, cairoLib, "cairo_set_line_width")
	bindSym(&ffi.Sym.CairoSetLineCap, cairoLib, "cairo_set_line_cap")
	bindSym(&ffi.Sym.CairoSetLineJoin, cairoLib, "cairo_set_line_join")
	bindSym(&ffi.Sym.CairoPushGroup, cairoLib, "cairo_push_group")
	bindSym(&ffi.Sym.CairoPopGroupToSource, cairoLib, "cairo_pop_group_to_source")
	bindSym(&ffi.Sym.CairoSetOperator, cairoLib, "cairo_set_operator")
	bindSym(&ffi.Sym.CairoSetSourceSurface, cairoLib, "cairo_set_source_surface")
	bindSym(&ffi.Sym.CairoGetSource, cairoLib, "cairo_get_source")
	bindSym(&ffi.Sym.CairoPatternSetFilter, cairoLib, "cairo_pattern_set_filter")
	bindSym(&ffi.Sym.CairoSurfaceWriteToPng, cairoLib, "cairo_surface_write_to_png")
	bindCanvas(cairoLib, pangocairoLib)
}

func gdkMonitorGetGeometry(a0 uintptr, a1 *gdkMonitorRectangle) {
	ffi.GdkMonitorGetGeometry(a0, unsafe.Pointer(a1))
}

func gdkX11MonitorGetWorkarea(a0 uintptr, a1 *gdkMonitorRectangle) {
	ffi.GdkX11MonitorGetWorkarea(a0, unsafe.Pointer(a1))
}

func pangoLayoutSetAutoDir(a0 uintptr, a1 bool) { ffi.PangoLayoutSetAutoDir(a0, boolInt(a1)) }

func pangoContextSetRoundGlyphPositions(a0 uintptr, a1 bool) {
	ffi.PangoContextSetRoundGlyphPositions(a0, boolInt(a1))
}

func pangoLayoutSetJustify(a0 uintptr, a1 bool) { ffi.PangoLayoutSetJustify(a0, boolInt(a1)) }

func pangoLayoutIndexToPos(a0 uintptr, a1 int32, a2 *pangoRectangle) {
	ffi.PangoLayoutIndexToPos(a0, a1, unsafe.Pointer(a2))
}

func pangoLayoutIterGetClusterExt(a0 uintptr, a1 *pangoRectangle, a2 *pangoRectangle) {
	ffi.PangoLayoutIterGetClusterExtents(a0, unsafe.Pointer(a1), unsafe.Pointer(a2))
}

func pangoAttrShapeNew(a0 *pangoRectangle, a1 *pangoRectangle) uintptr {
	return ffi.PangoAttrShapeNew(unsafe.Pointer(a0), unsafe.Pointer(a1))
}

func pangoLayoutGetExtents(a0 uintptr, a1 *pangoRectangle, a2 *pangoRectangle) {
	ffi.PangoLayoutGetExtents(a0, unsafe.Pointer(a1), unsafe.Pointer(a2))
}

func pangoLayoutIterGetRunExtents(a0 uintptr, a1 *pangoRectangle, a2 *pangoRectangle) {
	ffi.PangoLayoutIterGetRunExtents(a0, unsafe.Pointer(a1), unsafe.Pointer(a2))
}

func pangoLayoutIterGetLineExtents(a0 uintptr, a1 *pangoRectangle, a2 *pangoRectangle) {
	ffi.PangoLayoutIterGetLineExtents(a0, unsafe.Pointer(a1), unsafe.Pointer(a2))
}

func gObjectSetProperty(a0 uintptr, a1 *byte, a2 *gValue) {
	ffi.GObjectSetProperty(a0, a1, unsafe.Pointer(a2))
}

//go:build linux && !android

package linux

import (
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// hosted is a native widget filling a view, as NSH's natives are: a web
// view's page or placeholder, a video's picture or a native component's
// widget. It is a child of the
// view's widget, after the view's children, given the view's frame at
// every allocation, so ancestors clip it to their rounded bounds, later
// views cover it and the view's opacity and transform apply to it.
type hosted struct {
	child   uintptr
	signals []signal // connected to the view's own objects
}

// signal is a handler connected to an instance, disconnected when its
// view goes so nothing reaches a view the window has forgotten.
type signal struct {
	instance uintptr
	id       uint64
}

// hosted returns v's hosted widget, nil for views without one.
func (v *view) hosted() *hosted {
	switch {
	case v.web != nil:
		return &v.web.hosted
	case v.video != nil:
		return &v.video.hosted
	case v.native != nil:
		return &v.native.hosted
	case v.shader != nil:
		return &v.shader.hosted
	case v.gpu != nil:
		return &v.gpu.hosted
	}
	return nil
}

// host makes child v's hosted widget. A child that is not a target
// leaves pointer events to the view.
func (w *window) host(v *view, h *hosted, child uintptr, target bool) {
	w.setHostedChild(v, h, child)
	if child != 0 {
		ffi.GtkWidgetSetCanTarget(child, boolInt(target))
	}
}

// hostUnder makes child v's hosted widget beneath v's app children so HUD overlays render above it.
func (w *window) hostUnder(v *view, h *hosted, child uintptr, target bool) {
	if h.child != 0 {
		w.unparentWidget(h.child)
		gObjectUnref(h.child)
	}
	h.child = child
	if child != 0 {
		ffi.GObjectRefSink(child)
		first := ffi.GtkWidgetGetFirstChild(v.widget)
		ffi.GtkWidgetInsertBefore(child, v.widget, first)
		ffi.GtkWidgetSetCanTarget(child, boolInt(target))
		w.queueAllocate(v.widget)
	}
}

// setHostedChild replaces what v shows of its own.
func (w *window) setHostedChild(v *view, h *hosted, child uintptr) {
	if h.child != 0 {
		w.unparentWidget(h.child)
		gObjectUnref(h.child)
	}
	h.child = child
	if child != 0 {
		ffi.GObjectRefSink(child)
		ffi.GtkWidgetSetParent(child, v.widget)
		if w.embedded && w.dir != 0 {
			directTree(child, w.dir)
		}
		w.queueAllocate(v.widget)
	}
}

// connect connects fn to the signal of instance, one of v's native
// objects, until v's widget goes; the callback finds v by instance.
func (w *window) connect(v *view, instance uintptr, name string, fn uintptr) {
	h := v.hosted()
	w.natives[instance] = v
	h.signals = append(h.signals, signal{instance, gSignalConnect(instance, name, fn, w.handle)})
}

// unhost disconnects h's handlers and lets what it shows go.
func (w *window) unhost(v *view, h *hosted) {
	for _, s := range h.signals {
		gSignalHandlerDisconnect(s.instance, s.id)
		delete(w.natives, s.instance)
	}
	h.signals = nil
	w.setHostedChild(v, h, 0)
}

// nativeOf returns the live view that one of its native objects, p,
// belongs to.
func nativeOf(data, p uintptr) (*window, *view) {
	w := windowOf(data)
	if w == nil || w.closing.Load() {
		return nil, nil
	}
	v := w.natives[p]
	if v == nil || v.deleted {
		return nil, nil
	}
	return w, v
}

// controlAt returns the view whose hosted control (a page, a video with
// GTK's controls or a native component) is or holds widget, or nil.
func (w *window) controlAt(widget uintptr) *view {
	for ; widget != 0 && widget != w.surface; widget = ffi.GtkWidgetGetParent(widget) {
		r, ok := lookupWidget(ffi.GtkWidgetGetParent(widget))
		if !ok || r.v == nil || r.scrollContent {
			continue
		}
		v := r.v
		if h := v.hosted(); h != nil && h.child == widget &&
			(v.web != nil && v.web.widget == widget || v.video != nil && v.video.controls || v.native != nil) {
			return v
		}
		return nil
	}
	return nil
}

// hostsControls reports whether a page, a video's controls or a native
// component is hosted.
func (w *window) hostsControls() bool {
	for p, v := range w.natives {
		if v.web != nil && v.web.widget == p || v.video != nil && v.video.controls || v.native != nil && v.native.child == p {
			return true
		}
	}
	return false
}

// nativeAt reports whether widget is, or is inside, a native widget that
// takes its own presses: an entry, a page, a video's controls or a
// native component.
func (w *window) nativeAt(widget uintptr) bool {
	for p := widget; p != 0 && p != w.surface; p = ffi.GtkWidgetGetParent(p) {
		if _, ok := w.entries[p]; ok {
			return true
		}
	}
	return w.controlAt(widget) != nil
}

// GTK's enums for hosted widgets.
const (
	gtkJustifyCenter = 2 // GTK_JUSTIFY_CENTER

	gtkContentFitFill      = 0
	gtkContentFitContain   = 1
	gtkContentFitCover     = 2
	gtkContentFitScaleDown = 3
)

// The bindings of hosted widgets: web view placeholders and videos.
var (
	gSignalHandlerDisconnect func(uintptr, uint64)
	gtkMediaFileClear        func(uintptr)
	gtkMediaStreamSetPlaying func(uintptr, int32)
	gtkMediaStreamGetPlaying func(uintptr) int32
	gtkMediaStreamGetEnded   func(uintptr) int32
	gtkMediaStreamIsPrepared func(uintptr) int32
	gtkMediaStreamGetError   func(uintptr) uintptr
)

// bindNative registers the bindings of hosted widgets; bind calls it.
func bindNative() {
	bindSym(&ffi.Sym.GObjectNew, gobjectLib, "g_object_new")
	bindSym(&ffi.Sym.GSignalHandlerDisconnect, gobjectLib, "g_signal_handler_disconnect")
	gSignalHandlerDisconnect = ffi.GSignalHandlerDisconnect
	bindSym(&ffi.Sym.GFileNewForPath, gioLib, "g_file_new_for_path")
	bindSym(&ffi.Sym.GFileNewForUri, gioLib, "g_file_new_for_uri")
	gtk := func(fn *uintptr, name string) { bindSym(fn, gtkLib, name) }
	gtk(&ffi.Sym.GtkWidgetSetCanTarget, "gtk_widget_set_can_target")
	gtk(&ffi.Sym.GtkGestureSetState, "gtk_gesture_set_state")
	gtk(&ffi.Sym.GtkLabelNew, "gtk_label_new")
	gtk(&ffi.Sym.GtkLabelSetMarkup, "gtk_label_set_markup")
	gtk(&ffi.Sym.GtkLabelSetWrap, "gtk_label_set_wrap")
	gtk(&ffi.Sym.GtkLabelSetEllipsize, "gtk_label_set_ellipsize")
	gtk(&ffi.Sym.GtkLabelSetLines, "gtk_label_set_lines")
	gtk(&ffi.Sym.GtkLabelSetJustify, "gtk_label_set_justify")
	gtk(&ffi.Sym.GtkMediaFileNewForFile, "gtk_media_file_new_for_file")
	gtk(&ffi.Sym.GtkMediaFileClear, "gtk_media_file_clear")
	gtkMediaFileClear = ffi.GtkMediaFileClear
	gtk(&ffi.Sym.GtkMediaStreamSetMuted, "gtk_media_stream_set_muted")
	gtk(&ffi.Sym.GtkMediaStreamSetVolume, "gtk_media_stream_set_volume")
	gtk(&ffi.Sym.GtkMediaStreamSetLoop, "gtk_media_stream_set_loop")
	gtk(&ffi.Sym.GtkMediaStreamSetPlaying, "gtk_media_stream_set_playing")
	gtkMediaStreamSetPlaying = ffi.GtkMediaStreamSetPlaying
	gtk(&ffi.Sym.GtkMediaStreamGetPlaying, "gtk_media_stream_get_playing")
	gtkMediaStreamGetPlaying = ffi.GtkMediaStreamGetPlaying
	gtk(&ffi.Sym.GtkMediaStreamGetEnded, "gtk_media_stream_get_ended")
	gtkMediaStreamGetEnded = ffi.GtkMediaStreamGetEnded
	gtk(&ffi.Sym.GtkMediaStreamIsPrepared, "gtk_media_stream_is_prepared")
	gtkMediaStreamIsPrepared = ffi.GtkMediaStreamIsPrepared
	gtk(&ffi.Sym.GtkMediaStreamHasVideo, "gtk_media_stream_has_video")
	gtk(&ffi.Sym.GtkMediaStreamHasAudio, "gtk_media_stream_has_audio")
	gtk(&ffi.Sym.GtkMediaStreamGetDuration, "gtk_media_stream_get_duration")
	gtk(&ffi.Sym.GtkMediaStreamGetTimestamp, "gtk_media_stream_get_timestamp")
	gtk(&ffi.Sym.GtkMediaStreamIsSeekable, "gtk_media_stream_is_seekable")
	gtk(&ffi.Sym.GtkMediaStreamIsSeeking, "gtk_media_stream_is_seeking")
	gtk(&ffi.Sym.GtkMediaStreamSeek, "gtk_media_stream_seek")
	gtk(&ffi.Sym.GtkMediaStreamGetError, "gtk_media_stream_get_error")
	gtkMediaStreamGetError = ffi.GtkMediaStreamGetError
	gtk(&ffi.Sym.GdkPaintableGetIntrinsicWidth, "gdk_paintable_get_intrinsic_width")
	gtk(&ffi.Sym.GdkPaintableGetIntrinsicHeight, "gdk_paintable_get_intrinsic_height")
	gtk(&ffi.Sym.GtkPictureNew, "gtk_picture_new")
	gtk(&ffi.Sym.GtkPictureSetPaintable, "gtk_picture_set_paintable")
	gtk(&ffi.Sym.GtkPictureSetContentFit, "gtk_picture_set_content_fit")
	gtk(&ffi.Sym.GtkPictureSetCanShrink, "gtk_picture_set_can_shrink")
	gtk(&ffi.Sym.GtkVideoNew, "gtk_video_new")
	gtk(&ffi.Sym.GtkVideoSetAutoplay, "gtk_video_set_autoplay")
	gtk(&ffi.Sym.GtkVideoSetMediaStream, "gtk_video_set_media_stream")
	gtk(&ffi.Sym.GtkVideoSetLoop, "gtk_video_set_loop")
}

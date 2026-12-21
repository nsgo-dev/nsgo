//go:build linux && !android

package linux

import (
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// videoGST binds GstPlay, which supplies the pipeline for Linux videos that can change rate. Its NsgoMediaStream keeps the same paintable and GTK control APIs as the fallback GtkMediaFile.
var videoGST struct {
	streamType                                                    uintptr
	classInit, paintableInit                                      uintptr
	playStream, pauseStream, seekStream, audioStream              uintptr
	snapshot, width, height                                       uintptr
	contentsChanged, sizeChanged, sampleReady, drawSample         uintptr
	progress, mediaInfo, state, seekDone, end, buffer, mediaError uintptr

	pipeline      func(uintptr) uintptr
	stop          func(uintptr)
	mediaDuration func(uintptr) uint64
	currentInfo   func(uintptr) uintptr
	seekable      func(uintptr) int32

	newError                                                  func(uint32, int32, *byte) uintptr
	ioErrorQuark                                              func() uint32
	gtkUpdate                                                 func(uintptr, int64)
	gtkEnded, gtkSeekDone, invalidateContents, invalidateSize func(uintptr)
	gtkSeekPending, gtkLoop                                   func(uintptr) int32
	gtkError                                                  func(uintptr, uintptr)

	runDispose    func(uintptr)
	findSource    func(uintptr, uintptr) uintptr
	destroySource func(uintptr)
	elementState  func(uintptr, *int32, *int32, uint64) int32

	sourceAdded uintptr
}

var (
	bindVideoGSTOnce sync.Once
	bindVideoGSTVal  bool
)

func bindVideoGST() bool {
	bindVideoGSTOnce.Do(func() {
		bindVideoGSTVal = func() bool {
			// gst_play_new aborts the process through g_error when playbin3 is missing.
			if !gstFeature("scaletempo") || !gstFeature("playbin3") {
				return false
			}
			libraries := []struct {
				name    string
				symbols map[string]*uintptr
			}{
				{"libgstplay-1.0.so.0", map[string]*uintptr{
					"gst_play_new": &ffi.Sym.GstPlayNew, "gst_play_get_pipeline": &ffi.Sym.GstPlayGetPipeline,
					"gst_play_signal_adapter_new": &ffi.Sym.GstPlaySignalAdapterNew,
					"gst_play_play":               &ffi.Sym.GstPlayPlay, "gst_play_pause": &ffi.Sym.GstPlayPause, "gst_play_stop": &ffi.Sym.GstPlayStop,
					"gst_play_set_uri": &ffi.Sym.GstPlaySetUri, "gst_play_set_rate": &ffi.Sym.GstPlaySetRate,
					"gst_play_set_mute": &ffi.Sym.GstPlaySetMute, "gst_play_set_volume": &ffi.Sym.GstPlaySetVolume, "gst_play_seek": &ffi.Sym.GstPlaySeek,
					"gst_play_get_position": &ffi.Sym.GstPlayGetPosition, "gst_play_get_media_info": &ffi.Sym.GstPlayGetMediaInfo,
					"gst_play_media_info_get_duration":                &ffi.Sym.GstPlayMediaInfoGetDuration,
					"gst_play_media_info_get_number_of_audio_streams": &ffi.Sym.GstPlayMediaInfoGetNumberOfAudioStreams,
					"gst_play_media_info_get_number_of_video_streams": &ffi.Sym.GstPlayMediaInfoGetNumberOfVideoStreams,
					"gst_play_media_info_is_seekable":                 &ffi.Sym.GstPlayMediaInfoIsSeekable,
				}},
				{"libgstreamer-1.0.so.0", map[string]*uintptr{
					"gst_element_factory_make": &ffi.Sym.GstElementFactoryMake, "gst_caps_from_string": &ffi.Sym.GstCapsFromString,
					"gst_mini_object_unref": &ffi.Sym.GstMiniObjectUnref,
					"gst_sample_get_caps":   &ffi.Sym.GstSampleGetCaps, "gst_sample_get_buffer": &ffi.Sym.GstSampleGetBuffer,
					"gst_caps_get_structure": &ffi.Sym.GstCapsGetStructure, "gst_structure_get_int": &ffi.Sym.GstStructureGetInt,
					"gst_buffer_extract_dup": &ffi.Sym.GstBufferExtractDup, "gst_element_get_state": &ffi.Sym.GstElementGetState,
					"gst_element_set_state": &ffi.Sym.GstElementSetState, "gst_bin_iterate_elements": &ffi.Sym.GstBinIterateElements,
					"gst_iterator_next": &ffi.Sym.GstIteratorNext, "gst_iterator_free": &ffi.Sym.GstIteratorFree,
				}},
				{"libgstapp-1.0.so.0", map[string]*uintptr{
					"gst_app_sink_set_caps": &ffi.Sym.GstAppSinkSetCaps, "gst_app_sink_try_pull_sample": &ffi.Sym.GstAppSinkTryPullSample,
					"gst_app_sink_try_pull_preroll": &ffi.Sym.GstAppSinkTryPullPreroll,
				}},
				{"libgstvideo-1.0.so.0", map[string]*uintptr{"gst_buffer_get_video_meta": &ffi.Sym.GstBufferGetVideoMeta}},
			}
			videoGST.mediaDuration = ffi.GstPlayMediaInfoGetDuration
			videoGST.currentInfo = ffi.GstPlayGetMediaInfo
			videoGST.seekable = ffi.GstPlayMediaInfoIsSeekable
			videoGST.elementState = ffi.GstElementGetState
			videoGST.pipeline = ffi.GstPlayGetPipeline
			videoGST.stop = ffi.GstPlayStop
			for _, dll := range libraries {
				h, err := purego.Dlopen(dll.name, purego.RTLD_NOW|purego.RTLD_LOCAL)
				if err != nil {
					return false
				}
				if dll.name == "libgstreamer-1.0.so.0" {
					bindVideoHTTP(h)
				}
				for name, fn := range dll.symbols {
					symbol, err := purego.Dlsym(h, name)
					if err != nil {
						return false
					}
					*fn = symbol
				}
			}
			for name, fn := range map[string]*uintptr{
				"gtk_media_stream_get_type": &ffi.Sym.GtkMediaStreamGetType, "gdk_paintable_get_type": &ffi.Sym.GdkPaintableGetType,
				"gtk_media_stream_stream_prepared": &ffi.Sym.GtkMediaStreamStreamPrepared,
				"gtk_media_stream_update":          &ffi.Sym.GtkMediaStreamUpdate, "gtk_media_stream_stream_ended": &ffi.Sym.GtkMediaStreamStreamEnded,
				"gtk_media_stream_is_seeking": &ffi.Sym.GtkMediaStreamIsSeeking, "gtk_media_stream_seek_success": &ffi.Sym.GtkMediaStreamSeekSuccess,
				"gtk_media_stream_gerror": &ffi.Sym.GtkMediaStreamGerror, "gtk_media_stream_get_loop": &ffi.Sym.GtkMediaStreamGetLoop,
				"gdk_paintable_invalidate_contents": &ffi.Sym.GdkPaintableInvalidateContents, "gdk_paintable_invalidate_size": &ffi.Sym.GdkPaintableInvalidateSize,
			} {
				bindSym(fn, gtkLib, name)
			}
			videoGST.gtkUpdate = ffi.GtkMediaStreamUpdate
			videoGST.gtkEnded = ffi.GtkMediaStreamStreamEnded
			videoGST.gtkSeekDone = ffi.GtkMediaStreamSeekSuccess
			videoGST.invalidateContents = ffi.GdkPaintableInvalidateContents
			videoGST.invalidateSize = ffi.GdkPaintableInvalidateSize
			videoGST.gtkSeekPending = ffi.GtkMediaStreamIsSeeking
			videoGST.gtkLoop = ffi.GtkMediaStreamGetLoop
			if ffi.Sym.GtkMediaStreamGerror != 0 {
				videoGST.gtkError = ffi.GtkMediaStreamGerror
			}
			bindSym(&ffi.Sym.GObjectSet, gobjectLib, "g_object_set")
			bindSym(&ffi.Sym.GObjectSet, gobjectLib, "g_object_set")
			bindSym(&ffi.Sym.GObjectSet, gobjectLib, "g_object_set")
			bindSym(&ffi.Sym.GObjectRefSink, gobjectLib, "g_object_ref_sink")
			bindSym(&ffi.Sym.GObjectRunDispose, gobjectLib, "g_object_run_dispose")
			videoGST.runDispose = ffi.GObjectRunDispose
			bindSym(&ffi.Sym.GMainContextFindSourceByUserData, glibLib, "g_main_context_find_source_by_user_data")
			videoGST.findSource = ffi.GMainContextFindSourceByUserData
			bindSym(&ffi.Sym.GSourceDestroy, glibLib, "g_source_destroy")
			videoGST.destroySource = ffi.GSourceDestroy
			bindSym(&ffi.Sym.GValueGetObject, gobjectLib, "g_value_get_object")
			bindSym(&ffi.Sym.GValueUnset, gobjectLib, "g_value_unset")
			bindSym(&ffi.Sym.GTypeNameFromInstance, gobjectLib, "g_type_name_from_instance")
			bindSym(&ffi.Sym.GErrorCopy, glibLib, "g_error_copy")
			bindSym(&ffi.Sym.GErrorNewLiteral, glibLib, "g_error_new_literal")
			if ffi.Sym.GErrorNewLiteral != 0 {
				videoGST.newError = ffi.GErrorNewLiteral
			}
			bindSym(&ffi.Sym.GBytesNewTake, glibLib, "g_bytes_new_take")
			bindSym(&ffi.Sym.GFileGetUri, gioLib, "g_file_get_uri")
			bindSym(&ffi.Sym.GIoErrorQuark, gioLib, "g_io_error_quark")
			if ffi.Sym.GIoErrorQuark != 0 {
				videoGST.ioErrorQuark = ffi.GIoErrorQuark
			}

			videoGST.classInit = ffi.VideoClassInit(videoClassInit)
			videoGST.paintableInit = ffi.VideoPaintableInit(videoPaintableInit)
			videoGST.playStream = ffi.VideoStreamPlay(videoStreamPlay)
			videoGST.pauseStream = ffi.VideoStreamPause(videoStreamPause)
			videoGST.seekStream = ffi.VideoStreamSeek(videoStreamSeek)
			videoGST.audioStream = ffi.VideoStreamAudio(videoStreamAudio)
			videoGST.snapshot = ffi.VideoSnapshot(videoSnapshot)
			videoGST.width = ffi.VideoWidth(videoWidth)
			videoGST.height = ffi.VideoHeight(videoHeight)
			videoGST.contentsChanged = ffi.VideoContentsChanged(videoContentsChanged)
			videoGST.sizeChanged = ffi.VideoSizeChanged(videoSizeChanged)
			videoGST.sampleReady = ffi.VideoSampleReady(videoSampleReady)
			videoGST.drawSample = ffi.VideoDrawSample(videoDrawSample)
			videoGST.progress = ffi.VideoTimeChanged(videoTimeChanged)
			videoGST.mediaInfo = ffi.VideoMediaInfo(videoMediaInfo)
			videoGST.state = ffi.VideoStateChanged(videoStateChanged)
			videoGST.seekDone = ffi.VideoSeekDone(videoSeekDone)
			videoGST.end = ffi.VideoStreamEnd(videoStreamEnd)
			videoGST.buffer = ffi.VideoStreamBuffer(videoStreamBuffer)
			videoGST.mediaError = ffi.VideoStreamError(videoStreamError)
			videoGST.sourceAdded = ffi.VideoSourceAdded(videoSourceAdded)

			base := ffi.GtkMediaStreamGetType()
			var layout gTypeQuery
			gTypeQueryFn(base, &layout)
			// GtkMediaStreamClass has six callbacks and eight reserved slots following GObjectClass.
			if layout.classSize != objectClassSize+14*8 {
				return false
			}
			videoGST.streamType = ffi.GTypeRegisterStaticSimple(base, cstr("NsgoMediaStream"), layout.classSize, videoGST.classInit, layout.instanceSize, 0, 0)
			if videoGST.streamType == 0 {
				return false
			}
			gTypeAddInterfaceStatic(videoGST.streamType, ffi.GdkPaintableGetType(), &gInterfaceInfo{init: videoGST.paintableInit})
			return true
		}()
	})
	return bindVideoGSTVal
}

func videoClassInit(class, _ uintptr) {
	setSlot(class, objectClassSize, videoGST.playStream)
	setSlot(class, objectClassSize+8, videoGST.pauseStream)
	setSlot(class, objectClassSize+16, videoGST.seekStream)
	setSlot(class, objectClassSize+24, videoGST.audioStream)
}

func videoPaintableInit(iface, _ uintptr) {
	// The paintable slots follow the two GTypes of GTypeInterface.
	setSlot(iface, 2*8, videoGST.snapshot)
	setSlot(iface, 5*8, videoGST.width)
	setSlot(iface, 6*8, videoGST.height)
}

// Players and their paintables are owned by GTK's main thread. The streaming threads can only queue a request to pull the latest frame.
var (
	gstVideos       = map[uintptr]*gstVideo{}
	gstVideoSamples sync.Map
	nextGSTVideo    uintptr
	// videoPipelineHook, when set by a test, runs on a new GstPlay pipeline before its URI is configured.
	videoPipelineHook func(pipeline uintptr)
)

type gstVideo struct {
	w                                  *window
	v                                  *view
	stream, play, adapter, sink, image uintptr
	adapterSignals                     [7]uint64
	paintableSignals                   [2]uint64
	headerKey                          uintptr
	key                                uintptr
	rate                               float32
	appSink                            bool
	framePending                       atomic.Bool
	// Monotonic preroll progress markers; each forward step resets the load stall timer.
	prerollState  int32
	prerollBuffer int32
	prerollInfo   bool
}

func openGSTVideo(w *window, v *view, file uintptr, headers *driver.VideoHeaders) *gstVideo {
	if !bindVideoGST() {
		return nil
	}
	p := &gstVideo{w: w, v: v, rate: 1}
	p.play = ffi.GstPlayNew(0)
	pipeline := videoGST.pipeline(p.play)
	defer gObjectUnref(pipeline)
	filter := ffi.GstElementFactoryMake(cstr("scaletempo"), nil)
	if filter == 0 {
		gObjectUnref(p.play)
		return nil
	}
	ffi.GObjectRefSink(filter)
	ffi.GObjectSetPointer(pipeline, cstr("audio-filter"), filter, 0)
	gObjectUnref(filter)

	if p.sink = ffi.GstElementFactoryMake(cstr("gtk4paintablesink"), nil); p.sink != 0 {
		gObjectGet(p.sink, cstr("paintable"), unsafe.Pointer(&p.image), 0)
		if p.image == 0 {
			gObjectUnref(p.sink)
			p.sink = 0
		}
	}
	if p.sink == 0 {
		p.sink = ffi.GstElementFactoryMake(cstr("appsink"), nil)
		p.appSink = true
	}
	if p.sink == 0 {
		gObjectUnref(p.play)
		return nil
	}
	ffi.GObjectRefSink(p.sink)
	ffi.GObjectSetPointer(pipeline, cstr("video-sink"), p.sink, 0)
	gSignalConnect(pipeline, "deep-element-added", videoGST.sourceAdded, 0)
	p.stream = ffi.GObjectNew(videoGST.streamType, nil, 0, 0)
	gstVideos[p.stream] = p
	// GtkMediaStream and the play signal adapter both use the GTK main context. Register before setting the URI or prerolling.
	p.adapter = ffi.GstPlaySignalAdapterNew(p.play)
	p.adapterSignals = [7]uint64{
		gSignalConnect(p.adapter, "media-info-updated", videoGST.mediaInfo, p.stream),
		gSignalConnect(p.adapter, "state-changed", videoGST.state, p.stream),
		gSignalConnect(p.adapter, "position-updated", videoGST.progress, p.stream),
		gSignalConnect(p.adapter, "seek-done", videoGST.seekDone, p.stream),
		gSignalConnect(p.adapter, "end-of-stream", videoGST.end, p.stream),
		gSignalConnect(p.adapter, "buffering", videoGST.buffer, p.stream),
		gSignalConnect(p.adapter, "error", videoGST.mediaError, p.stream),
	}
	if p.appSink {
		p.prepareAppSink()
	} else {
		p.paintableSignals = [2]uint64{
			gSignalConnect(p.image, "invalidate-contents", videoGST.contentsChanged, p.stream),
			gSignalConnect(p.image, "invalidate-size", videoGST.sizeChanged, p.stream),
		}
	}
	uri := ffi.GFileGetUri(file)
	if headers.Len() > 0 {
		nextGSTVideo++
		p.headerKey = nextGSTVideo
		videoHTTPRequests.Store(p.headerKey, videoHTTPRequest{uri: goString(uri), headers: headers})
		gSignalConnect(pipeline, "source-setup", videoHTTP.setup, p.headerKey)
	}
	if videoPipelineHook != nil {
		videoPipelineHook(pipeline)
	}
	ffi.GstPlaySetUri(p.play, (*byte)(cPointer(uri)))
	gFree(uri)
	// Also load metadata and the first frame for a video opened paused.
	ffi.GstPlayPause(p.play)
	return p
}

func (p *gstVideo) prepareAppSink() {
	caps := ffi.GstCapsFromString(cstr("video/x-raw,format=RGBA"))
	ffi.GstAppSinkSetCaps(p.sink, caps)
	ffi.GstMiniObjectUnref(caps)
	ffi.GObjectSetInt(p.sink, cstr("emit-signals"), 1, 0)
	ffi.GObjectSetInt(p.sink, cstr("max-buffers"), 1, 0)
	ffi.GObjectSetInt(p.sink, cstr("drop"), 1, 0)
	ffi.GObjectSetInt(p.sink, cstr("enable-last-sample"), 0, 0)
	nextGSTVideo++
	p.key = nextGSTVideo
	gstVideoSamples.Store(p.key, p)
	gSignalConnect(p.sink, "new-sample", videoGST.sampleReady, p.key)
	gSignalConnect(p.sink, "new-preroll", videoGST.sampleReady, p.key)
}

func (p *gstVideo) close() {
	delete(gstVideos, p.stream)
	if p.headerKey != 0 {
		videoHTTPRequests.Delete(p.headerKey)
		p.headerKey = 0
	}
	if p.appSink && p.key != 0 {
		gstVideoSamples.Delete(p.key)
		p.key = 0
	}
	if p.adapter != 0 {
		for i, signal := range p.adapterSignals {
			if signal != 0 {
				gSignalHandlerDisconnect(p.adapter, signal)
				p.adapterSignals[i] = 0
			}
		}
	}
	for i, signal := range p.paintableSignals {
		if signal != 0 {
			gSignalHandlerDisconnect(p.image, signal)
			p.paintableSignals[i] = 0
		}
	}
	if p.play != 0 {
		retireGSTPlay(p.play, p.adapter)
		p.play, p.adapter = 0, 0
	}
	if p.sink != 0 {
		gObjectUnref(p.sink)
		p.sink = 0
	}
	if p.image != 0 {
		gObjectUnref(p.image)
		p.image = 0
	}
}

// retireGSTPlay releases a closed video's player, and its signal adapter, on a goroutine of their own, which keeps the player's last reference.
//
// Disposing a GstPlay joins its thread, which tears the pipeline down, and that can block for good: GStreamer before 1.24.11 deadlocks when a source is torn down while it is still being typefound (urisourcebin takes its state lock from the typefind thread, gstreamer#4075), as it is when a source changes right after it opened. Joined from the GTK thread, that freezes the app. Nor may the last reference drop on whichever thread holds one last: the player's own thread, and the streaming threads that read its properties from playbin's notify handlers, take passing references too, and GStreamer before upstream's "play: solve crash during dispose" either finalizes the player on its own thread without joining it, which then runs on freed memory, or joins it from a streaming thread the teardown waits for.
//
// So the adapter stops dispatching on the GTK thread first, while it is not dispatching, and the goroutine waits for the pipeline to settle, disposes the player itself, joining its thread there, and then lets the adapter go. A pipeline GStreamer deadlocks keeps the goroutine, rather than the GTK thread. The disposed player is never unreferenced: its dispose does not expect to run twice and would log a critical warning on the second run, and what it still holds after the first is a few strings and tags.
func retireGSTPlay(play, adapter uintptr) {
	if source := videoGST.findSource(0, adapter); source != 0 {
		videoGST.destroySource(source)
	}
	go func() {
		settleGSTPlay(play)
		videoGST.runDispose(play)
		gObjectUnref(adapter)
	}()
}

// settleGSTPlay waits, for a few seconds at most, for a closed player's pipeline to finish the state change it is in, so the player is not stopped while its source is still being typefound, which is where GStreamer before 1.24.11 deadlocks. A player closed right after it opened may not have started pausing yet, so it first waits for that.
func settleGSTPlay(play uintptr) {
	const (
		paused       = 3 // GST_STATE_PAUSED
		stateFailure = 0 // GST_STATE_CHANGE_FAILURE
		prerollNanos = uint64(5 * time.Second)
	)
	pipeline := videoGST.pipeline(play)
	defer gObjectUnref(pipeline)
	var state, pending int32
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if videoGST.elementState(pipeline, &state, &pending, 0) == stateFailure || state >= paused || pending >= paused {
			break
		}
	}
	videoGST.elementState(pipeline, &state, &pending, prerollNanos)
}

// videoSourceAdded runs on the thread that changes the pipeline's state when an element joins one of its bins. When uridecodebin3 adds its urisourcebin, it brings its decodebin3 to PAUSED first.
//
// uridecodebin3 starts its source on its way to PAUSED before its decodebin3 leaves READY, which it reaches only once uridecodebin3 hands the state change to GstBin (gstreamer#5450, in every release through 1.28). A thread that is descheduled in between lets the source's streaming thread link it to decodebin3 and send its stream collection first: decodebin3 then adds an identity element in READY, which refuses the first events and buffers as flushing, so the source pauses for good, the pipeline never prerolls, and nothing reports an error. A video then never loads, which a busy machine does now and then. decodebin3 goes to PAUSED in this transition anyway, so it gets there before its source starts instead.
func videoSourceAdded(_, bin, element, _ uintptr) {
	if goString(ffi.GTypeNameFromInstance(element)) != "GstURISourceBin" || goString(ffi.GTypeNameFromInstance(bin)) != "GstURIDecodeBin3" {
		return
	}
	const (
		paused     = 3 // GST_STATE_PAUSED
		iteratorOK = 1 // GST_ITERATOR_OK
	)
	var state, pending int32
	if videoGST.elementState(bin, &state, &pending, 0); state < paused && pending < paused {
		return
	}
	children := ffi.GstBinIterateElements(bin)
	defer ffi.GstIteratorFree(children)
	var child gValue
	defer gValueUnset(&child)
	for gstIteratorNext(children, &child) == iteratorOK {
		decoder := gValueGetObjectAt(&child)
		if goString(ffi.GTypeNameFromInstance(decoder)) != "GstDecodebin3" {
			continue
		}
		if videoGST.elementState(decoder, &state, &pending, 0); state < paused && pending < paused {
			ffi.GstElementSetState(decoder, paused)
		}
		return
	}
}

func videoSnapshot(stream, snap uintptr, width, height float64) {
	if p := gstVideos[stream]; p != nil && p.image != 0 {
		ffi.GdkPaintableSnapshot(p.image, snap, width, height)
	}
}

func videoWidth(stream uintptr) int32 {
	if p := gstVideos[stream]; p != nil && p.image != 0 {
		return ffi.GdkPaintableGetIntrinsicWidth(p.image)
	}
	return 0
}

func videoHeight(stream uintptr) int32 {
	if p := gstVideos[stream]; p != nil && p.image != 0 {
		return ffi.GdkPaintableGetIntrinsicHeight(p.image)
	}
	return 0
}

func videoContentsChanged(_, stream uintptr) {
	if gstVideos[stream] == nil {
		return
	}
	videoGST.invalidateContents(stream)
}

func videoSizeChanged(_, stream uintptr) {
	if gstVideos[stream] == nil {
		return
	}
	videoGST.invalidateSize(stream)
}

func videoSampleReady(_, key uintptr) int32 {
	if value, ok := gstVideoSamples.Load(key); ok && value.(*gstVideo).framePending.CompareAndSwap(false, true) {
		gIdleAdd(videoGST.drawSample, key)
	}
	return 0 // GST_FLOW_OK
}

func videoDrawSample(key uintptr) int32 {
	value, ok := gstVideoSamples.Load(key)
	if !ok {
		return 0
	}
	p := value.(*gstVideo)
	p.framePending.Store(false)
	sample := ffi.GstAppSinkTryPullSample(p.sink, 0)
	if sample == 0 {
		sample = ffi.GstAppSinkTryPullPreroll(p.sink, 0)
	}
	if sample != 0 {
		p.setFrame(sample)
		ffi.GstMiniObjectUnref(sample)
	}
	return 0
}

// GstVideoMeta's prefix through the first plane's stride (Linux has 64-bit targets). Buffers without this metadata use RGBA's packed rows.
type gstVideoPlane struct {
	metaFlags                                uint32
	metaInfo, buffer                         uintptr
	flags, format, id, width, height, planes uint32
	offset                                   [4]uintptr
	stride                                   [4]int32
}

func (p *gstVideo) setFrame(sample uintptr) {
	caps, buf := ffi.GstSampleGetCaps(sample), ffi.GstSampleGetBuffer(sample)
	if caps == 0 || buf == 0 {
		return
	}
	s := ffi.GstCapsGetStructure(caps, 0)
	var width, height int32
	if ffi.GstStructureGetInt(s, cstr("width"), &width) == 0 || ffi.GstStructureGetInt(s, cstr("height"), &height) == 0 ||
		width <= 0 || height <= 0 {
		return
	}
	offset, stride := uintptr(0), uintptr(width)*4
	if meta := ffi.GstBufferGetVideoMeta(buf); meta != 0 {
		plane := (*gstVideoPlane)(cPointer(meta))
		if int64(plane.stride[0]) < int64(width)*4 {
			return
		}
		offset, stride = plane.offset[0], uintptr(plane.stride[0])
	}
	size := stride*uintptr(height-1) + uintptr(width)*4
	var pixels, copied uintptr
	ffi.GstBufferExtractDup(buf, offset, size, &pixels, &copied)
	if copied != size || pixels == 0 {
		gFree(pixels)
		return
	}
	bytes := ffi.GBytesNewTake(pixels, copied)
	const rgba = 5 // GDK_MEMORY_R8G8B8A8
	texture := ffi.GdkMemoryTextureNew(width, height, rgba, bytes, stride)
	ffi.GBytesUnref(bytes)
	sizeChanged := videoWidth(p.stream) != width || videoHeight(p.stream) != height
	if p.image != 0 {
		gObjectUnref(p.image)
	}
	p.image = texture
	if sizeChanged {
		videoGST.invalidateSize(p.stream)
	}
	videoGST.invalidateContents(p.stream)
}

func videoStreamPlay(stream uintptr) int32 {
	if p := gstVideos[stream]; p != nil {
		ffi.GstPlayPlay(p.play)
		return 1
	}
	return 0
}

func videoStreamPause(stream uintptr) {
	if p := gstVideos[stream]; p != nil {
		ffi.GstPlayPause(p.play)
	}
}

func videoStreamSeek(stream uintptr, micros int64) {
	if p := gstVideos[stream]; p != nil {
		ffi.GstPlaySeek(p.play, uint64(micros)*1000)
	}
}

func videoStreamAudio(stream uintptr, muted int32, volume float64) {
	if p := gstVideos[stream]; p != nil {
		ffi.GstPlaySetMute(p.play, muted)
		ffi.GstPlaySetVolume(p.play, volume*volume*volume)
	}
}

func videoTimeChanged(_ uintptr, nanos uint64, stream uintptr) {
	if gstVideos[stream] == nil {
		return
	}
	if gtkMediaStreamIsPrepared(stream) == 0 {
		videoPrepareCurrent(stream)
	}
	if nanos != ^uint64(0) {
		videoGST.gtkUpdate(stream, int64(nanos/1000))
	}
}

func (p *gstVideo) prerollProgress() {
	if p.w != nil && p.v != nil && p.v.video != nil && p.v.video.player == p && !p.v.video.loaded && !p.v.video.failed {
		p.w.startLoadTimeout(p.v)
	}
}

func videoMediaInfo(_, info, stream uintptr) {
	p := gstVideos[stream]
	if p == nil {
		return
	}
	videoPrepare(stream, info, false)
	if info != 0 && !p.prerollInfo {
		p.prerollInfo = true
		p.prerollProgress()
	}
}

func videoStateChanged(_ uintptr, state int32, stream uintptr) {
	p := gstVideos[stream]
	if p == nil {
		return
	}
	const paused = 2 // GST_PLAY_STATE_PAUSED
	if state >= paused && gtkMediaStreamIsPrepared(stream) == 0 {
		videoPrepareCurrent(stream)
	}
	if state > p.prerollState {
		p.prerollState = state
		p.prerollProgress()
	}
}

func videoPrepareCurrent(stream uintptr) {
	if p := gstVideos[stream]; p != nil {
		if info := videoGST.currentInfo(p.play); info != 0 {
			videoPrepare(stream, info, true)
			gObjectUnref(info)
		}
	}
}

func videoPrepare(stream, info uintptr, allowLive bool) {
	if info == 0 || gtkMediaStreamIsPrepared(stream) != 0 {
		return
	}
	nanos := videoGST.mediaDuration(info)
	seekable := videoGST.seekable(info)
	if nanos == 0 || nanos == ^uint64(0) {
		if !allowLive || seekable != 0 {
			// GstPlay first describes some finite streams before it has queried their duration. Wait for the actual metadata.
			return
		}
		nanos = 0
	}
	audio := ffi.GstPlayMediaInfoGetNumberOfAudioStreams(info) > 0
	video := ffi.GstPlayMediaInfoGetNumberOfVideoStreams(info) > 0
	if audio || video {
		ffi.GtkMediaStreamStreamPrepared(stream, boolInt(audio), boolInt(video), seekable, int64(nanos/1000))
	}
}

func videoSeekDone(adapter uintptr, nanos uint64, stream uintptr) {
	if gstVideos[stream] == nil {
		return
	}
	if videoGST.gtkSeekPending(stream) != 0 {
		videoGST.gtkSeekDone(stream)
	}
	videoTimeChanged(adapter, nanos, stream)
}

func videoStreamEnd(_, stream uintptr) {
	if gstVideos[stream] == nil {
		return
	}
	if videoGST.gtkLoop(stream) != 0 {
		videoStreamSeek(stream, 0)
		return
	}
	videoGST.gtkEnded(stream)
}

func videoStreamBuffer(_ uintptr, percent int32, stream uintptr) {
	p := gstVideos[stream]
	if p == nil {
		return
	}
	if percent > p.prerollBuffer {
		p.prerollBuffer = percent
		p.prerollProgress()
	}
	if p.v != nil && p.v.video != nil && !p.v.video.failed {
		p.w.videoBuffer(p.v, percent < 100)
	}
}

func videoStreamError(_, err, _, stream uintptr) {
	if gstVideos[stream] == nil {
		return
	}
	if err != 0 && gtkMediaStreamGetError(stream) == 0 {
		videoGST.gtkError(stream, ffi.GErrorCopy(err))
	}
}

func gstIteratorNext(a0 uintptr, a1 *gValue) int32 {
	return ffi.GstIteratorNext(a0, unsafe.Pointer(a1))
}

func gValueGetObjectAt(a0 *gValue) uintptr { return ffi.GValueGetObjectAt(unsafe.Pointer(a0)) }

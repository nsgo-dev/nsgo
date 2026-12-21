//go:build linux && !android

package linux

import (
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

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

	newPlay, pipeline, newAdapter       func(uintptr) uintptr
	play, pause, stop                   func(uintptr)
	uri                                 func(uintptr, *byte)
	rate, volume                        func(uintptr, float64)
	mute                                func(uintptr, int32)
	seek                                func(uintptr, uint64)
	position, mediaDuration             func(uintptr) uint64
	currentInfo                         func(uintptr) uintptr
	audioStreams, videoStreams          func(uintptr) uint32
	seekable                            func(uintptr) int32
	element                             func(*byte, *byte) uintptr
	caps                                func(*byte) uintptr
	setCaps                             func(uintptr, uintptr)
	miniUnref                           func(uintptr)
	pullSample, pullPreroll             func(uintptr, uint64) uintptr
	sampleCaps, sampleBuffer, videoMeta func(uintptr) uintptr
	capsStructure                       func(uintptr, uint32) uintptr
	structureInt                        func(uintptr, *byte, *int32) int32
	extract                             func(uintptr, uintptr, uintptr, *uintptr, *uintptr)

	setObjectString                                           func(uintptr, *byte, *byte, uintptr)
	setObjectPointer                                          func(uintptr, *byte, uintptr, uintptr)
	setObjectInt                                              func(uintptr, *byte, int32, uintptr)
	refSink                                                   func(uintptr) uintptr
	fileURI                                                   func(uintptr) uintptr
	takeBytes                                                 func(uintptr, uintptr) uintptr
	copyError                                                 func(uintptr) uintptr
	newError                                                  func(uint32, int32, *byte) uintptr
	ioErrorQuark                                              func() uint32
	gtkPrepared                                               func(uintptr, int32, int32, int32, int64)
	gtkUpdate                                                 func(uintptr, int64)
	gtkEnded, gtkSeekDone, invalidateContents, invalidateSize func(uintptr)
	gtkSeekPending, gtkLoop                                   func(uintptr) int32
	gtkError                                                  func(uintptr, uintptr)

	runDispose    func(uintptr)
	findSource    func(uintptr, uintptr) uintptr
	destroySource func(uintptr)
	elementState  func(uintptr, *int32, *int32, uint64) int32

	sourceAdded  uintptr
	setState     func(uintptr, int32) int32
	children     func(uintptr) uintptr
	nextChild    func(uintptr, *gValue) int32
	freeChildren func(uintptr)
	valueObject  func(*gValue) uintptr
	unsetValue   func(*gValue)
	typeName     func(uintptr) uintptr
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
				symbols map[string]any
			}{
				{"libgstplay-1.0.so.0", map[string]any{
					"gst_play_new": &videoGST.newPlay, "gst_play_get_pipeline": &videoGST.pipeline,
					"gst_play_signal_adapter_new": &videoGST.newAdapter,
					"gst_play_play":               &videoGST.play, "gst_play_pause": &videoGST.pause, "gst_play_stop": &videoGST.stop,
					"gst_play_set_uri": &videoGST.uri, "gst_play_set_rate": &videoGST.rate,
					"gst_play_set_mute": &videoGST.mute, "gst_play_set_volume": &videoGST.volume, "gst_play_seek": &videoGST.seek,
					"gst_play_get_position": &videoGST.position, "gst_play_get_media_info": &videoGST.currentInfo,
					"gst_play_media_info_get_duration":                &videoGST.mediaDuration,
					"gst_play_media_info_get_number_of_audio_streams": &videoGST.audioStreams,
					"gst_play_media_info_get_number_of_video_streams": &videoGST.videoStreams,
					"gst_play_media_info_is_seekable":                 &videoGST.seekable,
				}},
				{"libgstreamer-1.0.so.0", map[string]any{
					"gst_element_factory_make": &videoGST.element, "gst_caps_from_string": &videoGST.caps,
					"gst_mini_object_unref": &videoGST.miniUnref,
					"gst_sample_get_caps":   &videoGST.sampleCaps, "gst_sample_get_buffer": &videoGST.sampleBuffer,
					"gst_caps_get_structure": &videoGST.capsStructure, "gst_structure_get_int": &videoGST.structureInt,
					"gst_buffer_extract_dup": &videoGST.extract, "gst_element_get_state": &videoGST.elementState,
					"gst_element_set_state": &videoGST.setState, "gst_bin_iterate_elements": &videoGST.children,
					"gst_iterator_next": &videoGST.nextChild, "gst_iterator_free": &videoGST.freeChildren,
				}},
				{"libgstapp-1.0.so.0", map[string]any{
					"gst_app_sink_set_caps": &videoGST.setCaps, "gst_app_sink_try_pull_sample": &videoGST.pullSample,
					"gst_app_sink_try_pull_preroll": &videoGST.pullPreroll,
				}},
				{"libgstvideo-1.0.so.0", map[string]any{"gst_buffer_get_video_meta": &videoGST.videoMeta}},
			}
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
					purego.RegisterFunc(fn, symbol)
				}
			}
			var streamType, paintableType func() uintptr
			for name, fn := range map[string]any{
				"gtk_media_stream_get_type": &streamType, "gdk_paintable_get_type": &paintableType,
				"gtk_media_stream_stream_prepared": &videoGST.gtkPrepared,
				"gtk_media_stream_update":          &videoGST.gtkUpdate, "gtk_media_stream_stream_ended": &videoGST.gtkEnded,
				"gtk_media_stream_is_seeking": &videoGST.gtkSeekPending, "gtk_media_stream_seek_success": &videoGST.gtkSeekDone,
				"gtk_media_stream_gerror": &videoGST.gtkError, "gtk_media_stream_get_loop": &videoGST.gtkLoop,
				"gdk_paintable_invalidate_contents": &videoGST.invalidateContents, "gdk_paintable_invalidate_size": &videoGST.invalidateSize,
			} {
				purego.RegisterLibFunc(fn, gtkLib, name)
			}
			purego.RegisterLibFunc(&videoGST.setObjectString, gobjectLib, "g_object_set")
			purego.RegisterLibFunc(&videoGST.setObjectPointer, gobjectLib, "g_object_set")
			purego.RegisterLibFunc(&videoGST.setObjectInt, gobjectLib, "g_object_set")
			purego.RegisterLibFunc(&videoGST.refSink, gobjectLib, "g_object_ref_sink")
			purego.RegisterLibFunc(&videoGST.runDispose, gobjectLib, "g_object_run_dispose")
			purego.RegisterLibFunc(&videoGST.findSource, glibLib, "g_main_context_find_source_by_user_data")
			purego.RegisterLibFunc(&videoGST.destroySource, glibLib, "g_source_destroy")
			purego.RegisterLibFunc(&videoGST.valueObject, gobjectLib, "g_value_get_object")
			purego.RegisterLibFunc(&videoGST.unsetValue, gobjectLib, "g_value_unset")
			purego.RegisterLibFunc(&videoGST.typeName, gobjectLib, "g_type_name_from_instance")
			purego.RegisterLibFunc(&videoGST.copyError, glibLib, "g_error_copy")
			purego.RegisterLibFunc(&videoGST.newError, glibLib, "g_error_new_literal")
			purego.RegisterLibFunc(&videoGST.takeBytes, glibLib, "g_bytes_new_take")
			purego.RegisterLibFunc(&videoGST.fileURI, gioLib, "g_file_get_uri")
			purego.RegisterLibFunc(&videoGST.ioErrorQuark, gioLib, "g_io_error_quark")

			videoGST.classInit = newCallback(videoClassInit)
			videoGST.paintableInit = newCallback(videoPaintableInit)
			videoGST.playStream = newCallback(videoStreamPlay)
			videoGST.pauseStream = newCallback(videoStreamPause)
			videoGST.seekStream = newCallback(videoStreamSeek)
			videoGST.audioStream = newCallback(videoStreamAudio)
			videoGST.snapshot = newCallback(videoSnapshot)
			videoGST.width = newCallback(videoWidth)
			videoGST.height = newCallback(videoHeight)
			videoGST.contentsChanged = newCallback(videoContentsChanged)
			videoGST.sizeChanged = newCallback(videoSizeChanged)
			videoGST.sampleReady = newCallback(videoSampleReady)
			videoGST.drawSample = newCallback(videoDrawSample)
			videoGST.progress = newCallback(videoTimeChanged)
			videoGST.mediaInfo = newCallback(videoMediaInfo)
			videoGST.state = newCallback(videoStateChanged)
			videoGST.seekDone = newCallback(videoSeekDone)
			videoGST.end = newCallback(videoStreamEnd)
			videoGST.buffer = newCallback(videoStreamBuffer)
			videoGST.mediaError = newCallback(videoStreamError)
			videoGST.sourceAdded = newCallback(videoSourceAdded)

			base := streamType()
			var layout gTypeQuery
			gTypeQueryFn(base, &layout)
			// GtkMediaStreamClass has six callbacks and eight reserved slots following GObjectClass.
			if layout.classSize != objectClassSize+14*8 {
				return false
			}
			videoGST.streamType = gTypeRegisterStaticSimple(base, cstr("NsgoMediaStream"), layout.classSize, videoGST.classInit, layout.instanceSize, 0, 0)
			if videoGST.streamType == 0 {
				return false
			}
			gTypeAddInterfaceStatic(videoGST.streamType, paintableType(), &gInterfaceInfo{init: videoGST.paintableInit})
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
	p.play = videoGST.newPlay(0)
	pipeline := videoGST.pipeline(p.play)
	defer gObjectUnref(pipeline)
	filter := videoGST.element(cstr("scaletempo"), nil)
	if filter == 0 {
		gObjectUnref(p.play)
		return nil
	}
	videoGST.refSink(filter)
	videoGST.setObjectPointer(pipeline, cstr("audio-filter"), filter, 0)
	gObjectUnref(filter)

	if p.sink = videoGST.element(cstr("gtk4paintablesink"), nil); p.sink != 0 {
		gObjectGet(p.sink, cstr("paintable"), unsafe.Pointer(&p.image), 0)
		if p.image == 0 {
			gObjectUnref(p.sink)
			p.sink = 0
		}
	}
	if p.sink == 0 {
		p.sink = videoGST.element(cstr("appsink"), nil)
		p.appSink = true
	}
	if p.sink == 0 {
		gObjectUnref(p.play)
		return nil
	}
	videoGST.refSink(p.sink)
	videoGST.setObjectPointer(pipeline, cstr("video-sink"), p.sink, 0)
	gSignalConnect(pipeline, "deep-element-added", videoGST.sourceAdded, 0)
	p.stream = gObjectNew(videoGST.streamType, nil, 0, 0)
	gstVideos[p.stream] = p
	// GtkMediaStream and the play signal adapter both use the GTK main context. Register before setting the URI or prerolling.
	p.adapter = videoGST.newAdapter(p.play)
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
	uri := videoGST.fileURI(file)
	if headers.Len() > 0 {
		nextGSTVideo++
		p.headerKey = nextGSTVideo
		videoHTTPRequests.Store(p.headerKey, videoHTTPRequest{uri: goString(uri), headers: headers})
		gSignalConnect(pipeline, "source-setup", videoHTTP.setup, p.headerKey)
	}
	if videoPipelineHook != nil {
		videoPipelineHook(pipeline)
	}
	videoGST.uri(p.play, (*byte)(cPointer(uri)))
	gFree(uri)
	// Also load metadata and the first frame for a video opened paused.
	videoGST.pause(p.play)
	return p
}

func (p *gstVideo) prepareAppSink() {
	caps := videoGST.caps(cstr("video/x-raw,format=RGBA"))
	videoGST.setCaps(p.sink, caps)
	videoGST.miniUnref(caps)
	videoGST.setObjectInt(p.sink, cstr("emit-signals"), 1, 0)
	videoGST.setObjectInt(p.sink, cstr("max-buffers"), 1, 0)
	videoGST.setObjectInt(p.sink, cstr("drop"), 1, 0)
	videoGST.setObjectInt(p.sink, cstr("enable-last-sample"), 0, 0)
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
	if goString(videoGST.typeName(element)) != "GstURISourceBin" || goString(videoGST.typeName(bin)) != "GstURIDecodeBin3" {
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
	children := videoGST.children(bin)
	defer videoGST.freeChildren(children)
	var child gValue
	defer videoGST.unsetValue(&child)
	for videoGST.nextChild(children, &child) == iteratorOK {
		decoder := videoGST.valueObject(&child)
		if goString(videoGST.typeName(decoder)) != "GstDecodebin3" {
			continue
		}
		if videoGST.elementState(decoder, &state, &pending, 0); state < paused && pending < paused {
			videoGST.setState(decoder, paused)
		}
		return
	}
}

func videoSnapshot(stream, snap uintptr, width, height float64) {
	if p := gstVideos[stream]; p != nil && p.image != 0 {
		gdkPaintableSnapshot(p.image, snap, width, height)
	}
}

func videoWidth(stream uintptr) int32 {
	if p := gstVideos[stream]; p != nil && p.image != 0 {
		return gdkPaintableGetIntrinsicWidth(p.image)
	}
	return 0
}

func videoHeight(stream uintptr) int32 {
	if p := gstVideos[stream]; p != nil && p.image != 0 {
		return gdkPaintableGetIntrinsicHeight(p.image)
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
	sample := videoGST.pullSample(p.sink, 0)
	if sample == 0 {
		sample = videoGST.pullPreroll(p.sink, 0)
	}
	if sample != 0 {
		p.setFrame(sample)
		videoGST.miniUnref(sample)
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
	caps, buf := videoGST.sampleCaps(sample), videoGST.sampleBuffer(sample)
	if caps == 0 || buf == 0 {
		return
	}
	s := videoGST.capsStructure(caps, 0)
	var width, height int32
	if videoGST.structureInt(s, cstr("width"), &width) == 0 || videoGST.structureInt(s, cstr("height"), &height) == 0 ||
		width <= 0 || height <= 0 {
		return
	}
	offset, stride := uintptr(0), uintptr(width)*4
	if meta := videoGST.videoMeta(buf); meta != 0 {
		plane := (*gstVideoPlane)(cPointer(meta))
		if int64(plane.stride[0]) < int64(width)*4 {
			return
		}
		offset, stride = plane.offset[0], uintptr(plane.stride[0])
	}
	size := stride*uintptr(height-1) + uintptr(width)*4
	var pixels, copied uintptr
	videoGST.extract(buf, offset, size, &pixels, &copied)
	if copied != size || pixels == 0 {
		gFree(pixels)
		return
	}
	bytes := videoGST.takeBytes(pixels, copied)
	const rgba = 5 // GDK_MEMORY_R8G8B8A8
	texture := gdkMemoryTextureNew(width, height, rgba, bytes, stride)
	gBytesUnref(bytes)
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
		videoGST.play(p.play)
		return 1
	}
	return 0
}

func videoStreamPause(stream uintptr) {
	if p := gstVideos[stream]; p != nil {
		videoGST.pause(p.play)
	}
}

func videoStreamSeek(stream uintptr, micros int64) {
	if p := gstVideos[stream]; p != nil {
		videoGST.seek(p.play, uint64(micros)*1000)
	}
}

func videoStreamAudio(stream uintptr, muted int32, volume float64) {
	if p := gstVideos[stream]; p != nil {
		videoGST.mute(p.play, muted)
		videoGST.volume(p.play, volume*volume*volume)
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
	audio := videoGST.audioStreams(info) > 0
	video := videoGST.videoStreams(info) > 0
	if audio || video {
		videoGST.gtkPrepared(stream, boolInt(audio), boolInt(video), seekable, int64(nanos/1000))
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
		videoGST.gtkError(stream, videoGST.copyError(err))
	}
}

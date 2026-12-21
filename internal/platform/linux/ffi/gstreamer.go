//go:build linux && !android

package ffi

import "unsafe"

// gstreamerSymbols holds the addresses of GStreamer's functions.
type gstreamerSymbols struct {
	GstAppSinkIsEos                         uintptr // gst_app_sink_is_eos
	GstAppSinkSetCaps                       uintptr // gst_app_sink_set_caps
	GstAppSinkTryPullPreroll                uintptr // gst_app_sink_try_pull_preroll
	GstAppSinkTryPullSample                 uintptr // gst_app_sink_try_pull_sample
	GstAppSrcEndOfStream                    uintptr // gst_app_src_end_of_stream
	GstAppSrcPushBuffer                     uintptr // gst_app_src_push_buffer
	GstBinAdd                               uintptr // gst_bin_add
	GstBinGetByName                         uintptr // gst_bin_get_by_name
	GstBinIterateElements                   uintptr // gst_bin_iterate_elements
	GstBinRecalculateLatency                uintptr // gst_bin_recalculate_latency
	GstBinRemove                            uintptr // gst_bin_remove
	GstBufferExtract                        uintptr // gst_buffer_extract
	GstBufferExtractDup                     uintptr // gst_buffer_extract_dup
	GstBufferFill                           uintptr // gst_buffer_fill
	GstBufferGetFlags                       uintptr // gst_buffer_get_flags
	GstBufferGetSize                        uintptr // gst_buffer_get_size
	GstBufferGetVideoMeta                   uintptr // gst_buffer_get_video_meta
	GstBufferNewAllocate                    uintptr // gst_buffer_new_allocate
	GstBusAddWatch                          uintptr // gst_bus_add_watch
	GstBusPopFiltered                       uintptr // gst_bus_pop_filtered
	GstCapsFromString                       uintptr // gst_caps_from_string
	GstCapsGetStructure                     uintptr // gst_caps_get_structure
	GstDeviceMonitorAddFilter               uintptr // gst_device_monitor_add_filter
	GstDeviceMonitorGetBus                  uintptr // gst_device_monitor_get_bus
	GstDeviceMonitorNew                     uintptr // gst_device_monitor_new
	GstDeviceMonitorStart                   uintptr // gst_device_monitor_start
	GstDeviceMonitorStop                    uintptr // gst_device_monitor_stop
	GstElementFactoryFind                   uintptr // gst_element_factory_find
	GstElementFactoryMake                   uintptr // gst_element_factory_make
	GstElementGetBus                        uintptr // gst_element_get_bus
	GstElementGetCurrentRunningTime         uintptr // gst_element_get_current_running_time
	GstElementGetRequestPad                 uintptr // gst_element_get_request_pad
	GstElementGetState                      uintptr // gst_element_get_state
	GstElementGetStaticPad                  uintptr // gst_element_get_static_pad
	GstElementMessageFull                   uintptr // gst_element_message_full
	GstElementQuery                         uintptr // gst_element_query
	GstElementQueryDuration                 uintptr // gst_element_query_duration
	GstElementQueryPosition                 uintptr // gst_element_query_position
	GstElementReleaseRequestPad             uintptr // gst_element_release_request_pad
	GstElementSeekSimple                    uintptr // gst_element_seek_simple
	GstElementSetState                      uintptr // gst_element_set_state
	GstElementSyncStateWithParent           uintptr // gst_element_sync_state_with_parent
	GstEventHasName                         uintptr // gst_event_has_name
	GstInitCheck                            uintptr // gst_init_check
	GstIteratorFree                         uintptr // gst_iterator_free
	GstIteratorNext                         uintptr // gst_iterator_next
	GstMessageParseError                    uintptr // gst_message_parse_error
	GstMiniObjectUnref                      uintptr // gst_mini_object_unref
	GstObjectUnref                          uintptr // gst_object_unref
	GstPadAddProbe                          uintptr // gst_pad_add_probe
	GstPadLink                              uintptr // gst_pad_link
	GstPadProbeInfoGetEvent                 uintptr // gst_pad_probe_info_get_event
	GstPadSetOffset                         uintptr // gst_pad_set_offset
	GstPadUnlink                            uintptr // gst_pad_unlink
	GstParseBinFromDescription              uintptr // gst_parse_bin_from_description
	GstParseLaunch                          uintptr // gst_parse_launch
	GstPlayGetMediaInfo                     uintptr // gst_play_get_media_info
	GstPlayGetPipeline                      uintptr // gst_play_get_pipeline
	GstPlayGetPosition                      uintptr // gst_play_get_position
	GstPlayMediaInfoGetDuration             uintptr // gst_play_media_info_get_duration
	GstPlayMediaInfoGetNumberOfAudioStreams uintptr // gst_play_media_info_get_number_of_audio_streams
	GstPlayMediaInfoGetNumberOfVideoStreams uintptr // gst_play_media_info_get_number_of_video_streams
	GstPlayMediaInfoIsSeekable              uintptr // gst_play_media_info_is_seekable
	GstPlayNew                              uintptr // gst_play_new
	GstPlayPause                            uintptr // gst_play_pause
	GstPlayPlay                             uintptr // gst_play_play
	GstPlaySeek                             uintptr // gst_play_seek
	GstPlaySetMute                          uintptr // gst_play_set_mute
	GstPlaySetRate                          uintptr // gst_play_set_rate
	GstPlaySetUri                           uintptr // gst_play_set_uri
	GstPlaySetVolume                        uintptr // gst_play_set_volume
	GstPlaySignalAdapterNew                 uintptr // gst_play_signal_adapter_new
	GstPlayStop                             uintptr // gst_play_stop
	GstQueryNewLatency                      uintptr // gst_query_new_latency
	GstQueryNewSeeking                      uintptr // gst_query_new_seeking
	GstQueryParseLatency                    uintptr // gst_query_parse_latency
	GstQueryParseSeeking                    uintptr // gst_query_parse_seeking
	GstResourceErrorQuark                   uintptr // gst_resource_error_quark
	GstSampleGetBuffer                      uintptr // gst_sample_get_buffer
	GstSampleGetCaps                        uintptr // gst_sample_get_caps
	GstStructureFree                        uintptr // gst_structure_free
	GstStructureGetInt                      uintptr // gst_structure_get_int
	GstStructureNewEmpty                    uintptr // gst_structure_new_empty
	GstStructureSet                         uintptr // gst_structure_set
	GstUriHandlerGetUri                     uintptr // gst_uri_handler_get_uri
	GstVersion                              uintptr // gst_version
	GstStructureGetString                   uintptr // gst_structure_get_string
	GstPipelineNew                          uintptr // gst_pipeline_new
	GstElementLink                          uintptr // gst_element_link
}

// gstreamerCalls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type gstreamerCalls interface {
	//c0:fn Sym.GstAppSinkIsEos
	GstAppSinkIsEos(a0 uintptr) int32
	//c0:fn Sym.GstAppSinkSetCaps
	GstAppSinkSetCaps(a0 uintptr, a1 uintptr)
	//c0:fn Sym.GstAppSinkTryPullPreroll
	GstAppSinkTryPullPreroll(a0 uintptr, a1 uint64) uintptr
	//c0:fn Sym.GstAppSinkTryPullSample
	GstAppSinkTryPullSample(a0 uintptr, a1 uint64) uintptr
	//c0:fn Sym.GstAppSrcEndOfStream
	GstAppSrcEndOfStream(a0 uintptr) int32
	//c0:fn Sym.GstAppSrcPushBuffer
	GstAppSrcPushBuffer(a0 uintptr, a1 uintptr) int32
	//c0:fn Sym.GstBinAdd
	GstBinAdd(a0 uintptr, a1 uintptr) int32
	//c0:fn Sym.GstBinGetByName
	GstBinGetByName(a0 uintptr, a1 *byte) uintptr
	//c0:fn Sym.GstBinIterateElements
	GstBinIterateElements(a0 uintptr) uintptr
	//c0:fn Sym.GstBinRecalculateLatency
	GstBinRecalculateLatency(a0 uintptr) int32
	//c0:fn Sym.GstBinRemove
	GstBinRemove(a0 uintptr, a1 uintptr) int32
	//c0:fn Sym.GstBufferExtract
	GstBufferExtract(a0 uintptr, a1 uintptr, a2 unsafe.Pointer, a3 uintptr) uintptr
	//c0:fn Sym.GstBufferExtractDup
	GstBufferExtractDup(a0 uintptr, a1 uintptr, a2 uintptr, a3 *uintptr, a4 *uintptr)
	//c0:fn Sym.GstBufferFill
	GstBufferFill(a0 uintptr, a1 uintptr, a2 unsafe.Pointer, a3 uintptr) uintptr
	//c0:fn Sym.GstBufferGetFlags
	GstBufferGetFlags(a0 uintptr) uint32
	//c0:fn Sym.GstBufferGetSize
	GstBufferGetSize(a0 uintptr) uintptr
	//c0:fn Sym.GstBufferGetVideoMeta
	GstBufferGetVideoMeta(a0 uintptr) uintptr
	//c0:fn Sym.GstBufferNewAllocate
	GstBufferNewAllocate(a0 uintptr, a1 uintptr, a2 uintptr) uintptr
	//c0:fn Sym.GstBusAddWatch
	GstBusAddWatch(a0 uintptr, a1 uintptr, a2 uintptr) uint32
	//c0:fn Sym.GstBusPopFiltered
	GstBusPopFiltered(a0 uintptr, a1 uint32) uintptr
	//c0:fn Sym.GstCapsFromString
	GstCapsFromString(a0 *byte) uintptr
	//c0:fn Sym.GstCapsGetStructure
	GstCapsGetStructure(a0 uintptr, a1 uint32) uintptr
	//c0:fn Sym.GstDeviceMonitorAddFilter
	GstDeviceMonitorAddFilter(a0 uintptr, a1 *byte, a2 uintptr) uint32
	//c0:fn Sym.GstDeviceMonitorGetBus
	GstDeviceMonitorGetBus(a0 uintptr) uintptr
	//c0:fn Sym.GstDeviceMonitorNew
	GstDeviceMonitorNew() uintptr
	//c0:fn Sym.GstDeviceMonitorStart
	GstDeviceMonitorStart(a0 uintptr) int32
	//c0:fn Sym.GstDeviceMonitorStop
	GstDeviceMonitorStop(a0 uintptr)
	//c0:fn Sym.GstElementFactoryFind
	GstElementFactoryFind(name *byte) uintptr
	//c0:fn Sym.GstElementFactoryMake
	GstElementFactoryMake(a0 *byte, a1 *byte) uintptr
	//c0:fn Sym.GstElementGetBus
	GstElementGetBus(a0 uintptr) uintptr
	//c0:fn Sym.GstElementGetCurrentRunningTime
	GstElementGetCurrentRunningTime(a0 uintptr) uint64
	//c0:fn Sym.GstElementGetRequestPad
	GstElementGetRequestPad(a0 uintptr, a1 *byte) uintptr
	//c0:fn Sym.GstElementGetState
	GstElementGetState(a0 uintptr, a1 *int32, a2 *int32, a3 uint64) int32
	//c0:fn Sym.GstElementGetStaticPad
	GstElementGetStaticPad(a0 uintptr, a1 *byte) uintptr
	//c0:fn Sym.GstElementMessageFull
	GstElementMessageFull(a0 uintptr, a1 uint32, a2 uint32, a3 int32, a4 uintptr, a5 uintptr, a6 *byte, a7 *byte, a8 int32)
	//c0:fn Sym.GstElementQuery
	GstElementQuery(a0 uintptr, a1 uintptr) int32
	//c0:fn Sym.GstElementQueryDuration
	GstElementQueryDuration(a0 uintptr, a1 int32, a2 *int64) int32
	//c0:fn Sym.GstElementQueryPosition
	GstElementQueryPosition(a0 uintptr, a1 int32, a2 *int64) int32
	//c0:fn Sym.GstElementReleaseRequestPad
	GstElementReleaseRequestPad(a0 uintptr, a1 uintptr)
	//c0:fn Sym.GstElementSeekSimple
	GstElementSeekSimple(a0 uintptr, a1 int32, a2 int32, a3 int64) int32
	//c0:fn Sym.GstElementSetState
	GstElementSetState(a0 uintptr, a1 int32) int32
	//c0:fn Sym.GstElementSyncStateWithParent
	GstElementSyncStateWithParent(a0 uintptr) int32
	//c0:fn Sym.GstEventHasName
	GstEventHasName(a0 uintptr, a1 *byte) int32
	//c0:fn Sym.GstInitCheck
	GstInitCheck(argc uintptr, argv uintptr, gerr *uintptr) int32
	//c0:fn Sym.GstIteratorFree
	GstIteratorFree(a0 uintptr)
	//c0:fn Sym.GstIteratorNext
	GstIteratorNext(a0 uintptr, a1 unsafe.Pointer) int32
	//c0:fn Sym.GstMessageParseError
	GstMessageParseError(a0 uintptr, a1 *uintptr, a2 uintptr)
	//c0:fn Sym.GstMiniObjectUnref
	GstMiniObjectUnref(a0 uintptr)
	//c0:fn Sym.GstObjectUnref
	GstObjectUnref(object uintptr)
	//c0:fn Sym.GstPadAddProbe
	GstPadAddProbe(a0 uintptr, a1 uint32, a2 uintptr, a3 uintptr, a4 uintptr) uint64
	//c0:fn Sym.GstPadLink
	GstPadLink(a0 uintptr, a1 uintptr) int32
	//c0:fn Sym.GstPadProbeInfoGetEvent
	GstPadProbeInfoGetEvent(a0 uintptr) uintptr
	//c0:fn Sym.GstPadSetOffset
	GstPadSetOffset(a0 uintptr, a1 int64)
	//c0:fn Sym.GstPadUnlink
	GstPadUnlink(a0 uintptr, a1 uintptr) int32
	//c0:fn Sym.GstParseBinFromDescription
	GstParseBinFromDescription(a0 *byte, a1 int32, a2 *uintptr) uintptr
	//c0:fn Sym.GstParseLaunch
	GstParseLaunch(a0 *byte, a1 *uintptr) uintptr
	//c0:fn Sym.GstPlayGetMediaInfo
	GstPlayGetMediaInfo(a0 uintptr) uintptr
	//c0:fn Sym.GstPlayGetPipeline
	GstPlayGetPipeline(a0 uintptr) uintptr
	//c0:fn Sym.GstPlayGetPosition
	GstPlayGetPosition(a0 uintptr) uint64
	//c0:fn Sym.GstPlayMediaInfoGetDuration
	GstPlayMediaInfoGetDuration(a0 uintptr) uint64
	//c0:fn Sym.GstPlayMediaInfoGetNumberOfAudioStreams
	GstPlayMediaInfoGetNumberOfAudioStreams(a0 uintptr) uint32
	//c0:fn Sym.GstPlayMediaInfoGetNumberOfVideoStreams
	GstPlayMediaInfoGetNumberOfVideoStreams(a0 uintptr) uint32
	//c0:fn Sym.GstPlayMediaInfoIsSeekable
	GstPlayMediaInfoIsSeekable(a0 uintptr) int32
	//c0:fn Sym.GstPlayNew
	GstPlayNew(a0 uintptr) uintptr
	//c0:fn Sym.GstPlayPause
	GstPlayPause(a0 uintptr)
	//c0:fn Sym.GstPlayPlay
	GstPlayPlay(a0 uintptr)
	//c0:fn Sym.GstPlaySeek
	GstPlaySeek(a0 uintptr, a1 uint64)
	//c0:fn Sym.GstPlaySetMute
	GstPlaySetMute(a0 uintptr, a1 int32)
	//c0:fn Sym.GstPlaySetRate
	GstPlaySetRate(a0 uintptr, a1 float64)
	//c0:fn Sym.GstPlaySetUri
	GstPlaySetUri(a0 uintptr, a1 *byte)
	//c0:fn Sym.GstPlaySetVolume
	GstPlaySetVolume(a0 uintptr, a1 float64)
	//c0:fn Sym.GstPlaySignalAdapterNew
	GstPlaySignalAdapterNew(a0 uintptr) uintptr
	//c0:fn Sym.GstPlayStop
	GstPlayStop(a0 uintptr)
	//c0:fn Sym.GstQueryNewLatency
	GstQueryNewLatency() uintptr
	//c0:fn Sym.GstQueryNewSeeking
	GstQueryNewSeeking(a0 int32) uintptr
	//c0:fn Sym.GstQueryParseLatency
	GstQueryParseLatency(a0 uintptr, a1 *int32, a2 *uint64, a3 *uint64)
	//c0:fn Sym.GstQueryParseSeeking
	GstQueryParseSeeking(a0 uintptr, a1 *int32, a2 *int32, a3 *int64, a4 *int64)
	//c0:fn Sym.GstResourceErrorQuark
	GstResourceErrorQuark() uint32
	//c0:fn Sym.GstSampleGetBuffer
	GstSampleGetBuffer(a0 uintptr) uintptr
	//c0:fn Sym.GstSampleGetCaps
	GstSampleGetCaps(a0 uintptr) uintptr
	//c0:fn Sym.GstStructureFree
	GstStructureFree(a0 uintptr)
	//c0:fn Sym.GstStructureGetInt
	GstStructureGetInt(a0 uintptr, a1 *byte, a2 *int32) int32
	//c0:fn Sym.GstStructureNewEmpty
	GstStructureNewEmpty(a0 *byte) uintptr
	//c0:fn Sym.GstStructureSet
	GstStructureSet(a0 uintptr, a1 *byte, a2 uintptr, a3 *byte, a4 uintptr)
	//c0:fn Sym.GstUriHandlerGetUri
	GstUriHandlerGetUri(a0 uintptr) uintptr
	//c0:fn Sym.GstVersion
	GstVersion(a0 *uint32, a1 *uint32, a2 *uint32, a3 *uint32)
	//c0:fn Sym.GstStructureGetString
	GstStructureGetString(s uintptr, field *byte) *byte
	//c0:fn Sym.GstPipelineNew
	GstPipelineNew(a0 *byte) uintptr
	//c0:fn Sym.GstElementLink
	GstElementLink(a0 uintptr, a1 uintptr) int32
}

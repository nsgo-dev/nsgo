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
	GstAppSinkIsEos(appsink uintptr) int32
	//c0:fn Sym.GstAppSinkSetCaps
	GstAppSinkSetCaps(appsink uintptr, caps uintptr)
	//c0:fn Sym.GstAppSinkTryPullPreroll
	GstAppSinkTryPullPreroll(appsink uintptr, timeout uint64) uintptr
	//c0:fn Sym.GstAppSinkTryPullSample
	GstAppSinkTryPullSample(appsink uintptr, timeout uint64) uintptr
	//c0:fn Sym.GstAppSrcEndOfStream
	GstAppSrcEndOfStream(appsrc uintptr) int32
	//c0:fn Sym.GstAppSrcPushBuffer
	GstAppSrcPushBuffer(appsrc uintptr, buffer uintptr) int32
	//c0:fn Sym.GstBinAdd
	GstBinAdd(bin uintptr, element uintptr) int32
	//c0:fn Sym.GstBinGetByName
	GstBinGetByName(bin uintptr, name *byte) uintptr
	//c0:fn Sym.GstBinIterateElements
	GstBinIterateElements(bin uintptr) uintptr
	//c0:fn Sym.GstBinRecalculateLatency
	GstBinRecalculateLatency(bin uintptr) int32
	//c0:fn Sym.GstBinRemove
	GstBinRemove(bin uintptr, element uintptr) int32
	//c0:fn Sym.GstBufferExtract
	GstBufferExtract(buffer uintptr, offset uintptr, dest unsafe.Pointer, size uintptr) uintptr
	//c0:fn Sym.GstBufferExtractDup
	GstBufferExtractDup(buffer uintptr, offset uintptr, size uintptr, dest *uintptr, destSize *uintptr)
	//c0:fn Sym.GstBufferFill
	GstBufferFill(buffer uintptr, offset uintptr, src unsafe.Pointer, size uintptr) uintptr
	//c0:fn Sym.GstBufferGetFlags
	GstBufferGetFlags(buffer uintptr) uint32
	//c0:fn Sym.GstBufferGetSize
	GstBufferGetSize(buffer uintptr) uintptr
	//c0:fn Sym.GstBufferGetVideoMeta
	GstBufferGetVideoMeta(buffer uintptr) uintptr
	//c0:fn Sym.GstBufferNewAllocate
	GstBufferNewAllocate(allocator uintptr, size uintptr, params uintptr) uintptr
	//c0:fn Sym.GstBusAddWatch
	GstBusAddWatch(bus uintptr, fn uintptr, userData uintptr) uint32
	//c0:fn Sym.GstBusPopFiltered
	GstBusPopFiltered(bus uintptr, types uint32) uintptr
	//c0:fn Sym.GstCapsFromString
	GstCapsFromString(stringArg *byte) uintptr
	//c0:fn Sym.GstCapsGetStructure
	GstCapsGetStructure(caps uintptr, index uint32) uintptr
	//c0:fn Sym.GstDeviceMonitorAddFilter
	GstDeviceMonitorAddFilter(monitor uintptr, classes *byte, caps uintptr) uint32
	//c0:fn Sym.GstDeviceMonitorGetBus
	GstDeviceMonitorGetBus(monitor uintptr) uintptr
	//c0:fn Sym.GstDeviceMonitorNew
	GstDeviceMonitorNew() uintptr
	//c0:fn Sym.GstDeviceMonitorStart
	GstDeviceMonitorStart(monitor uintptr) int32
	//c0:fn Sym.GstDeviceMonitorStop
	GstDeviceMonitorStop(monitor uintptr)
	//c0:fn Sym.GstElementFactoryFind
	GstElementFactoryFind(name *byte) uintptr
	//c0:fn Sym.GstElementFactoryMake
	GstElementFactoryMake(factoryname *byte, name *byte) uintptr
	//c0:fn Sym.GstElementGetBus
	GstElementGetBus(element uintptr) uintptr
	//c0:fn Sym.GstElementGetCurrentRunningTime
	GstElementGetCurrentRunningTime(element uintptr) uint64
	//c0:fn Sym.GstElementGetRequestPad
	GstElementGetRequestPad(element uintptr, name *byte) uintptr
	//c0:fn Sym.GstElementGetState
	GstElementGetState(element uintptr, state *int32, pending *int32, timeout uint64) int32
	//c0:fn Sym.GstElementGetStaticPad
	GstElementGetStaticPad(element uintptr, name *byte) uintptr
	//c0:fn Sym.GstElementMessageFull
	GstElementMessageFull(element uintptr, typ uint32, domain uint32, code int32, text uintptr, debug uintptr, file *byte, function *byte, line int32)
	//c0:fn Sym.GstElementQuery
	GstElementQuery(element uintptr, query uintptr) int32
	//c0:fn Sym.GstElementQueryDuration
	GstElementQueryDuration(element uintptr, format int32, duration *int64) int32
	//c0:fn Sym.GstElementQueryPosition
	GstElementQueryPosition(element uintptr, format int32, cur *int64) int32
	//c0:fn Sym.GstElementReleaseRequestPad
	GstElementReleaseRequestPad(element uintptr, pad uintptr)
	//c0:fn Sym.GstElementSeekSimple
	GstElementSeekSimple(element uintptr, format int32, seekFlags int32, seekPos int64) int32
	//c0:fn Sym.GstElementSetState
	GstElementSetState(element uintptr, state int32) int32
	//c0:fn Sym.GstElementSyncStateWithParent
	GstElementSyncStateWithParent(element uintptr) int32
	//c0:fn Sym.GstEventHasName
	GstEventHasName(event uintptr, name *byte) int32
	//c0:fn Sym.GstInitCheck
	GstInitCheck(argc uintptr, argv uintptr, errorArg *uintptr) int32
	//c0:fn Sym.GstIteratorFree
	GstIteratorFree(it uintptr)
	//c0:fn Sym.GstIteratorNext
	GstIteratorNext(it uintptr, elem unsafe.Pointer) int32
	//c0:fn Sym.GstMessageParseError
	GstMessageParseError(message uintptr, gerror *uintptr, debug uintptr)
	//c0:fn Sym.GstMiniObjectUnref
	GstMiniObjectUnref(miniObject uintptr)
	//c0:fn Sym.GstObjectUnref
	GstObjectUnref(object uintptr)
	//c0:fn Sym.GstPadAddProbe
	GstPadAddProbe(pad uintptr, mask uint32, callback uintptr, userData uintptr, destroyData uintptr) uint64
	//c0:fn Sym.GstPadLink
	GstPadLink(srcpad uintptr, sinkpad uintptr) int32
	//c0:fn Sym.GstPadProbeInfoGetEvent
	GstPadProbeInfoGetEvent(info uintptr) uintptr
	//c0:fn Sym.GstPadSetOffset
	GstPadSetOffset(pad uintptr, offset int64)
	//c0:fn Sym.GstPadUnlink
	GstPadUnlink(srcpad uintptr, sinkpad uintptr) int32
	//c0:fn Sym.GstParseBinFromDescription
	GstParseBinFromDescription(binDescription *byte, ghostUnlinkedPads int32, err *uintptr) uintptr
	//c0:fn Sym.GstParseLaunch
	GstParseLaunch(pipelineDescription *byte, errorArg *uintptr) uintptr
	//c0:fn Sym.GstPlayGetMediaInfo
	GstPlayGetMediaInfo(play uintptr) uintptr
	//c0:fn Sym.GstPlayGetPipeline
	GstPlayGetPipeline(play uintptr) uintptr
	//c0:fn Sym.GstPlayGetPosition
	GstPlayGetPosition(play uintptr) uint64
	//c0:fn Sym.GstPlayMediaInfoGetDuration
	GstPlayMediaInfoGetDuration(info uintptr) uint64
	//c0:fn Sym.GstPlayMediaInfoGetNumberOfAudioStreams
	GstPlayMediaInfoGetNumberOfAudioStreams(info uintptr) uint32
	//c0:fn Sym.GstPlayMediaInfoGetNumberOfVideoStreams
	GstPlayMediaInfoGetNumberOfVideoStreams(info uintptr) uint32
	//c0:fn Sym.GstPlayMediaInfoIsSeekable
	GstPlayMediaInfoIsSeekable(info uintptr) int32
	//c0:fn Sym.GstPlayNew
	GstPlayNew(videoRenderer uintptr) uintptr
	//c0:fn Sym.GstPlayPause
	GstPlayPause(play uintptr)
	//c0:fn Sym.GstPlayPlay
	GstPlayPlay(play uintptr)
	//c0:fn Sym.GstPlaySeek
	GstPlaySeek(play uintptr, position uint64)
	//c0:fn Sym.GstPlaySetMute
	GstPlaySetMute(play uintptr, val int32)
	//c0:fn Sym.GstPlaySetRate
	GstPlaySetRate(play uintptr, rate float64)
	//c0:fn Sym.GstPlaySetUri
	GstPlaySetUri(play uintptr, uri *byte)
	//c0:fn Sym.GstPlaySetVolume
	GstPlaySetVolume(play uintptr, val float64)
	//c0:fn Sym.GstPlaySignalAdapterNew
	GstPlaySignalAdapterNew(play uintptr) uintptr
	//c0:fn Sym.GstPlayStop
	GstPlayStop(play uintptr)
	//c0:fn Sym.GstQueryNewLatency
	GstQueryNewLatency() uintptr
	//c0:fn Sym.GstQueryNewSeeking
	GstQueryNewSeeking(format int32) uintptr
	//c0:fn Sym.GstQueryParseLatency
	GstQueryParseLatency(query uintptr, live *int32, minLatency *uint64, maxLatency *uint64)
	//c0:fn Sym.GstQueryParseSeeking
	GstQueryParseSeeking(query uintptr, format *int32, seekable *int32, segmentStart *int64, segmentEnd *int64)
	//c0:fn Sym.GstResourceErrorQuark
	GstResourceErrorQuark() uint32
	//c0:fn Sym.GstSampleGetBuffer
	GstSampleGetBuffer(sample uintptr) uintptr
	//c0:fn Sym.GstSampleGetCaps
	GstSampleGetCaps(sample uintptr) uintptr
	//c0:fn Sym.GstStructureFree
	GstStructureFree(structure uintptr)
	//c0:fn Sym.GstStructureGetInt
	GstStructureGetInt(structure uintptr, fieldname *byte, value *int32) int32
	//c0:fn Sym.GstStructureNewEmpty
	GstStructureNewEmpty(name *byte) uintptr
	//c0:fn Sym.GstStructureSet
	GstStructureSet(structure uintptr, fieldname *byte, typ uintptr, value *byte, end uintptr)
	//c0:fn Sym.GstUriHandlerGetUri
	GstUriHandlerGetUri(handler uintptr) uintptr
	//c0:fn Sym.GstVersion
	GstVersion(major *uint32, minor *uint32, micro *uint32, nano *uint32)
	//c0:fn Sym.GstStructureGetString
	GstStructureGetString(structure uintptr, fieldname *byte) *byte
	//c0:fn Sym.GstPipelineNew
	GstPipelineNew(name *byte) uintptr
	//c0:fn Sym.GstElementLink
	GstElementLink(src uintptr, dest uintptr) int32
}

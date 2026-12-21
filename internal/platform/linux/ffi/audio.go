//go:build linux && !android

package ffi

import "unsafe"

// audioSymbols holds the addresses of PulseAudio and ALSA's functions.
type audioSymbols struct {
	PaContextConnect              uintptr // pa_context_connect
	PaContextDisconnect           uintptr // pa_context_disconnect
	PaContextGetServerInfo        uintptr // pa_context_get_server_info
	PaContextGetSinkInfoList      uintptr // pa_context_get_sink_info_list
	PaContextGetState             uintptr // pa_context_get_state
	PaContextNew                  uintptr // pa_context_new
	PaContextSetStateCallback     uintptr // pa_context_set_state_callback
	PaContextUnref                uintptr // pa_context_unref
	PaOperationGetState           uintptr // pa_operation_get_state
	PaOperationUnref              uintptr // pa_operation_unref
	PaStreamConnectPlayback       uintptr // pa_stream_connect_playback
	PaStreamCork                  uintptr // pa_stream_cork
	PaStreamDisconnect            uintptr // pa_stream_disconnect
	PaStreamFlush                 uintptr // pa_stream_flush
	PaStreamGetLatency            uintptr // pa_stream_get_latency
	PaStreamGetState              uintptr // pa_stream_get_state
	PaStreamNew                   uintptr // pa_stream_new
	PaStreamSetStateCallback      uintptr // pa_stream_set_state_callback
	PaStreamSetWriteCallback      uintptr // pa_stream_set_write_callback
	PaStreamUnref                 uintptr // pa_stream_unref
	PaStreamWritableSize          uintptr // pa_stream_writable_size
	PaStreamWrite                 uintptr // pa_stream_write
	PaThreadedMainloopFree        uintptr // pa_threaded_mainloop_free
	PaThreadedMainloopGetApi      uintptr // pa_threaded_mainloop_get_api
	PaThreadedMainloopLock        uintptr // pa_threaded_mainloop_lock
	PaThreadedMainloopNew         uintptr // pa_threaded_mainloop_new
	PaThreadedMainloopSignal      uintptr // pa_threaded_mainloop_signal
	PaThreadedMainloopStart       uintptr // pa_threaded_mainloop_start
	PaThreadedMainloopStop        uintptr // pa_threaded_mainloop_stop
	PaThreadedMainloopUnlock      uintptr // pa_threaded_mainloop_unlock
	PaThreadedMainloopWait        uintptr // pa_threaded_mainloop_wait
	SndPcmAvail                   uintptr // snd_pcm_avail
	SndPcmAvailDelay              uintptr // snd_pcm_avail_delay
	SndPcmClose                   uintptr // snd_pcm_close
	SndPcmDelay                   uintptr // snd_pcm_delay
	SndPcmDrop                    uintptr // snd_pcm_drop
	SndPcmGetParams               uintptr // snd_pcm_get_params
	SndPcmOpen                    uintptr // snd_pcm_open
	SndPcmPause                   uintptr // snd_pcm_pause
	SndPcmPrepare                 uintptr // snd_pcm_prepare
	SndPcmResume                  uintptr // snd_pcm_resume
	SndPcmSetParams               uintptr // snd_pcm_set_params
	SndPcmState                   uintptr // snd_pcm_state
	SndPcmWait                    uintptr // snd_pcm_wait
	SndPcmWritei                  uintptr // snd_pcm_writei
	SndStrerror                   uintptr // snd_strerror
	PaContextSubscribe            uintptr // pa_context_subscribe
	PaContextSetSubscribeCallback uintptr // pa_context_set_subscribe_callback
	PaContextGetSourceInfoList    uintptr // pa_context_get_source_info_list
	PaStreamSetReadCallback       uintptr // pa_stream_set_read_callback
	PaStreamConnectRecord         uintptr // pa_stream_connect_record
	PaStreamPeek                  uintptr // pa_stream_peek
	PaStreamDrop                  uintptr // pa_stream_drop
	PaContextErrno                uintptr // pa_context_errno
	SndPcmReadi                   uintptr // snd_pcm_readi
	SndPcmRecover                 uintptr // snd_pcm_recover
}

// audioCalls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type audioCalls interface {
	//c0:fn Sym.PaContextConnect
	PaContextConnect(c uintptr, server *byte, flags uint32, api uintptr) int32
	//c0:fn Sym.PaContextDisconnect
	PaContextDisconnect(c uintptr)
	//c0:fn Sym.PaContextGetServerInfo
	PaContextGetServerInfo(c uintptr, cb uintptr, userdata uintptr) uintptr
	//c0:fn Sym.PaContextGetSinkInfoList
	PaContextGetSinkInfoList(c uintptr, cb uintptr, userdata uintptr) uintptr
	//c0:fn Sym.PaContextGetState
	PaContextGetState(c uintptr) int32
	//c0:fn Sym.PaContextNew
	PaContextNew(api uintptr, name *byte) uintptr
	//c0:fn Sym.PaContextSetStateCallback
	PaContextSetStateCallback(c uintptr, cb uintptr, userdata uintptr)
	//c0:fn Sym.PaContextUnref
	PaContextUnref(c uintptr)
	//c0:fn Sym.PaOperationGetState
	PaOperationGetState(op uintptr) int32
	//c0:fn Sym.PaOperationUnref
	PaOperationUnref(op uintptr)
	//c0:fn Sym.PaStreamConnectPlayback
	PaStreamConnectPlayback(s uintptr, dev *byte, attr unsafe.Pointer, flags uint32, volume uintptr, syncStream uintptr) int32
	//c0:fn Sym.PaStreamCork
	PaStreamCork(s uintptr, b int32, cb uintptr, userdata uintptr) uintptr
	//c0:fn Sym.PaStreamDisconnect
	PaStreamDisconnect(s uintptr) int32
	//c0:fn Sym.PaStreamFlush
	PaStreamFlush(s uintptr, cb uintptr, userdata uintptr) uintptr
	//c0:fn Sym.PaStreamGetLatency
	PaStreamGetLatency(s uintptr, rUsec *uint64, negative *int32) int32
	//c0:fn Sym.PaStreamGetState
	PaStreamGetState(s uintptr) int32
	//c0:fn Sym.PaStreamNew
	PaStreamNew(c uintptr, name *byte, ss unsafe.Pointer, channelMap uintptr) uintptr
	//c0:fn Sym.PaStreamSetStateCallback
	PaStreamSetStateCallback(s uintptr, cb uintptr, userdata uintptr)
	//c0:fn Sym.PaStreamSetWriteCallback
	PaStreamSetWriteCallback(s uintptr, cb uintptr, userdata uintptr)
	//c0:fn Sym.PaStreamUnref
	PaStreamUnref(s uintptr)
	//c0:fn Sym.PaStreamWritableSize
	PaStreamWritableSize(s uintptr) uintptr
	//c0:fn Sym.PaStreamWrite
	PaStreamWrite(s uintptr, data unsafe.Pointer, nbytes uintptr, freeCB uintptr, offset int64, seek int32) int32
	//c0:fn Sym.PaThreadedMainloopFree
	PaThreadedMainloopFree(m uintptr)
	//c0:fn Sym.PaThreadedMainloopGetApi
	PaThreadedMainloopGetApi(m uintptr) uintptr
	//c0:fn Sym.PaThreadedMainloopLock
	PaThreadedMainloopLock(m uintptr)
	//c0:fn Sym.PaThreadedMainloopNew
	PaThreadedMainloopNew() uintptr
	//c0:fn Sym.PaThreadedMainloopSignal
	PaThreadedMainloopSignal(m uintptr, waitForAccept int32)
	//c0:fn Sym.PaThreadedMainloopStart
	PaThreadedMainloopStart(m uintptr) int32
	//c0:fn Sym.PaThreadedMainloopStop
	PaThreadedMainloopStop(m uintptr)
	//c0:fn Sym.PaThreadedMainloopUnlock
	PaThreadedMainloopUnlock(m uintptr)
	//c0:fn Sym.PaThreadedMainloopWait
	PaThreadedMainloopWait(m uintptr)
	//c0:fn Sym.PaContextSubscribe
	PaContextSubscribe(c uintptr, mask uint32, cb uintptr, userdata uintptr) uintptr
	//c0:fn Sym.PaContextSetSubscribeCallback
	PaContextSetSubscribeCallback(c uintptr, cb uintptr, userdata uintptr)
	//c0:fn Sym.PaContextGetSourceInfoList
	PaContextGetSourceInfoList(c uintptr, cb uintptr, userdata uintptr) uintptr
	//c0:fn Sym.PaStreamSetReadCallback
	PaStreamSetReadCallback(s uintptr, cb uintptr, userdata uintptr)
	//c0:fn Sym.PaStreamConnectRecord
	PaStreamConnectRecord(s uintptr, dev *byte, attr unsafe.Pointer, flags uint32) int32
	//c0:fn Sym.PaStreamPeek
	PaStreamPeek(s uintptr, data *unsafe.Pointer, nbytes *uintptr) int32
	//c0:fn Sym.PaStreamDrop
	PaStreamDrop(s uintptr) int32
	//c0:fn Sym.PaContextErrno
	PaContextErrno(c uintptr) int32
}

// alsaLeaves are leaves: NSGo sets no asynchronous handler on ALSA's devices.
//
//c0:c noreenter
type alsaLeaves interface {
	//c0:fn Sym.SndPcmAvail
	SndPcmAvail(pcm uintptr) int
	//c0:fn Sym.SndPcmAvailDelay
	SndPcmAvailDelay(pcm uintptr, avail *int, delay *int) int32
	//c0:fn Sym.SndPcmClose
	SndPcmClose(pcm uintptr) int32
	//c0:fn Sym.SndPcmDelay
	SndPcmDelay(pcm uintptr, delay *int) int32
	//c0:fn Sym.SndPcmDrop
	SndPcmDrop(pcm uintptr) int32
	//c0:fn Sym.SndPcmGetParams
	SndPcmGetParams(pcm uintptr, bufferSize *uint, periodSize *uint) int32
	//c0:fn Sym.SndPcmOpen
	SndPcmOpen(pcm *uintptr, name *byte, stream int32, mode int32) int32
	//c0:fn Sym.SndPcmPause
	SndPcmPause(pcm uintptr, enable int32) int32
	//c0:fn Sym.SndPcmPrepare
	SndPcmPrepare(pcm uintptr) int32
	//c0:fn Sym.SndPcmResume
	SndPcmResume(pcm uintptr) int32
	//c0:fn Sym.SndPcmSetParams
	SndPcmSetParams(pcm uintptr, format int32, access int32, channels uint32, rate uint32, softResample int32, latency uint32) int32
	//c0:fn Sym.SndPcmState
	SndPcmState(pcm uintptr) int32
	//c0:fn Sym.SndPcmWait
	SndPcmWait(pcm uintptr, timeout int32) int32
	//c0:fn Sym.SndPcmWritei
	SndPcmWritei(pcm uintptr, buffer unsafe.Pointer, size uint) int
	//c0:fn Sym.SndStrerror
	SndStrerror(errnum int32) uintptr
	//c0:fn Sym.SndPcmReadi
	SndPcmReadi(pcm uintptr, buf unsafe.Pointer, frames uint64) int64
	//c0:fn Sym.SndPcmRecover
	SndPcmRecover(pcm uintptr, errCode int32, silent int32) int32
}

//go:build linux && !android

package ffi

// glycinSymbols holds the addresses of glycin's functions.
type glycinSymbols struct {
	GlyFrameGetBufBytes               uintptr // gly_frame_get_buf_bytes
	GlyFrameGetDelay                  uintptr // gly_frame_get_delay
	GlyFrameGetHeight                 uintptr // gly_frame_get_height
	GlyFrameGetMemoryFormat           uintptr // gly_frame_get_memory_format
	GlyFrameGetStride                 uintptr // gly_frame_get_stride
	GlyFrameGetWidth                  uintptr // gly_frame_get_width
	GlyFrameRequestNew                uintptr // gly_frame_request_new
	GlyFrameRequestSetLoopAnimation   uintptr // gly_frame_request_set_loop_animation
	GlyFrameRequestSetScale           uintptr // gly_frame_request_set_scale
	GlyImageGetHeight                 uintptr // gly_image_get_height
	GlyImageGetSpecificFrame          uintptr // gly_image_get_specific_frame
	GlyImageGetWidth                  uintptr // gly_image_get_width
	GlyLoaderErrorQuark               uintptr // gly_loader_error_quark
	GlyLoaderGetMimeTypesAsync        uintptr // gly_loader_get_mime_types_async
	GlyLoaderGetMimeTypesFinish       uintptr // gly_loader_get_mime_types_finish
	GlyLoaderLoad                     uintptr // gly_loader_load
	GlyLoaderNew                      uintptr // gly_loader_new
	GlyLoaderNewForBytes              uintptr // gly_loader_new_for_bytes
	GlyLoaderSetAcceptedMemoryFormats uintptr // gly_loader_set_accepted_memory_formats
}

// glycinCalls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type glycinCalls interface {
	//c0:fn Sym.GlyFrameGetBufBytes
	GlyFrameGetBufBytes(frame uintptr) uintptr
	//c0:fn Sym.GlyFrameGetDelay
	GlyFrameGetDelay(frame uintptr) int64
	//c0:fn Sym.GlyFrameGetHeight
	GlyFrameGetHeight(frame uintptr) uint32
	//c0:fn Sym.GlyFrameGetMemoryFormat
	GlyFrameGetMemoryFormat(frame uintptr) int32
	//c0:fn Sym.GlyFrameGetStride
	GlyFrameGetStride(frame uintptr) uint32
	//c0:fn Sym.GlyFrameGetWidth
	GlyFrameGetWidth(frame uintptr) uint32
	//c0:fn Sym.GlyFrameRequestNew
	GlyFrameRequestNew() uintptr
	//c0:fn Sym.GlyFrameRequestSetLoopAnimation
	GlyFrameRequestSetLoopAnimation(request uintptr, loop int32)
	//c0:fn Sym.GlyFrameRequestSetScale
	GlyFrameRequestSetScale(request uintptr, width uint32, height uint32)
	//c0:fn Sym.GlyImageGetHeight
	GlyImageGetHeight(image uintptr) uint32
	//c0:fn Sym.GlyImageGetSpecificFrame
	GlyImageGetSpecificFrame(image uintptr, request uintptr, err *uintptr) uintptr
	//c0:fn Sym.GlyImageGetWidth
	GlyImageGetWidth(image uintptr) uint32
	//c0:fn Sym.GlyLoaderErrorQuark
	GlyLoaderErrorQuark() uint32
	//c0:fn Sym.GlyLoaderGetMimeTypesAsync
	GlyLoaderGetMimeTypesAsync(cancellable uintptr, callback uintptr, data uintptr)
	//c0:fn Sym.GlyLoaderGetMimeTypesFinish
	GlyLoaderGetMimeTypesFinish(res uintptr, err *uintptr) uintptr
	//c0:fn Sym.GlyLoaderLoad
	GlyLoaderLoad(loader uintptr, err *uintptr) uintptr
	//c0:fn Sym.GlyLoaderNew
	GlyLoaderNew(file uintptr) uintptr
	//c0:fn Sym.GlyLoaderNewForBytes
	GlyLoaderNewForBytes(bytes uintptr) uintptr
	//c0:fn Sym.GlyLoaderSetAcceptedMemoryFormats
	GlyLoaderSetAcceptedMemoryFormats(loader uintptr, formats uint32)
}

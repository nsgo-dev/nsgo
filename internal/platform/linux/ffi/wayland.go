//go:build linux && !android

package ffi

import "unsafe"

// waylandSymbols holds the addresses of libwayland-client's functions.
type waylandSymbols struct {
	WlDisplayConnect              uintptr // wl_display_connect
	WlDisplayCreateQueue          uintptr // wl_display_create_queue
	WlDisplayDisconnect           uintptr // wl_display_disconnect
	WlDisplayDispatchQueuePending uintptr // wl_display_dispatch_queue_pending
	WlDisplayFlush                uintptr // wl_display_flush
	WlDisplayRoundtripQueue       uintptr // wl_display_roundtrip_queue
	WlEventQueueDestroy           uintptr // wl_event_queue_destroy
	WlProxyAddListener            uintptr // wl_proxy_add_listener
	WlProxyDestroy                uintptr // wl_proxy_destroy
	WlProxyMarshalArrayFlags      uintptr // wl_proxy_marshal_array_flags
	WlProxySetQueue               uintptr // wl_proxy_set_queue
}

// waylandCalls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type waylandCalls interface {
	//c0:fn Sym.WlDisplayConnect
	WlDisplayConnect(name *byte) uintptr
	//c0:fn Sym.WlDisplayDisconnect
	WlDisplayDisconnect(display uintptr)
	//c0:fn Sym.WlDisplayDispatchQueuePending
	WlDisplayDispatchQueuePending(display uintptr, queue uintptr) int32
	//c0:fn Sym.WlDisplayRoundtripQueue
	WlDisplayRoundtripQueue(display uintptr, queue uintptr) int32
}

// waylandLeaves are leaves: These send requests and manage proxies and queues without dispatching events, which would run listeners.
//
//c0:c noreenter
type waylandLeaves interface {
	//c0:fn Sym.WlDisplayCreateQueue
	WlDisplayCreateQueue(display uintptr) uintptr
	//c0:fn Sym.WlDisplayFlush
	WlDisplayFlush(display uintptr) int32
	//c0:fn Sym.WlEventQueueDestroy
	WlEventQueueDestroy(queue uintptr)
	//c0:fn Sym.WlProxyAddListener
	WlProxyAddListener(proxy uintptr, implementation *uintptr, data uintptr) int32
	//c0:fn Sym.WlProxyDestroy
	WlProxyDestroy(proxy uintptr)
	//c0:fn Sym.WlProxyMarshalArrayFlags
	WlProxyMarshalArrayFlags(proxy uintptr, opcode uint32, interfaceArg unsafe.Pointer, version uint32, flags uint32, args *uintptr) uintptr
	//c0:fn Sym.WlProxySetQueue
	WlProxySetQueue(proxy uintptr, queue uintptr)
}

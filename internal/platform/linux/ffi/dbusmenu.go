//go:build linux && !android

package ffi

// dbusmenuSymbols holds the addresses of libdbusmenu's functions.
type dbusmenuSymbols struct {
	DbusmenuClientGetRoot       uintptr // dbusmenu_client_get_root
	DbusmenuClientNew           uintptr // dbusmenu_client_new
	DbusmenuMenuitemFindId      uintptr // dbusmenu_menuitem_find_id
	DbusmenuMenuitemHandleEvent uintptr // dbusmenu_menuitem_handle_event
}

// dbusmenuCalls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type dbusmenuCalls interface {
	//c0:fn Sym.DbusmenuClientGetRoot
	DbusmenuClientGetRoot(client uintptr) uintptr
	//c0:fn Sym.DbusmenuClientNew
	DbusmenuClientNew(name *byte, path *byte) uintptr
	//c0:fn Sym.DbusmenuMenuitemFindId
	DbusmenuMenuitemFindId(root uintptr, id int32) uintptr
	//c0:fn Sym.DbusmenuMenuitemHandleEvent
	DbusmenuMenuitemHandleEvent(item uintptr, name *byte, value uintptr, timestamp uint32)
}

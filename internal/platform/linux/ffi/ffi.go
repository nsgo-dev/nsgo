//go:build linux && !android

// Package ffi holds the Linux desktop backend's c0 declarations
// (ekesti.dev/c0): the functions of GTK, GLib, Pango, Cairo, X11, Wayland,
// GStreamer, WebKitGTK and the other libraries internal/platform/linux
// calls, and the callbacks they call back, without reflection and without
// allocating.
//
// Linux loads its libraries at run time, many of them only when an app
// uses what needs them and some only when the system has them, so the
// backend opens them and finds each function's address with purego's
// Dlopen and Dlsym, and stores it in Sym, through which the declarations
// call. A zero address is a function the backend has not found: calling
// it crashes, so the backend checks the address of a function it found
// only optionally.
//
// The conventions every platform's ffi package follows are in
// docs/architecture/pure-go-ffi.md (c0 bindings).
package ffi

// The generated files (c0_gen_*) come from the //c0: directives of this
// package's files; TestC0GeneratedFilesAreCurrent in internal/moduletest
// fails when they are stale, and rewrites them with -update.
//
//go:generate go tool c0 -targets linux/amd64,linux/arm64

// Symbols holds the addresses of the functions the declarations call,
// one field per C function, named after it.
type Symbols struct {
	atspiSymbols
	audioSymbols
	cairoSymbols
	dbusmenuSymbols
	fontconfigSymbols
	gdkSymbols
	glSymbols
	glibSymbols
	glycinSymbols
	gskSymbols
	gstreamerSymbols
	gtkSymbols
	icuSymbols
	libcSymbols
	pangoSymbols
	waylandSymbols
	webkitSymbols
	x11Symbols
}

// Sym holds the addresses the backend found. Set each before the first
// call through it, on any thread, and never change it while another
// thread may call it.
var Sym Symbols

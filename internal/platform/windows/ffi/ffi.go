//go:build windows

// Package ffi holds the Windows backend's c0 declarations
// (ekesti.dev/c0): the functions of user32, kernel32, GDI, COM and the
// other libraries internal/platform/windows calls, the COM methods it
// calls by vtable slot, and the callbacks Windows calls back, without
// reflection.
//
// The conventions every platform's ffi package follows are in
// docs/architecture/pure-go-ffi.md (c0 bindings).
package ffi

// The generated files (c0_gen_*) come from the //c0: directives of this
// package's files; TestC0GeneratedFilesAreCurrent in internal/moduletest
// fails when they are stale, and rewrites them with -update.
//
//go:generate go tool c0 -targets windows/amd64,windows/arm64

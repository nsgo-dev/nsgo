//go:build windows

// Package ffi holds the c0 declarations (ekesti.dev/c0) of the Windows file
// locks that internal/filelock and internal/crashreport take. It is apart
// from internal/platform/windows/ffi, which imports golang.org/x/sys/windows
// and so net, as core imports crashreport and the nsgo tool filelock: an
// offline app or the tool would otherwise link net and the backend's
// declarations.
//
// The conventions every platform's ffi package follows are in
// docs/architecture/pure-go-ffi.md (c0 bindings).
package ffi

import "syscall"

// The generated files (c0_gen_*) come from the //c0: directives of this
// package's files; TestC0GeneratedFilesAreCurrent in internal/moduletest
// fails when they are stale, and rewrites them with -update.
//
//go:generate go tool c0 -targets windows/amd64,windows/arm64

var (
	modKernel32      = syscall.NewLazyDLL("kernel32.dll")
	procLockFileEx   = modKernel32.NewProc("LockFileEx")
	procUnlockFileEx = modKernel32.NewProc("UnlockFileEx")
)

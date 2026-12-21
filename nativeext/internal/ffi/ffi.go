//go:build (darwin && !ios) || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64))

// Package ffi holds the c0 declarations (ekesti.dev/c0) through which
// package nativeext calls the extensions it loads and the few system
// functions it needs: Call for an extension's functions, the host entries
// an extension calls back, and the current thread's ID. It is apart from
// the platforms' ffi packages, as nativeext stays clear of NSGo's backends
// and imports only core (TestBackendSDKBoundaryDecoupledFromNativeExt in
// nsgotest).
//
// The conventions every ffi package follows are in
// docs/architecture/pure-go-ffi.md (c0 bindings).
package ffi

// The generated files (c0_gen_*) come from the //c0: directives of this
// package's files; TestC0GeneratedFilesAreCurrent in internal/moduletest
// fails when they are stale, and rewrites them with -update.
//
//go:generate go tool c0 -targets darwin/amd64,darwin/arm64,linux/amd64,linux/arm64,windows/amd64,windows/arm64

// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2022 The Ebitengine Authors

//go:build android && arm64 && cgo

package purego

// When CGO_ENABLED=1 (an app's build.cgo opts android_arm64 in), fakecgo is excluded, so import runtime/cgo for its C runtime: without an `import "C"` anywhere in the program, Go links runtime/cgo only when something imports it, and every purego call would then fail with "cgocall unavailable".
import _ "runtime/cgo"

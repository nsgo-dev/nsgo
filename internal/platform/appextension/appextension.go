//go:build darwin

// Package appextension runs a Go program as the extension of an Apple app.
package appextension

import (
	"os"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Main hands the process to Foundation's NSExtensionMain, which makes the principal class the Info.plist names, and exits when it returns. Call it on the main thread once the class is registered, from main rather than an init: callbacks on the system's threads wait for the program's initialization to end.
func Main() {
	lib, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		panic(err)
	}
	var extensionMain func(int, unsafe.Pointer) int
	purego.RegisterLibFunc(&extensionMain, lib, "NSExtensionMain")
	argv := make([]*byte, 0, len(os.Args)+1)
	for _, arg := range os.Args {
		b := append([]byte(arg), 0)
		argv = append(argv, &b[0])
	}
	argv = append(argv, nil)
	code := extensionMain(len(os.Args), unsafe.Pointer(&argv[0]))
	runtime.KeepAlive(argv)
	os.Exit(code)
}
